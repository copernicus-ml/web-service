package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/copernicus-ml/web-service/internal/utils"
	"github.com/google/uuid"
	"golang.org/x/time/rate"
)

const (
	userCacheSize       = 10_000
	userCacheExpiration = 5 // in minutes
	userStorePath       = "/internal/repository/user_store/"
)

var (
	ErrorRateLimit = errors.New("rate limit exceeded")
	ErrorNotFound  = errors.New("user not found")
	ErrorSuspended = errors.New("account suspended")
	ErrorServer    = errors.New("internal server error")
)

type CachedUser struct {
	User      User
	ExpiresAt time.Time
}

type UserQueryResponse struct {
	Results []User `json:"results"`
}

type UserStore struct {
	d1           *D1Client
	logger       *slog.Logger
	cachedUsers  *LRUCache[string, CachedUser]
	rateLimiters *LRUCache[string, *rate.Limiter]
}

func NewUserStore(ctx context.Context, logger *slog.Logger) *UserStore {
	d1Client := GetD1Client(ctx, logger)
	userCache := NewLRUCache[string, CachedUser](userCacheSize)
	rateLimiterCache := NewLRUCache[string, *rate.Limiter](userCacheSize)
	return &UserStore{
		d1:           d1Client,
		logger:       logger,
		cachedUsers:  userCache,
		rateLimiters: rateLimiterCache,
	}
}

// handles user authentication

func (s *UserStore) ValidateUser(ctx context.Context, clerkUserID string) (string, error) {
	funcLogger := s.logger.With("path", userStorePath+"ValidateUser")
	// check cache
	cachedUser, userFound := s.cachedUsers.Get(clerkUserID)
	// if user found and cache not expired, check the limiter
	if userFound && time.Now().Before(cachedUser.ExpiresAt) {
		if !s.checkUserStatus(&cachedUser.User) {
			funcLogger.Warn("user suspended", "clerk_user_id", cachedUser.User.ClerkUserID)
			return "", ErrorSuspended
		}
		allowed := s.checkRateLimit(clerkUserID)
		if !allowed {
			funcLogger.Warn("request rate limit exceeded", "clerk_user_id", cachedUser.User.ClerkUserID)
			return "", ErrorRateLimit
		}
		return cachedUser.User.ID, nil
	}
	// otherwise, query user again
	user, err := s.QueryUser(ctx, clerkUserID)
	if errors.Is(err, ErrorNotFound) {
		newUser, createErr := s.CreateUser(ctx, clerkUserID)
		if createErr != nil {
			return "", fmt.Errorf("%w, %w", ErrorServer, createErr)
		}
		user = newUser
	} else if err != nil {
		return "", fmt.Errorf("%w, %w", ErrorServer, err)
	}
	s.updateUserCache(clerkUserID, user)
	if !s.checkUserStatus(user) {
		funcLogger.Warn("user suspended", "clerk_user_id", user.ClerkUserID)
		return "", ErrorSuspended
	}
	if !s.checkRateLimit(clerkUserID) {
		funcLogger.Warn("request rate limit exceeded", "clerk_user_id", user.ClerkUserID)
		return "", ErrorRateLimit
	}
	return user.ID, nil
}

func (s *UserStore) QueryUser(ctx context.Context, clerkUserID string) (*User, error) {
	funcLogger := s.logger.With("path", userStorePath+"QueryUser")
	const queryUserSql = `
	SELECT id, clerk_user_id, role, status, plan_code, created_at, updated_at 
	FROM users 
	WHERE clerk_user_id = ?
	`
	result, err := s.d1.Query(ctx, queryUserSql, clerkUserID)
	if err != nil {
		funcLogger.Error("query user", "error", err, "clerk_user_id", clerkUserID)
		return nil, err
	}
	var response UserQueryResponse
	if err := json.Unmarshal([]byte(result.JSON.RawJSON()), &response); err != nil {
		funcLogger.Error("decode query user response", "error", err)
		return nil, fmt.Errorf("decode query user response")
	}
	if len(response.Results) == 0 {
		return nil, ErrorNotFound
	}
	return &response.Results[0], nil
}

