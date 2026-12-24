package transport

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/copernicus-ml/web-service/internal/repositories"
)

const (
	kSubIndustries = 10
	KTrending      = 10
	kStocks        = 50
)

const marketHandlerPath = "internal/transport/handler_market/"

const (
	RankMethodHighest string = "highest"
	RankMethodLowest  string = "lowest"

	MarketRank1D  string = "1day"
	MarketRank5D  string = "5days"
	MarketRank10D string = "10days"
	MarketRank20D string = "20days"
)

var marketRankMethods []string = []string{RankMethodHighest, RankMethodLowest}
var marketRankKeys []string = []string{MarketRank1D, MarketRank5D, MarketRank10D, MarketRank20D}

type MarketHandler struct {
	stockStore StockStoreRepo
	logger     *slog.Logger
}

func NewMarketHandler(stockStore StockStoreRepo, logger *slog.Logger) *MarketHandler {
	return &MarketHandler{
		stockStore: stockStore,
		logger:     logger,
	}
}

func (h *MarketHandler) GetStockRanks(
	ctx context.Context, rawRankKey string, rawRankMethod string,
) (*StockRanksResponse, error) {
	funcLogger := h.logger.With("path", marketHandlerPath+"GetStockRanks")
	rankKey := strings.TrimSpace(strings.ToLower(rawRankKey))
	if err := validateMarketRankBy(rankKey); err != nil {
		funcLogger.Error("validate rank key", "error", err)
		return nil, err
	}
	rankMethod := strings.TrimSpace(strings.ToLower(rawRankMethod))
	if err := validateMarketRankMethod(rankMethod); err != nil {
		funcLogger.Error("validate stock rank method", "error", err)
		return nil, err
	}
	stocks, err := h.stockStore.ReadStockDayPctChanges(ctx)
	if err != nil || len(stocks) == 0 {
		funcLogger.Error("get stock ranks", "error", err)
		return nil, err
	}
	sortedStocks := slices.SortedFunc(slices.Values(stocks),
		func(a, b repositories.StockPctChange) int {
			valA := getPctChangeVal(a, rankKey)
			valB := getPctChangeVal(b, rankKey)
			if rankMethod == RankMethodHighest {
				return cmp.Compare(valB, valA)
			}
			return cmp.Compare(valA, valB)
		},
	)
	// get stock data date
	// it is very unlikely the first, last, and middle record have
	// same wrong date
	date := sortedStocks[0].Date
	lastRecordDate := sortedStocks[len(sortedStocks)-1].Date
	if date != lastRecordDate {
		midIndex := int(len(sortedStocks) / 2)
		midDate := sortedStocks[midIndex].Date
		if midDate == lastRecordDate {
			date = lastRecordDate
		}
	}
	response := toStockRanksResponse(date, sortedStocks[:min(kStocks, len(sortedStocks))])
	return response, nil
}

