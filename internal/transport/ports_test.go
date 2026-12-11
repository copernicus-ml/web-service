package transport

import (
	"context"

	"github.com/copernicus-ml/web-service/internal/repositories"
	"github.com/stretchr/testify/mock"
)

// Mock StockStore Repository
type mockStockStoreRepo struct {
	mock.Mock
}

func (m *mockStockStoreRepo) GetStockInfo(ticker string) (*repositories.StockInfo, error) {
	args := m.Called(ticker)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repositories.StockInfo), args.Error(1)
}

func (m *mockStockStoreRepo) GetStockList() map[string]repositories.StockInfo {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(map[string]repositories.StockInfo)
}

func (m *mockStockStoreRepo) InvalidateCache() {
	m.Called()
}

func (m *mockStockStoreRepo) ReadFeatures(
	ctx context.Context, ticker string,
) ([]repositories.StockFeature, error) {
	args := m.Called(ctx, ticker)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]repositories.StockFeature), args.Error(1)
}

func (m *mockStockStoreRepo) ReadIndustryPctChanges(
	ctx context.Context,
) ([]repositories.IndustryPctChange, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]repositories.IndustryPctChange), args.Error(1)
}

func (m *mockStockStoreRepo) ReadStock(
	ctx context.Context, ticker string,
) ([]repositories.StockPrice, error) {
	args := m.Called(ctx, ticker)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]repositories.StockPrice), args.Error(1)
}

func (m *mockStockStoreRepo) ReadStockDayPctChanges(
	ctx context.Context,
) ([]repositories.StockPctChange, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]repositories.StockPctChange), args.Error(1)
}

func (m *mockStockStoreRepo) ReadStockPctChangesMap(
	ctx context.Context,
) (repositories.StockPctChangeMap, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(repositories.StockPctChangeMap), args.Error(1)
}

func (m *mockStockStoreRepo) ValidateSymbol(symbol string) bool {
	args := m.Called(symbol)
	return args.Bool(0)
}

type mockModelStoreRepo struct {
	mock.Mock
}

func (m *mockModelStoreRepo) GetTrainResult(
	ctx context.Context, modelType string) (repositories.TrainResult, error) {
	args := m.Called(ctx, modelType)
	if args.Get(0) == nil {
		return repositories.TrainResult{}, args.Error(1)
	}
	return args.Get(0).(repositories.TrainResult), args.Error(1)
}

func (m *mockModelStoreRepo) GetBacktestReport(
	ctx context.Context, modelType string) (repositories.BacktestReport, error) {
	args := m.Called(ctx, modelType)
	if args.Get(0) == nil {
		return repositories.BacktestReport{}, args.Error(1)
	}
	return args.Get(0).(repositories.BacktestReport), args.Error(1)
}

func (m *mockModelStoreRepo) GetTradeHistory(
	ctx context.Context, modelType string) (repositories.TradeHistory, error) {
	args := m.Called(ctx, modelType)
	if args.Get(0) == nil {
		return repositories.TradeHistory{}, args.Error(1)
	}
	return args.Get(0).(repositories.TradeHistory), args.Error(1)
}

func (m *mockModelStoreRepo) GetSignalMetrics(
	ctx context.Context, modelType string) (repositories.SignalMetrics, error) {
	args := m.Called(ctx, modelType)
	if args.Get(0) == nil {
		return repositories.SignalMetrics{}, args.Error(1)
	}
	return args.Get(0).(repositories.SignalMetrics), args.Error(1)
}

func (m *mockModelStoreRepo) GetPredictions(
	ctx context.Context, modelType string) (repositories.Predictions, error) {
	args := m.Called(ctx, modelType)
	if args.Get(0) == nil {
		return repositories.Predictions{}, args.Error(1)
	}
	return args.Get(0).(repositories.Predictions), args.Error(1)
}

func (m *mockModelStoreRepo) InvalidateCache() {
	m.Called()
}

var mockTrainResult = repositories.TrainResult{
	Experiment:      "alpha158_lgbm",
	TrainingRunID:   "20261202T033255498626Z",
	TrainSegment:    [2]string{"2019-01-02", "2024-12-20"},
	ValidateSegment: [2]string{"2025-01-02", "2025-12-22"},
	BacktestSegment: [2]string{"2026-01-05", "2026-12-01"},
	Strategy: repositories.BacktestStrategy{
		TopK:        3,
		EntryOffset: 1,
		ExitOffset:  6,
		InitialCash: 1000,
		BuyCost:     0,
		SellCost:    0,
	},
	Summary: repositories.BacktestSummary{
		MeanIC:               0.0171,
		MeanRankIC:           0.0094,
		TotalReturn:          0.4906,
		AnualizedReturn:      0.5516,
		AnualizedVolatility:  0.4799,
		MaxDrawdown:          -0.262,
		TotalTransactionCost: 0,
	},
}

