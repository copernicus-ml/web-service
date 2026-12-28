package transport

import (
	"context"
	"errors"

	"github.com/copernicus-ml/web-service/internal/repositories"
)

var (
	ErrorInvalidParam = errors.New("invalid parameter")
	ErrorInvalidQuery = errors.New("invalid query")

	contextUserIDKey = "user_id"
)

type StockStoreRepo interface {
	GetStockInfo(ticker string) (*repositories.StockInfo, error)
	GetStockList() map[string]repositories.StockInfo
	ReadFeatures(ctx context.Context, ticker string) ([]repositories.StockFeature, error)
	ReadIndustryPctChanges(ctx context.Context) ([]repositories.IndustryPctChange, error)
	ReadStock(ctx context.Context, ticker string) ([]repositories.StockPrice, error)
	ReadStockDayPctChanges(ctx context.Context) ([]repositories.StockPctChange, error)
	ReadStockPctChangesMap(ctx context.Context) (repositories.StockPctChangeMap, error)
	ValidateSymbol(symbol string) bool
	InvalidateCache()
}

type ModelStoreRepo interface {
	GetTrainResult(ctx context.Context, modelType string) (repositories.TrainResult, error)
	GetBacktestReport(ctx context.Context, modelType string) (repositories.BacktestReport, error)
	GetTradeHistory(ctx context.Context, modelType string) (repositories.TradeHistory, error)
	GetSignalMetrics(ctx context.Context, modelType string) (repositories.SignalMetrics, error)
	GetPredictions(ctx context.Context, modelType string) (repositories.Predictions, error)
	InvalidateCache()
}

type UserStoreRepo interface {
	ValidateUser(ctx context.Context, clerkUserID string) (string, error)
	AddToUserWatchlist(ctx context.Context, userID string, symbol string) (*repositories.WatchlistItem, error)
	GetUserWatchlist(ctx context.Context, userID string) ([]repositories.WatchlistItem, error)
	RemoveFromUserWatchlist(ctx context.Context, userID string, symbol string) error
}
