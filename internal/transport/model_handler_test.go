package transport

import (
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/copernicus-ml/web-service/internal/repositories"
	"github.com/stretchr/testify/assert"
)

func TestModelHandlerGetTrainResult(t *testing.T) {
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
			response, err := handler.GetTrainResult(ctx, tt.modelType)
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
	wantHistory := toTradeHistoryResponse(mockTradeHistory)

	tests := []struct {
		name       string
		modelType  string
		history    repositories.TradeHistory
		storeError error
		want       TradeHistoryResponse
	}{
		{
			name:      "maps the repository trade history in order",
			modelType: repositories.ModelType.Main,
			history:   mockTradeHistory,
			want:      wantHistory,
		},
		{
			name:      "returns an empty trade history",
			modelType: repositories.ModelType.Experimental,
			history:   repositories.TradeHistory{},
			want:      TradeHistoryResponse{},
		},
		{
			name:       "propagates repository errors",
			modelType:  repositories.ModelType.Main,
			storeError: errors.New("trade history unavailable"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := new(mockModelStoreRepo)
			handler := NewModelHandler(store, logger)
			ctx := t.Context()
			store.On("GetTradeHistory", ctx, tt.modelType).Return(tt.history, tt.storeError).Once()
			response, err := handler.GetTradeHistory(ctx, tt.modelType)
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
