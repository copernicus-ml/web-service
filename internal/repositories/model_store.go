package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var ModelType = struct {
	Main         string
	Experimental string
}{
	Main:         "main",
	Experimental: "experimental",
}

const (
	modelDir            = "model"
	trainResultFilename = "result.json"

	trainResultKey = "train_result"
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

func (s *MarketStore) InvalidateCache() {
	s.filesKVCache.Clear()
}

func (s *MarketStore) readTrainResult(
	ctx context.Context, modelType string, cacheKey string) (TrainResult, error) {
	var result TrainResult
	fileKey := fmt.Sprintf("%s/%s/%s", modelDir, modelType, trainResultFilename)
	object, err := s.r2.GetObject(ctx, &s3.GetObjectInput{
		Key:    aws.String(fileKey),
		Bucket: aws.String(s.bucket),
	})
	if err != nil {
		return result, fmt.Errorf("get train result: %w", err)
	}
	defer object.Body.Close()
	payload, err := io.ReadAll(object.Body)
	if err != nil {
		return result, fmt.Errorf("read train result: %w", err)
	}
	if err := json.Unmarshal(payload, &result); err != nil {
		return result, fmt.Errorf("parse train result: %w", err)
	}
	s.filesKVCache.Put(cacheKey, result)
	return result, nil
}
