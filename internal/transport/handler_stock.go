// Package transport
package transport

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/copernicus-ml/web-service/internal/repositories"
)

const approxDaysPerYear int = 252

const (
	// feature params
	PriceMomentum  = "pricemomentum"
	VolumeMomentum = "volumemomentum"
	Volatility     = "volatility"
	MarketActivity = "marketactivity"
	BollingerBands = "bollingerbands"
	MACD           = "macd"
	DEMA           = "dema"
	RSI            = "rsi"
	KDJ            = "kdj"
	OBV            = "obv"
	CCI            = "cci"

	// market scope params
	StockPct    = "stockpct"
	IndustryPct = "industrypct"
)

var validFeatureGroups []string = []string{
	PriceMomentum,
	VolumeMomentum,
	Volatility,
	MarketActivity,
	BollingerBands,
	MACD,
	DEMA,
	RSI,
	KDJ,
	OBV,
	CCI,
}

var marketScopes []string = []string{
	StockPct,
	IndustryPct,
}

var dataWindow map[string]int = map[string]int{
	"60days":  60,
	"90days":  90,
	"180days": 180,
	"1year":   approxDaysPerYear,
	"3years":  3 * approxDaysPerYear,
}

type StockHandler struct {
	stockStore StockStoreRepo
	logger     *slog.Logger
}

func NewStockStoreHandler(
	stockStore StockStoreRepo,
	logger *slog.Logger,
) *StockHandler {
	return &StockHandler{stockStore: stockStore, logger: logger}
}

func (h *StockHandler) GetStockList() [][]string {
	inMemStockList := h.stockStore.GetStockList()
	stockList := make([][]string, 0, len(inMemStockList))
	for ticker, info := range inMemStockList {
		item := []string{ticker, info.CompanyName}
		stockList = append(stockList, item)
	}
	slices.SortFunc(stockList, func(a, b []string) int {
		return strings.Compare(a[0], b[0])
	})
	return stockList
}

func (h *StockHandler) GetStockInfo(ctx context.Context, ticker string) (*StockInfoResponse, error) {
	funcLogger := h.logger.With("path", "internal/handlers/stock/GetStockInfo")
	ticker = strings.ToUpper(ticker)
	// get stock basic info
	stockInfo, err := h.stockStore.GetStockInfo(ticker)
	if err != nil {
		funcLogger.Error("failed to get stockInfo", "error", err)
		return nil, err
	}
	// get most recent close price
	stockPrices, err := h.stockStore.ReadStock(ctx, ticker)
	if err != nil {
		funcLogger.Error("failed to read stock prices", "error", err)
		return nil, err
	}
	currClosePrice := stockPrices[len(stockPrices)-1].Close
	// get 1 day pct changes
	pctChanges, err := h.stockStore.ReadStockPctChangesMap(ctx)
	if err != nil {
		funcLogger.Error("failed to read stock pct changes map", "error", err)
		return nil, err
	}
	pctChange1D := pctChanges[ticker].PctChange1D
	return &StockInfoResponse{
		Symbol:       stockInfo.Symbol,
		CompanyName:  stockInfo.CompanyName,
		Sector:       stockInfo.Sector,
		SubIndustry:  stockInfo.SubIndustry,
		Headquarters: stockInfo.Headquarters,
		Founded:      stockInfo.Founded,
		Price:        currClosePrice,
		PctChange:    pctChange1D,
	}, nil
}

// GetStockPrices get stock prices with ticker and data window
func (h *StockHandler) GetStockPrices(
	ctx context.Context,
	ticker string,
	window string,
) ([]StockPriceResponse, error) {
	funcLogger := h.logger.With("path", "internal/handlers/stock/GetStockPrices")
	ticker = strings.ToUpper(ticker)
	stockPrices, err := h.stockStore.ReadStock(ctx, ticker)
	if err != nil {
		funcLogger.Error("get stock prices data", "error", err)
		return nil, fmt.Errorf("get stock prices data: %w", err)
	}
	dataLength, ok := dataWindow[window]
	if !ok {
		funcLogger.Error("invalid data window", "window", window)
		return nil, fmt.Errorf("invalid data window %q", window)
	}
	startIndex := max(0, len(stockPrices)-dataLength)
	response := toStockPricesResponse(stockPrices[startIndex:])
	return response, nil
}

