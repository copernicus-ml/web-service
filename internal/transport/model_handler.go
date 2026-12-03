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
