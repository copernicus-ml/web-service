package transport

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/copernicus-ml/web-service/internal/utils"
)

const userHandlerPath = "internal/transport/handler_user/"

type UserHandler struct {
	stockStore StockStoreRepo
	userStore  UserStoreRepo
	logger     *slog.Logger
}

func NewUserHandler(
	userStore UserStoreRepo, stockStore StockStoreRepo, logger *slog.Logger) *UserHandler {
	return &UserHandler{
		userStore:  userStore,
		stockStore: stockStore,
		logger:     logger,
	}
}

func (h *UserHandler) AddSymbolToWatchlist(
	ctx context.Context, userID string, rawSymbol string) (*WatchlistRecord, error) {
	symbol := strings.ToUpper(rawSymbol)
	if success := h.stockStore.ValidateSymbol(symbol); !success {
		return nil, fmt.Errorf("%w. invalid symbol: %q", ErrorInvalidParam, rawSymbol)
	}
	funcLogger := utils.SetFuncLogger(h.logger, userHandlerPath, "AddSymbolToWatchlis")

	watchlistItem, err := h.userStore.AddToUserWatchlist(ctx, userID, symbol)
	if err != nil {
		funcLogger.Error("add to user watchlist", "error", err)
		return nil, err
	}
	// when the item is already in the list, we got nil and skip the
	// pct change fetching step
	if watchlistItem == nil {
		return nil, nil
	}
	// get stock day changes map
	pctChangesMap, err := h.stockStore.ReadStockPctChangesMap(ctx)
	if err != nil {
		funcLogger.Error("get stocks pct change map", "error", err)
		return nil, err
	}
	stockPctChanges := pctChangesMap[watchlistItem.Symbol]
	return &WatchlistRecord{
		Symbol:    watchlistItem.Symbol,
		CreatedAt: watchlistItem.CreatedAt,
		Pct:       stockPctChanges.PctChange1D,
	}, nil
}

func (h *UserHandler) RemoveSymbolFromWatchlist(
	ctx context.Context, userID string, rawSymbol string) error {
	symbol := strings.ToUpper(rawSymbol)
	funcLogger := utils.SetFuncLogger(h.logger, userHandlerPath, "RemoveSymbolFromWatchlist")
	if err := h.userStore.RemoveFromUserWatchlist(ctx, userID, symbol); err != nil {
		funcLogger.Error(
			"remove symbol from user's watchlist",
			"error", err)
		return err
	}
	return nil
}

func (h *UserHandler) GetUserWatchlist(
	ctx context.Context, userID string) (*GetUserWatchlistResponse, error) {
	funcLogger := utils.SetFuncLogger(h.logger, userHandlerPath, "AddSymbolToWatchlis")
	// get watchlist items
	watchlistItems, err := h.userStore.GetUserWatchlist(ctx, userID)
	if err != nil {
		funcLogger.Error("get user watchlist", "error", err)
		return nil, err
	}
	response := GetUserWatchlistResponse{}
	if len(watchlistItems) == 0 {
		return &response, nil
	}
	// get stock day changes map
	pctChangesMap, err := h.stockStore.ReadStockPctChangesMap(ctx)
	if err != nil {
		funcLogger.Error("get stocks pct change map", "error", err)
		return nil, err
	}
	// add day change val to symbols, and record invalid ones
	invalidSymbols := []string{}
	for _, item := range watchlistItems {
		symbol := item.Symbol
		pctChanges, exists := pctChangesMap[symbol]
		if !exists {
			invalidSymbols = append(invalidSymbols, symbol)
			continue
		}
		response = append(response,
			WatchlistRecord{
				Symbol:    symbol,
				CreatedAt: item.CreatedAt,
				Pct:       pctChanges.PctChange1D,
			})
	}
	// do one more thing, delete those invalid ones from
	// the table
	if len(invalidSymbols) != 0 {
		funcLogger.Warn(
			"invalid symbols from user watchlist",
			"user_id", userID,
			"symbols", strings.Join(invalidSymbols, ", "),
		)
	}
	return &response, nil
}
