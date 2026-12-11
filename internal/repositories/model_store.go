package repositories

import (
	"cmp"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"slices"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jszwec/csvutil"
)

var ModelType = struct {
	Main         string
	Experimental string
}{
	Main:         "main",
	Experimental: "experimental",
}

const (
	modelDir               = "model"
	trainResultFilename    = "result.json"
	backtestReportFilename = "report.csv"
	tradeHistoryFilename   = "trades.csv"
	signalMetricsFilename  = "signal_metrics.csv"
	predictionsFilename    = "prediction.csv"

	trainResultKey    = "train_result"
	backtestReportKey = "backtest_report"
	tradeHistoryKey   = "trade_history"
	signalMetricsKey  = "signal_metrics"
	predictionsKey    = "predictions"

	loggerPath = "internal/repositories/model_store/"
)

type ModelStore struct {
	r2           *s3.Client
	logger       *slog.Logger
	bucket       string
	filesKVCache *SimpleKVCache
}

func NewModelStore(ctx context.Context, logger *slog.Logger) *ModelStore {
	r2, r2BucketName := GetR2Client(ctx, logger)
	fileKVCache := NewSimpleKVCache()
	return &ModelStore{
		r2:           r2,
		logger:       logger,
		bucket:       r2BucketName,
		filesKVCache: fileKVCache,
	}
}

func (s *ModelStore) GetTrainResult(
	ctx context.Context, modelType string) (TrainResult, error) {
	cacheKey := fmt.Sprintf("%s-%s", trainResultKey, modelType)
	cachedResult, exists := s.filesKVCache.Get(cacheKey)
	if !exists {
		return s.readTrainResult(ctx, modelType, cacheKey)
	}
	trainResult, ok := cachedResult.(TrainResult)
	if !ok {
		return s.readTrainResult(ctx, modelType, cacheKey)
	}
	return trainResult, nil
}

func (s *ModelStore) GetBacktestReport(
	ctx context.Context, modelType string) (BacktestReport, error) {
	funcLogger := s.logger.With("path", loggerPath+"GetBacktestReport")
	cacheKey := fmt.Sprintf("%s-%s", backtestReportKey, modelType)
	cachedResult, exists := s.filesKVCache.Get(cacheKey)
	if !exists {
		report, err := readCSV[BacktestReport](
			ctx, s.bucket, modelType, backtestReportFilename)
		if err != nil {
			funcLogger.Error("get backtest report", "error", err)
			return nil, err
		}
		s.filesKVCache.Put(cacheKey, report)
		return report, nil
	}
	report, ok := cachedResult.(BacktestReport)
	if !ok {
		report, err := readCSV[BacktestReport](
			ctx, s.bucket, modelType, backtestReportFilename)
		if err != nil {
			funcLogger.Error("get backtest report", "error", err)
			return nil, err
		}
		s.filesKVCache.Put(cacheKey, report)
		return report, nil
	}
	return report, nil
}

func (s *ModelStore) GetTradeHistory(
	ctx context.Context, modelType string) (TradeHistory, error) {
	funcLogger := s.logger.With("path", loggerPath+"GetTradeHistory")
	cacheKey := fmt.Sprintf("%s-%s", tradeHistoryKey, modelType)
	cachedResult, exists := s.filesKVCache.Get(cacheKey)
	if !exists {
		history, err := s.readTradeHistory(ctx, modelType, cacheKey)
		if err != nil {
			funcLogger.Error("get trade history", "error", err)
			return nil, err
		}
		return history, nil
	}
	history, ok := cachedResult.(TradeHistory)
	if !ok {
		history, err := s.readTradeHistory(ctx, modelType, cacheKey)
		if err != nil {
			funcLogger.Error("get trade history", "error", err)
			return nil, err
		}
		return history, nil
	}
	return history, nil
}

