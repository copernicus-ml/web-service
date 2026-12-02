package repositories

import (
	"context"
	"log/slog"
	"os"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const (
	r2AccessKeyIDEnv     = "R2_ACCESS_KEY_ID"
	r2SecretAccessKeyEnv = "R2_SECRET_ACCESS_KEY"
	r2EndpointEnv        = "R2_ENDPOINT"
	r2BucketEnv          = "R2_BUCKET_NAME"
)

var r2Once sync.Once
var r2 *s3.Client
var r2BucketName string

// GetR2Client singleton-styled r2 client initialization, returns initialized client
// and project's bucket name
func GetR2Client(ctx context.Context, logger *slog.Logger) (*s3.Client, string) {
	r2Once.Do(func() {
		// read env variables
		var r2AccessKeyID, r2SecretAccessKey, r2Endpoint string
		if r2AccessKeyID = os.Getenv(r2AccessKeyIDEnv); len(r2AccessKeyID) == 0 {
			r2InitError(logger, "invalid env variable: "+r2AccessKeyIDEnv)
		}
		if r2SecretAccessKey = os.Getenv(r2SecretAccessKeyEnv); len(r2SecretAccessKey) == 0 {
			r2InitError(logger, "invalid env variable: "+r2SecretAccessKeyEnv)
		}
		if r2Endpoint = os.Getenv(r2EndpointEnv); len(r2Endpoint) == 0 {
			r2InitError(logger, "invalid env variable: "+r2EndpointEnv)
		}
		if r2BucketName = os.Getenv(r2BucketEnv); len(r2BucketName) == 0 {
			r2InitError(logger, "invalid env variable: "+r2BucketEnv)
		}
		// init connection to r2 storage
		cfg, err := config.LoadDefaultConfig(
			ctx,
			config.WithRegion("auto"),
			config.WithCredentialsProvider(
				credentials.NewStaticCredentialsProvider(
					r2AccessKeyID, r2SecretAccessKey, "",
				),
			),
		)
		if err != nil {
			r2InitError(logger, err.Error())
		}
		r2 = s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(r2Endpoint)
		})
		if r2 == nil {
			r2InitError(logger, "initialize from config")
		}
	})
	return r2, r2BucketName
}

func r2InitError(logger *slog.Logger, msg string) {
	logger.Error("initialize r2 client", "error", msg)
	os.Exit(1)
}
