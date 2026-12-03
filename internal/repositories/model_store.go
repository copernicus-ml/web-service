package repositories

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"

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

	trainResultKey    = "train_result"
	backtestReportKey = "backtest_report"

	loggerPath = "internal/repositories/model_store/"
)

type MarketStore struct {
	r2           *s3.Client
	logger       *slog.Logger
	bucket       string
	filesKVCache *SimpleKVCache
}

func NewMarketStore(ctx context.Context, logger *slog.Logger) *MarketStore {
	r2, r2BucketName := GetR2Client(ctx, logger)
	fileKVCache := NewSimpleKVCache()
	return &MarketStore{
		r2:           r2,
		logger:       logger,
		bucket:       r2BucketName,
		filesKVCache: fileKVCache,
	}
}

func (s *MarketStore) GetTrainResult(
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

func (s *MarketStore) GetBacktestReport(
	ctx context.Context, modelType string) (BacktestReport, error) {
	cacheKey := fmt.Sprintf("%s-%s", backtestReportKey, modelType)
	cachedResult, exists := s.filesKVCache.Get(cacheKey)
	if !exists {
		return s.readBacktestReport(ctx, modelType, cacheKey)
	}
	report, ok := cachedResult.(BacktestReport)
	if !ok {
		return s.readBacktestReport(ctx, modelType, cacheKey)
	}
	return report, nil
}

// ========== private methods ==========

func (s *MarketStore) InvalidateCache() {
	s.filesKVCache.Clear()
}

func (s *MarketStore) readTrainResult(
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

func (s *MarketStore) readBacktestReport(
	ctx context.Context, modelType string, cacheKey string) (BacktestReport, error) {
	funcLogger := s.logger.With("path", loggerPath+"readBacktestReport")
	fileKey := fmt.Sprintf("%s/%s/%s", modelDir, modelType, backtestReportFilename)
	object, err := r2.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(fileKey),
	})
	if err != nil {
		funcLogger.Error("read backtest report", "error", err)
		return nil, fmt.Errorf("read backtest report object: %w", err)
	}
	defer object.Body.Close()
	// parse csv
	r := csv.NewReader(object.Body)
	decoder, err := csvutil.NewDecoder(r)
	if err != nil {
		funcLogger.Error("create csv decoder", "error", err)
		return nil, fmt.Errorf("create csv decoder: %w", err)
	}
	report := BacktestReport{}
	if err := decoder.Decode(&report); err != nil && err != io.EOF {
		funcLogger.Error("decode backtest report", "error", err)
		return nil, fmt.Errorf("decode backtest report: %w", err)
	}
	s.filesKVCache.Put(cacheKey, report)
	return report, nil
}