func (s *ModelStore) GetSignalMetrics(
	ctx context.Context, modelType string) (SignalMetrics, error) {
	funcLogger := s.logger.With("path", loggerPath+"GetSignalMetrics")
	cacheKey := fmt.Sprintf("%s-%s", signalMetricsKey, modelType)
	cachedResult, exists := s.filesKVCache.Get(cacheKey)
	if !exists {
		metrics, err := readCSV[SignalMetrics](
			ctx, s.bucket, modelType, signalMetricsFilename)
		if err != nil {
			funcLogger.Error("get signal metrics", "error", err)
			return nil, err
		}
		s.filesKVCache.Put(cacheKey, metrics)
		return metrics, nil
	}
	metrics, ok := cachedResult.(SignalMetrics)
	if !ok {
		metrics, err := readCSV[SignalMetrics](
			ctx, s.bucket, modelType, signalMetricsFilename)
		if err != nil {
			funcLogger.Error("get signal metrics", "error", err)
			return nil, err
		}
		s.filesKVCache.Put(cacheKey, metrics)
		return metrics, nil
	}
	return metrics, nil
}

func (s *ModelStore) GetPredictions(
	ctx context.Context, modelType string) (Predictions, error) {
	funcLogger := s.logger.With("path", loggerPath+"GetPredictions")
	cacheKey := fmt.Sprintf("%s-%s", predictionsKey, modelType)
	cachedResult, exists := s.filesKVCache.Get(cacheKey)
	if !exists {
		predictions, err := readCSV[Predictions](
			ctx, s.bucket, modelType, predictionsFilename)
		if err != nil {
			funcLogger.Error("get predictions", "error", err)
			return nil, err
		}
		s.filesKVCache.Put(cacheKey, predictions)
		return predictions, nil
	}
	predictions, ok := cachedResult.(Predictions)
	if !ok {
		predictions, err := readCSV[Predictions](
			ctx, s.bucket, modelType, predictionsFilename)
		if err != nil {
			funcLogger.Error("get predictions", "error", err)
			return nil, err
		}
		s.filesKVCache.Put(cacheKey, predictions)
		return predictions, nil
	}
	return predictions, nil
}

// ========== private methods ==========

func (s *ModelStore) InvalidateCache() {
	s.filesKVCache.Clear()
}

func (s *ModelStore) readTrainResult(
	ctx context.Context, modelType string, cacheKey string) (TrainResult, error) {
	funcLogger := s.logger.With("path", loggerPath+"readTrainResult")
	var result TrainResult
	fileKey := fmt.Sprintf("%s/%s/%s", modelDir, modelType, trainResultFilename)
	object, err := s.r2.GetObject(ctx, &s3.GetObjectInput{
		Key:    aws.String(fileKey),
		Bucket: aws.String(s.bucket),
	})
	if err != nil {
		funcLogger.Error("get train result", "error", err)
		return result, fmt.Errorf("get train result: %w", err)
	}
	defer object.Body.Close()
	payload, err := io.ReadAll(object.Body)
	if err != nil {
		funcLogger.Error("read train result", "error", err)
		return result, fmt.Errorf("read train result: %w", err)
	}
	if err := json.Unmarshal(payload, &result); err != nil {
		funcLogger.Error("parse train", "error", err)
		return result, fmt.Errorf("parse train result: %w", err)
	}
	s.filesKVCache.Put(cacheKey, result)
	return result, nil
}

func (s *ModelStore) readTradeHistory(
	ctx context.Context, modelType, cacheKey string) (TradeHistory, error) {
	history, err := readCSV[TradeHistory](
		ctx, s.bucket, modelType, tradeHistoryFilename)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(history, func(a, b TradeRecord) int {
		return cmp.Compare(b.Date, a.Date)
	})
	s.filesKVCache.Put(cacheKey, history)
	return history, nil
}

func readCSV[T any](ctx context.Context, bucket, modelType, filename string) (T, error) {
	var zero T
	fileKey := fmt.Sprintf("%s/%s/%s", modelDir, modelType, filename)
	object, err := r2.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(fileKey),
	})
	if err != nil {
		return zero, fmt.Errorf("read object: %w", err)
	}
	defer object.Body.Close()
	// parse csv
	r := csv.NewReader(object.Body)
	decoder, err := csvutil.NewDecoder(r)
	if err != nil {
		return zero, fmt.Errorf("create csv decoder: %w", err)
	}
	var result T
	if err := decoder.Decode(&result); err != nil && err != io.EOF {
		return zero, fmt.Errorf("decode data: %w", err)
	}
	return result, nil
}
