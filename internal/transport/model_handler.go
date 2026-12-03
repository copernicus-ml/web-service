package transport

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/copernicus-ml/web-service/internal/repositories"
)

type ModelHandler struct {
	modelStore ModelStoreRepo
	logger     *slog.Logger
}

func NewModelHandler(
	modelStore ModelStoreRepo, logger *slog.Logger) *ModelHandler {
	return &ModelHandler{
		modelStore: modelStore,
		logger:     logger,
	}
}

func (h *ModelHandler) GetTrainResult(
	ctx context.Context, modelType string) (*TrainResultResponse, error) {
	trainResult, err := h.modelStore.GetTrainResult(ctx, modelType)
	if err != nil {
		return nil, err
	}
	return toTrainResultResponse(trainResult), nil
}

func (h *ModelHandler) GetBacktestReport(
	ctx context.Context, modelType string) (BacktestReportResponse, error) {
	report, err := h.modelStore.GetBacktestReport(ctx, modelType)
	if err != nil {
		return nil, err
	}
	return toBacktestReportResponse(report), nil
}

func (h *ModelHandler) GetTradeHistory(
	ctx context.Context, modelType string) (TradeHistoryResponse, error) {
	history, err := h.modelStore.GetTradeHistory(ctx, modelType)
	if err != nil {
		return nil, err
	}
	return toTradeHistoryResponse(history), nil
}

func (h *ModelHandler) GetSignalMetrics(
	ctx context.Context, modelType string) (SignalMetricsResponse, error) {
	metrics, err := h.modelStore.GetSignalMetrics(ctx, modelType)
	if err != nil {
		return nil, err
	}
	return toSignalMetrics(metrics), nil
}

func (h *ModelHandler) InvalidateCache() *MessageResponse {
	h.modelStore.InvalidateCache()
	return &MessageResponse{Message: "Model Cache cleared."}
}

func ValidateModelType(modelType string) error {
	if modelType != repositories.ModelType.Main && modelType != repositories.ModelType.Experimental {
		return fmt.Errorf("invalid model type")
	}
	return nil
}