var mockBacktestReport = repositories.BacktestReport{
	{
		Date:            "2026-01-05",
		Cash:            1000,
		MarketValue:     0,
		Equity:          1000,
		TransactionCost: 0,
		NetReturn:       0,
		Nav:             1,
		Drawdown:        0,
	},
	{
		Date:            "2026-01-06",
		Cash:            200,
		MarketValue:     825,
		Equity:          1025,
		TransactionCost: 1.50,
		NetReturn:       0.025,
		Nav:             1.025,
		Drawdown:        0,
	},
	{
		Date:            "2026-01-07",
		Cash:            215,
		MarketValue:     769,
		Equity:          984,
		TransactionCost: 0.75,
		NetReturn:       -0.04,
		Nav:             0.984,
		Drawdown:        -0.04,
	},
}

var mockTradeHistory = repositories.TradeHistory{
	{
		Date:       "2026-01-06",
		SignalDate: "2026-01-05",
		Instrument: "AAPL",
		Side:       "buy",
		Quantity:   2,
		Price:      125,
		Notional:   250,
		Cost:       0.50,
	},
	{
		Date:       "2026-01-13",
		SignalDate: "2026-01-05",
		Instrument: "AAPL",
		Side:       "sell",
		Quantity:   2,
		Price:      130,
		Notional:   260,
		Cost:       0.52,
	},
}

var mockSignalMetrics = repositories.SignalMetrics{
	{Date: "2026-01-05", IC: 0.12, RankIC: 0.08},
	{Date: "2026-01-06", IC: -0.04, RankIC: 0.02},
}

var mockStockPctChanges = []repositories.StockPctChange{
	{
		Symbol:       "AAPL",
		Date:         "2026-01-02",
		SubIndustry:  "Technology Hardware, Storage & Peripherals",
		PctChange1D:  1.25,
		PctChange5D:  3.50,
		PctChange10D: 5.75,
		PctChange20D: 8.25,
		PctChange60D: 12.50,
	},
	{
		Symbol:       "MSFT",
		Date:         "2026-01-02",
		SubIndustry:  "Systems Software",
		PctChange1D:  -0.75,
		PctChange5D:  1.80,
		PctChange10D: 4.20,
		PctChange20D: 6.10,
		PctChange60D: 10.30,
	},
}

var mockIndustryPctChanges = []repositories.IndustryPctChange{
	{
		SubIndustry:  "Technology Hardware, Storage & Peripherals",
		PctChange1D:  0.90,
		PctChange5D:  2.65,
		PctChange10D: 4.95,
		PctChange20D: 7.35,
		PctChange60D: 11.40,
	},
	{
		SubIndustry:  "Systems Software",
		PctChange1D:  -0.30,
		PctChange5D:  1.15,
		PctChange10D: 3.85,
		PctChange20D: 5.80,
		PctChange60D: 9.90,
	},
}

var mockStockInfos = map[string]repositories.StockInfo{
	"MSFT": {
		Symbol:       "MSFT",
		CompanyName:  "Microsoft Corporation",
		Sector:       "Information Technology",
		SubIndustry:  "Systems Software",
		Headquarters: "Redmond, Washington",
		DateAdded:    "19940601",
		CIK:          "0000789019",
		Founded:      "1975",
	},
	"AAPL": {
		Symbol:       "AAPL",
		CompanyName:  "Apple Inc.",
		Sector:       "Information Technology",
		SubIndustry:  "Technology Hardware, Storage & Peripherals",
		Headquarters: "Cupertino, California",
		DateAdded:    "19821231",
		CIK:          "0000320193",
		Founded:      "1976",
	},
	"JPM": {
		Symbol:       "JPM",
		CompanyName:  "JPMorgan Chase & Co.",
		Sector:       "Financials",
		SubIndustry:  "Diversified Banks",
		Headquarters: "New York, New York",
		DateAdded:    "19910506",
		CIK:          "0000019617",
		Founded:      "1799",
	},
	"JNJ": {
		Symbol:       "JNJ",
		CompanyName:  "Johnson & Johnson",
		Sector:       "Health Care",
		SubIndustry:  "Pharmaceuticals",
		Headquarters: "New Brunswick, New Jersey",
		DateAdded:    "19730331",
		CIK:          "0000200406",
		Founded:      "1886",
	},
	"XOM": {
		Symbol:       "XOM",
		CompanyName:  "Exxon Mobil Corporation",
		Sector:       "Energy",
		SubIndustry:  "Integrated Oil & Gas",
		Headquarters: "Spring, Texas",
		DateAdded:    "19570304",
		CIK:          "0000034088",
		Founded:      "1999",
	},
	"AMZN": {
		Symbol:       "AMZN",
		CompanyName:  "Amazon.com, Inc.",
		Sector:       "Consumer Discretionary",
		SubIndustry:  "Broadline Retail",
		Headquarters: "Seattle, Washington",
		DateAdded:    "20051118",
		CIK:          "0001018724",
		Founded:      "1994",
	},
}
var sortedStockNames = []string{"AAPL", "AMZN", "JNJ", "JPM", "MSFT", "XOM"}