// GetStockFeatures get stock features with ticker, feature group name, and data window
func (h *StockHandler) GetStockFeatures(
	ctx context.Context,
	ticker,
	featureGroup string,
	window string,
) (any, error) {
	funcLogger := h.logger.With("path", "internal/handlers/stock/GetStockFeatures")
	ticker = strings.ToUpper(ticker)
	featureGroup = strings.ToLower(featureGroup)
	// get stock feature raw data
	stockFeatures, err := h.stockStore.ReadFeatures(ctx, ticker)
	if err != nil {
		funcLogger.Error("get features", "error", err)
		return nil, fmt.Errorf("get features data")
	}
	// get return data size
	dataLength, ok := dataWindow[window]
	if !ok {
		funcLogger.Error("invalid data window", "window", window)
		return nil, fmt.Errorf("invalid data window %q", window)
	}
	var response any
	startIndex := max(0, len(stockFeatures)-dataLength)
	slicedFeatures := stockFeatures[startIndex:]
	// convert raw data to the corresponding feature group
	switch featureGroup {
	case PriceMomentum:
		response = toPriceMomentumResponse(slicedFeatures)
	case VolumeMomentum:
		response = toVolumeMomentumResponse(slicedFeatures)
	case Volatility:
		response = toVolatilityResponse(slicedFeatures)
	case MarketActivity:
		response = toMarketActivityResponse(slicedFeatures)
	case BollingerBands:
		response = toBollingerBandsResponse(slicedFeatures)
	case MACD:
		response = toMACDResponse(slicedFeatures)
	case DEMA:
		response = toDEMAResponse(slicedFeatures)
	case RSI:
		response = toRSIResponse(slicedFeatures)
	case KDJ:
		response = toKDJResponse(slicedFeatures)
	case OBV:
		response = toOBVFeatureResponse(slicedFeatures)
	case CCI:
		response = toCCIResponse(slicedFeatures)
	}
	return response, nil
}

// GetStocksPctChanges get stocks' day percent change
func (h *StockHandler) GetStocksPctChanges(ctx context.Context, symbols []string) (
	*StocksPctChangesResponse, error,
) {
	funcLogger := h.logger.With("path", "internal/handlers/stock/GetStocksPctChanges")
	pctChangesMap, err := h.stockStore.ReadStockPctChangesMap(ctx)
	if err != nil {
		funcLogger.Error("failed to get stocks pct change map", "error", err)
		return nil, err
	}
	response := make(StocksPctChangesResponse)
	for _, symbol := range symbols {
		pctChanges, ok := pctChangesMap[symbol]
		if !ok {
			funcLogger.Warn("failed to get pct changes", "symbol", symbol)
			continue
		}
		response[symbol] = pctChanges.PctChange1D
	}
	return &response, nil
}

// THIS METHOD SHOULD BE REMOVED
// GetMarketAnalysis get market analysis data
func (h *StockHandler) GetMarketAnalysis(ctx context.Context, scope string) (any, error) {
	funcLogger := h.logger.With("path", "internal/handlers/stock/GetMarketAnalysis")
	scope = strings.ToLower(scope)
	var response any
	var err error
	switch scope {
	case StockPct:
		response, err = h.stockStore.ReadStockDayPctChanges(ctx)
		if err == nil {
			stockList := h.stockStore.GetStockList()
			response = toStockPctChangeResponse(
				response.([]repositories.StockPctChange), stockList)
		}
	case IndustryPct:
		response, err = h.stockStore.ReadIndustryPctChanges(ctx)
		if err == nil {
			response = toIndustryPctChangeResponse(
				response.([]repositories.IndustryPctChange))
		}
	default:
		err = fmt.Errorf("failed to get market analysis: %q", scope)
	}
	if err != nil {
		funcLogger.Error("get market data", "error", err)
		return nil, err
	}
	return response, nil
}

func (h *StockHandler) ValidateSymbol(symbol string) error {
	symbol = strings.ToUpper(symbol)
	if !h.stockStore.ValidateSymbol(symbol) {
		return fmt.Errorf("invalid symbol name: %q", symbol)
	}
	return nil
}

func (h *StockHandler) ValidateMarket(scope string) error {
	scope = strings.ToLower(scope)
	if !slices.Contains(marketScopes, scope) {
		return fmt.Errorf("invalid market scope: %q", scope)
	}
	return nil
}

func (h *StockHandler) ValidateWindow(window string) error {
	if _, ok := dataWindow[window]; !ok {
		return fmt.Errorf("invalid window: %q", window)
	}
	return nil
}

func (h *StockHandler) ValidateFeatureGroup(featureGroup string) error {
	featureGroup = strings.ToLower(featureGroup)
	if !slices.Contains(validFeatureGroups, featureGroup) {
		return fmt.Errorf("invalid feature group: %q", featureGroup)
	}
	return nil
}

// InvalidateCache invalidates store's lru cache and kv cache. should NEVER expose this function
// to the user-facing routes
func (h *StockHandler) InvalidateCache() *MessageResponse {
	h.stockStore.InvalidateCache()
	return &MessageResponse{Message: "Stock Cache cleared."}
}
