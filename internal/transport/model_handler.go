package transport

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/copernicus-ml/web-service/internal/repositories"
)

var tradeRecordWindow map[string]int = map[string]int{
	"30days":  30,
	"60days":  60,
	"120days": 120,
	"all":     -1,
}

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

func (h *ModelHandler) GetModelInfo(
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
	ctx context.Context, modelType string, window string) (TradeHistoryResponse, error) {
	numDays := tradeRecordWindow[window]
	history, err := h.modelStore.GetTradeHistory(ctx, modelType)
	if err != nil {
		return nil, err
	}
	if numDays != -1 {
		truncatedHistory := repositories.TradeHistory{}
		dates := make(map[string]struct{})
		for _, record := range history {
			if _, exists := dates[record.Date]; !exists {
				if len(dates) == numDays {
					break
				}
				dates[record.Date] = struct{}{}
			}
			truncatedHistory = append(truncatedHistory, record)
		}
		history = truncatedHistory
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

func (h *ModelHandler) GetPredictions(
	ctx context.Context, modelType string) (PredictionsResponse, error) {
	predictions, err := h.modelStore.GetPredictions(ctx, modelType)
	if err != nil {
		return nil, err
	}
	return toPredictionsResponse(predictions), nil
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

func ValidateTradeRecordWindow(window string) error {
	if _, exists := tradeRecordWindow[window]; !exists {
		return fmt.Errorf("invalid trade dates window: %s", window)
	}
	return nil
}
