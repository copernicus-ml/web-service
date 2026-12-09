package transport

import (
	"errors"
	"io"
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/copernicus-ml/web-service/internal/repositories"
	"github.com/stretchr/testify/assert"
)

func TestModelHandlerGetModelInfo(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	store := new(mockModelStoreRepo)
	handler := NewModelHandler(store, logger)
	result := mockTrainResult

	tests := []struct {
		name       string
		modelType  string
		result     repositories.TrainResult
		storeError error
		want       *TrainResultResponse
	}{
		{
			name:      "maps the repository result",
			modelType: repositories.ModelType.Main,
			result:    result,
			want:      toTrainResultResponse(result),
		},
		{
			name:       "propagates repository errors",
			modelType:  repositories.ModelType.Experimental,
			storeError: errors.New("train result unavailable"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			store.On("GetTrainResult", ctx, tt.modelType).Return(tt.result, tt.storeError).Once()
			response, err := handler.GetModelInfo(ctx, tt.modelType)
			store.AssertExpectations(t)
			assert.ErrorIs(t, err, tt.storeError)
			assert.Equal(t, tt.want, response)
		})
	}
}

func TestModelHandlerGetBacktestReport(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	wantReport := toBacktestReportResponse(mockBacktestReport)
	tests := []struct {
		name       string
		modelType  string
		report     repositories.BacktestReport
		storeError error
		want       BacktestReportResponse
	}{
		{
			name:      "maps the repository report in order",
			modelType: repositories.ModelType.Main,
			report:    mockBacktestReport,
			want:      wantReport,
		},
		{
			name:      "returns an empty report",
			modelType: repositories.ModelType.Experimental,
			report:    repositories.BacktestReport{},
			want:      BacktestReportResponse{},
		},
		{
			name:       "propagates repository errors",
			modelType:  repositories.ModelType.Main,
			storeError: errors.New("backtest report unavailable"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := new(mockModelStoreRepo)
			handler := NewModelHandler(store, logger)
			ctx := t.Context()
			store.On("GetBacktestReport", ctx, tt.modelType).Return(tt.report, tt.storeError).Once()
			response, err := handler.GetBacktestReport(ctx, tt.modelType)
			store.AssertExpectations(t)
			assert.ErrorIs(t, err, tt.storeError)
			assert.Equal(t, tt.want, response)
		})
	}
}

func TestModelHandlerGetTradeHistory(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	newest := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	newestFirst := make(repositories.TradeHistory, 0, 32)
	for day := range 31 {
		trade := mockTradeHistory[day%len(mockTradeHistory)]
		trade.Date = newest.AddDate(0, 0, -2*day).Format(time.DateOnly)
		newestFirst = append(newestFirst, trade)
		if day == 0 {
			newestFirst = append(newestFirst, trade)
		}
	}
	history := slices.Clone(newestFirst)
	slices.Reverse(history)

	tests := []struct {
		name       string
		modelType  string
		window     string
		history    repositories.TradeHistory
		storeError error
		want       TradeHistoryResponse
	}{
		{
			name:      "returns all trades newest first",
			modelType: repositories.ModelType.Main,
			window:    "all",
			history:   history,
			want:      toTradeHistoryResponse(newestFirst),
		},
		{
			name:      "returns trades from the 30 most recent distinct dates",
			modelType: repositories.ModelType.Main,
			window:    "30days",
			history:   history,
			want:      toTradeHistoryResponse(newestFirst[:31]),
		},
		{
			name:      "returns all trades when the history is shorter than the window",
			modelType: repositories.ModelType.Main,
			window:    "60days",
			history:   mockTradeHistory,
			want:      toTradeHistoryResponse(repositories.TradeHistory{mockTradeHistory[1], mockTradeHistory[0]}),
		},
		{
			name:      "returns an empty trade history",
			modelType: repositories.ModelType.Experimental,
			window:    "120days",
			history:   repositories.TradeHistory{},
			want:      TradeHistoryResponse{},
		},
		{
			name:       "propagates repository errors",
			modelType:  repositories.ModelType.Main,
			window:     "30days",
			storeError: errors.New("trade history unavailable"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := new(mockModelStoreRepo)
			handler := NewModelHandler(store, logger)
			ctx := t.Context()
			store.On("GetTradeHistory", ctx, tt.modelType).Return(slices.Clone(tt.history), tt.storeError).Once()
			response, err := handler.GetTradeHistory(ctx, tt.modelType, tt.window)
			store.AssertExpectations(t)
			assert.ErrorIs(t, err, tt.storeError)
			assert.Equal(t, tt.want, response)
		})
	}
}

func TestModelHandlerGetSignalMetrics(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	wantMetrics := toSignalMetrics(mockSignalMetrics)

	tests := []struct {
		name       string
		modelType  string
		metrics    repositories.SignalMetrics
		storeError error
		want       SignalMetricsResponse
	}{
		{
			name:      "maps the repository signal metrics in order",
			modelType: repositories.ModelType.Main,
			metrics:   mockSignalMetrics,
			want:      wantMetrics,
		},
		{
			name:      "returns empty signal metrics",
			modelType: repositories.ModelType.Experimental,
			metrics:   repositories.SignalMetrics{},
			want:      SignalMetricsResponse{},
		},
		{
			name:       "propagates repository errors",
			modelType:  repositories.ModelType.Main,
			storeError: errors.New("signal metrics unavailable"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := new(mockModelStoreRepo)
			handler := NewModelHandler(store, logger)
			ctx := t.Context()
			store.On("GetSignalMetrics", ctx, tt.modelType).Return(tt.metrics, tt.storeError).Once()
			response, err := handler.GetSignalMetrics(ctx, tt.modelType)
			store.AssertExpectations(t)
			assert.ErrorIs(t, err, tt.storeError)
			assert.Equal(t, tt.want, response)
		})
	}
}

func TestModelInvalidateCache(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	store := new(mockModelStoreRepo)
	handler := NewModelHandler(store, logger)
	store.On("InvalidateCache").Return().Once()
	response := handler.InvalidateCache()
	assert.Equal(t, "Model Cache cleared.", response.Message)
	store.AssertExpectations(t)
}

func TestValidateModelType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		modelType   string
		expectError bool
	}{
		{name: "main", modelType: "main"},
		{name: "experimental", modelType: "experimental"},
		{name: "missing", expectError: true},
		{name: "unknown", modelType: "unknown", expectError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateModelType(tt.modelType)
			if tt.expectError {
				assert.EqualError(t, err, "invalid model type")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateTradeRecordWindow(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		window    string
		wantError string
	}{
		{name: "30 days", window: "30days"},
		{name: "60 days", window: "60days"},
		{name: "120 days", window: "120days"},
		{name: "all", window: "all"},
		{name: "missing", wantError: "invalid trade dates window: "},
		{name: "90 days", window: "90days", wantError: "invalid trade dates window: 90days"},
		{name: "180 days", window: "180days", wantError: "invalid trade dates window: 180days"},
		{name: "uppercase", window: "ALL", wantError: "invalid trade dates window: ALL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTradeRecordWindow(tt.window)
			if tt.wantError != "" {
				assert.EqualError(t, err, tt.wantError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