// GetRankBySubIndustry gets top/tail k industries with stocks in each industry
func (h *MarketHandler) GetRankBySubIndustry(
	ctx context.Context, rawRankKey string, rawRankMethod string,
) (RankBySubIndustryResponse, error) {
	funcLogger := h.logger.With("path", marketHandlerPath+"GetRankBySubIndustry")
	rankKey := strings.TrimSpace(strings.ToLower(rawRankKey))
	if err := validateMarketRankBy(rankKey); err != nil {
		funcLogger.Error("validate rank key", "error", err)
		return nil, err
	}
	rankMethod := strings.TrimSpace(strings.ToLower(rawRankMethod))
	if err := validateMarketRankMethod(rankMethod); err != nil {
		funcLogger.Error("validate rank rank method", "error", err)
		return nil, err
	}
	// get industry and stock pct changes
	subIndustryRankData, err := h.stockStore.ReadIndustryPctChanges(ctx)
	if err != nil {
		funcLogger.Error("get subindustry pct changes", "error", err)
		return nil, err
	}
	stocks, err := h.stockStore.ReadStockDayPctChanges(ctx)
	if err != nil {
		funcLogger.Error("get subindustry pct changes", "error", err)
		return nil, err
	}
	// use SortedFunc to avoid mutating the in-mem data
	sortedData := slices.SortedFunc(slices.Values(subIndustryRankData),
		func(a, b repositories.IndustryPctChange) int {
			valA := getPctChangeVal(a, rankKey)
			valB := getPctChangeVal(b, rankKey)
			if rankMethod == RankMethodHighest {
				return cmp.Compare(valB, valA)
			}
			return cmp.Compare(valA, valB)
		})
	// create subindustry rank map
	inductryRecords := map[string]*SubIndustryWithStocks{}
	for i := range min(kSubIndustries, len(sortedData)) {
		currSubIndustry := sortedData[i]
		inductryRecords[currSubIndustry.SubIndustry] = &SubIndustryWithStocks{
			SubIndustry: currSubIndustry.SubIndustry,
			PctChange:   getPctChangeVal(currSubIndustry, rankKey),
			Stocks:      []StockPctChange{},
		}
	}
	// loop through the entire list and put stock into corresponding response pocket
	for _, stock := range stocks {
		if subIndustryRecord, exist := inductryRecords[stock.SubIndustry]; exist {
			subIndustryRecord.Stocks = append(subIndustryRecord.Stocks, StockPctChange{
				Symbol:      stock.Symbol,
				CompanyName: stock.CompanyName,
				PctChange:   getPctChangeVal(stock, rankKey),
			})
		}
	}
	// convert the map into an array
	response := make(RankBySubIndustryResponse, 0, len(inductryRecords))
	for _, record := range inductryRecords {
		response = append(response, *record)
	}
	slices.SortFunc(response, func(a, b SubIndustryWithStocks) int {
		if rankMethod == RankMethodHighest {
			return cmp.Compare(b.PctChange, a.PctChange)
		}
		return cmp.Compare(a.PctChange, b.PctChange)
	})
	return response, nil
}

// GetDayTrendingStocks get stocks with top 1day pct change
func (h *StockHandler) GetDayTrendingStocks(ctx context.Context) (
	*StockTrendingResponse, error,
) {
	funcLogger := h.logger.With("path", "internal/handlers/stock/GetDayTrendingStocks")
	pctChanges, err := h.stockStore.ReadStockDayPctChanges(ctx)
	if err != nil {
		funcLogger.Error("failed to get stocks pct changes", "error", err)
		return nil, err
	}
	sortedPctChanges := slices.SortedFunc(
		slices.Values(pctChanges),
		func(a, b repositories.StockPctChange) int {
			return cmp.Compare(b.PctChange1D, a.PctChange1D)
		},
	)
	topKStocks := sortedPctChanges[:min(KTrending, len(sortedPctChanges))]
	response := toStockTrendingResponse(topKStocks)
	return response, nil
}

func validateMarketRankBy(rankKey string) error {
	if !slices.Contains(marketRankKeys, rankKey) {
		return fmt.Errorf("%w. invalid market rank key: %q", ErrorInvalidQuery, rankKey)
	}
	return nil
}

func validateMarketRankMethod(rankMethod string) error {
	if !slices.Contains(marketRankMethods, rankMethod) {
		return fmt.Errorf("%w. invalid market rank method: %q", ErrorInvalidQuery, rankMethod)
	}
	return nil
}

func getPctChangeVal[
	T repositories.IndustryPctChange | repositories.StockPctChange](
	data T, rankKey string) float32 {
	var change1D, change5D, change10D, change20D float32
	switch v := any(data).(type) {
	case repositories.IndustryPctChange:
		change1D, change5D, change10D, change20D =
			v.PctChange1D, v.PctChange5D, v.PctChange10D, v.PctChange20D
	case repositories.StockPctChange:
		change1D, change5D, change10D, change20D =
			v.PctChange1D, v.PctChange5D, v.PctChange10D, v.PctChange20D
	}
	switch rankKey {
	case MarketRank1D:
		return change1D
	case MarketRank5D:
		return change5D
	case MarketRank10D:
		return change10D
	case MarketRank20D:
		return change20D
	default:
		return change1D
	}
}
