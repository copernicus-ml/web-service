package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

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

func (s *UserStore) ValidateUser(ctx context.Context, clerkUserID string) error {
	funcLogger := s.logger.With("path", userStorePath+"ValidateUser")
	// check cache
	cachedUser, userFound := s.cachedUsers.Get(clerkUserID)
	// if user found and cache not expired, check the limiter
	if userFound && time.Now().Before(cachedUser.ExpiresAt) {
		if !s.checkUserStatus(&cachedUser.User) {
			funcLogger.Warn("user suspended", "clerk_user_id", cachedUser.User.ClerkUserID)
			return ErrorSuspended
		}
		allowed := s.checkRateLimit(clerkUserID)
		if !allowed {
			funcLogger.Warn("request rate limit exceeded", "clerk_user_id", cachedUser.User.ClerkUserID)
			return ErrorRateLimit
		}
		return nil
	}
	// otherwise, query user again
	user, err := s.QueryUser(ctx, clerkUserID)
	if errors.Is(err, ErrorNotFound) {
		newUser, createErr := s.CreateUser(ctx, clerkUserID)
		if createErr != nil {
			return fmt.Errorf("%w, %w", ErrorServer, createErr)
		}
		user = newUser
	} else if err != nil {
		return fmt.Errorf("%w, %w", ErrorServer, err)
	}
	s.updateUserCache(clerkUserID, user)
	if !s.checkUserStatus(user) {
		funcLogger.Warn("user suspended", "clerk_user_id", user.ClerkUserID)
		return ErrorSuspended
	}
	if !s.checkRateLimit(clerkUserID) {
		funcLogger.Warn("request rate limit exceeded", "clerk_user_id", user.ClerkUserID)
		return ErrorRateLimit
	}
	return nil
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
		userLimiter := rate.NewLimiter(20, 100)
		limiter = s.rateLimiters.Put(clerkUserID, userLimiter, false)
	}
	return limiter.Allow()
}
