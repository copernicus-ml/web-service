package repositories

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/d1"
	"github.com/cloudflare/cloudflare-go/v7/option"
)

const (
	d1AccountIDEnv   = "D1_ACCOUNT_ID"
	d1DatabaseIDEnv  = "D1_DATABASE_ID"
	d1AccessTokenEnv = "D1_ACCESS_TOKEN"
)

var d1Once sync.Once
var d1Client *D1Client
var d1DatabaseID string

type D1Client struct {
	database   *d1.DatabaseService
	accountID  string
	databaseID string
}

func GetD1Client(ctx context.Context, logger *slog.Logger) *D1Client {
	d1Once.Do(func() {
		var d1AccountID, d1AccessToken string
		if d1AccountID = os.Getenv(d1AccountIDEnv); len(d1AccountID) == 0 {
			d1InitError(logger, "invalid env variable"+d1AccountIDEnv)
		}
		if d1DatabaseID = os.Getenv(d1DatabaseIDEnv); len(d1DatabaseID) == 0 {
			d1InitError(logger, "invalid env variable"+d1DatabaseIDEnv)
		}
		if d1AccessToken = os.Getenv(d1AccessTokenEnv); len(d1AccessToken) == 0 {
			d1InitError(logger, "invalid env variable"+d1AccessTokenEnv)
		}
		cfClient := cloudflare.NewClient(
			option.WithAPIToken(d1AccessToken), option.WithMaxRetries(0))
		d1Client = &D1Client{
			database:   cfClient.D1.Database,
			accountID:  d1AccountID,
			databaseID: d1DatabaseID,
		}
		// test connection, when error, terminate the service
		_, err := d1Client.Query(ctx, "SELECT 1 AS connected")
		if err != nil {
			d1InitError(logger, "D1 connection failed")
		}
	})
	return d1Client
}

func (c *D1Client) Query(
	ctx context.Context, query string, params ...string) (*d1.QueryResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	page, err := c.database.Query(
		ctx,
		c.databaseID,
		d1.DatabaseQueryParams{
			AccountID: cloudflare.F(c.accountID),
			Body: d1.DatabaseQueryParamsBodyD1SingleQuery{
				Sql:    cloudflare.F(query),
				Params: cloudflare.F(params),
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("d1 query failed: %w", err)
	}
	if len(page.Result) != 1 {
		return nil, fmt.Errorf("unexpected d1 result count %d", len(page.Result))
	}
	result := &page.Result[0]
	if !result.Success {
		return nil, fmt.Errorf("unsuccessful query %s", query)
	}
	return result, nil
}

func d1InitError(logger *slog.Logger, msg string) {
	logger.Error("initialize d1 client", "error", msg)
	os.Exit(1)
}