// QueryUser reads user data from the database.
func (s *UserStore) CreateUser(ctx context.Context, clerkUserID string) (*User, error) {
	funcLogger := s.logger.With("path", userStorePath+"CreateUser")
	const createUserSQL = `
	INSERT INTO users (id, clerk_user_id)
	VALUES (?, ?)
	ON CONFLICT (clerk_user_id) DO NOTHING
	RETURNING id, clerk_user_id, role, status, plan_code, created_at, updated_at`

	result, err := s.d1.Query(ctx, createUserSQL, uuid.NewString(), clerkUserID)
	if err != nil {
		funcLogger.Error("create user", "error", err)
		return nil, err
	}
	var response UserQueryResponse
	if err := json.Unmarshal([]byte(result.JSON.RawJSON()), &response); err != nil {
		funcLogger.Error("decode create user response", "error", err)
		return nil, fmt.Errorf("decode create user response: %w", err)
	}
	// this is the concurrent create user guardrail
	if len(response.Results) == 0 {
		return s.QueryUser(ctx, clerkUserID)
	}
	if len(response.Results) != 1 {
		funcLogger.Error(
			"create user", "error", fmt.Sprintf("expected 1 row, got %d", len(response.Results)))
		return nil, fmt.Errorf("create user: expected 1 row, got %d", len(response.Results))
	}
	return &response.Results[0], nil
}

// handles the watchlist

// AddToUserWatchlist add a symbol to the user's stock watchlist
// the userID should come from auth middleware context
func (s *UserStore) AddToUserWatchlist(
	ctx context.Context, userID string, symbol string) (*WatchlistItem, error) {
	funcLogger := utils.SetFuncLogger(s.logger, userStorePath, "AddToUserWatchlist")
	const addToWatchlistSQL = `
	INSERT INTO user_watchlist_items (user_id, symbol)
	VALUES (?, ?)
	ON CONFLICT (user_id, symbol) DO NOTHING
	RETURNING symbol, created_at`

	result, err := s.d1.Query(ctx, addToWatchlistSQL, userID, symbol)
	if err != nil {
		funcLogger.Error("add to watchlist", "error", err)
		return nil, fmt.Errorf("add to watchlist: %w", err)
	}
	var queryResponse WatchlistQueryResponse
	if err := json.Unmarshal([]byte(result.JSON.RawJSON()), &queryResponse); err != nil {
		funcLogger.Error("decode get user watchlist response", "error", err)
		return nil, fmt.Errorf("decode get user watchlist response: %w", err)
	}
	if len(queryResponse.Results) == 0 {
		return nil, nil
	}
	return &queryResponse.Results[0], nil
}

// RemoveFromUserWatchlist remove a symbol from user's watchlist
// the userID comes from auth middleware, it is user_id not clerk_user_id
func (s *UserStore) RemoveFromUserWatchlist(
	ctx context.Context, userID string, symbol string) error {
	funcLogger := utils.SetFuncLogger(s.logger, userStorePath, "RemoveFromUserWatchlist")
	const removeFromWatchlistSQL = `
	DELETE FROM user_watchlist_items
	WHERE user_id = ? AND symbol = ?`

	_, err := s.d1.Query(ctx, removeFromWatchlistSQL, userID, symbol)
	if err != nil {
		funcLogger.Error(
			"remove from watchlist",
			"user_id", userID,
			"symbol", symbol,
			"error", err,
		)
		return fmt.Errorf("remove from watchlist: %w", err)
	}
	return nil
}

// GetUserWatchlist read the user's full stock watchlist
// the userID should come from auth middleware context
func (s *UserStore) GetUserWatchlist(
	ctx context.Context, userID string) ([]WatchlistItem, error) {
	funcLogger := utils.SetFuncLogger(s.logger, userStorePath, "GetUserWatchlist")
	const getUserWatchlist = `
	SELECT symbol, created_at
	FROM user_watchlist_items
	WHERE user_id = ?`
	result, err := s.d1.Query(ctx, getUserWatchlist, userID)
	if err != nil {
		funcLogger.Error("get user watchlist",
			"user_id", userID,
			"error", err,
		)
		return nil, fmt.Errorf("get user watchlist: %w", err)
	}
	var userWatchlistResponse WatchlistQueryResponse
	if err = json.Unmarshal([]byte(result.JSON.RawJSON()), &userWatchlistResponse); err != nil {
		funcLogger.Error("decode get user watchlist response", "error", err)
		return nil, fmt.Errorf("decode get user watchlist response: %w", err)
	}
	return userWatchlistResponse.Results, nil
}

// internal methods

func (s *UserStore) checkUserStatus(user *User) bool {
	if user.Status == StatusSuspended {
		return false
	}
	return true
}

func (s *UserStore) updateUserCache(clerkUserID string, user *User) {
	newUserCache := CachedUser{
		User: *user, ExpiresAt: time.Now().Add(userCacheExpiration * time.Minute)}
	s.cachedUsers.Put(clerkUserID, newUserCache, true)
}

func (s *UserStore) checkRateLimit(clerkUserID string) bool {
	limiter, found := s.rateLimiters.Get(clerkUserID)
	if !found {
		userLimiter := rate.NewLimiter(10, 30)
		limiter = s.rateLimiters.Put(clerkUserID, userLimiter, false)
	}
	return limiter.Allow()
}
