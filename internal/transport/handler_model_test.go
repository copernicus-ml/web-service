package transport

import (
	"errors"
	"io"
	"log/slog"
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
	const windowDays = 30
	newest := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	history := make(repositories.TradeHistory, 0, windowDays+2)
	for day := range windowDays + 1 {
		trade := mockTradeHistory[day%len(mockTradeHistory)]
		trade.Date = newest.AddDate(0, 0, -2*day).Format(time.DateOnly)
		history = append(history, trade)
		if day == windowDays-1 {
			trade.Instrument = "MSFT"
			history = append(history, trade)
		}
	}
	shortHistory := history[:2]

	tests := []struct {
		name       string
		modelType  string
		window     string
		history    repositories.TradeHistory
		storeError error
		want       TradeHistoryResponse
	}{
		{
			name:      "returns all trades in repository order",
			modelType: repositories.ModelType.Main,
			window:    "all",
			history:   history,
			want:      toTradeHistoryResponse(history),
		},
		{
			name:      "includes every trade on the 30th most recent date",
			modelType: repositories.ModelType.Main,
			window:    "30days",
			history:   history,
			want:      toTradeHistoryResponse(history[:windowDays+1]),
		},
		{
			name:      "returns all trades when the history is shorter than the window",
			modelType: repositories.ModelType.Main,
			window:    "60days",
			history:   shortHistory,
			want:      toTradeHistoryResponse(shortHistory),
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
			store.On("GetTradeHistory", ctx, tt.modelType).Return(tt.history, tt.storeError).Once()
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

func TestModelHandlerGetPredictions(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	predictions := repositories.Predictions{
		{SignalDate: "2026-06-01", Instrument: "MSFT", Score: 0.75, EntryDate: "2026-06-02", ExitDate: "2026-06-09"},
		{SignalDate: "2026-05-29", Instrument: "AAPL", Score: -0.25, EntryDate: "2026-06-01", ExitDate: "2026-06-08"},
	}

	tests := []struct {
		name        string
		modelType   string
		predictions repositories.Predictions
		storeError  error
		want        PredictionsResponse
	}{
		{
			name:        "maps predictions in repository order",
			modelType:   repositories.ModelType.Main,
			predictions: predictions,
			want: PredictionsResponse{
				{SignalDate: "2026-06-01", Instrument: "MSFT", Score: 0.75, EntryDate: "2026-06-02", ExitDate: "2026-06-09"},
				{SignalDate: "2026-05-29", Instrument: "AAPL", Score: -0.25, EntryDate: "2026-06-01", ExitDate: "2026-06-08"},
			},
		},
		{
			name:        "returns an empty predictions response",
			modelType:   repositories.ModelType.Experimental,
			predictions: repositories.Predictions{},
			want:        PredictionsResponse{},
		},
		{
			name:        "propagates repository errors",
			modelType:   repositories.ModelType.Main,
			predictions: predictions,
			storeError:  errors.New("predictions unavailable"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := new(mockModelStoreRepo)
			handler := NewModelHandler(store, logger)
			ctx := t.Context()
			store.On("GetPredictions", ctx, tt.modelType).Return(tt.predictions, tt.storeError).Once()
			response, err := handler.GetPredictions(ctx, tt.modelType)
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
