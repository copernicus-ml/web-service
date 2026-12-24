package transport

import "github.com/copernicus-ml/web-service/internal/repositories"

type MessageResponse struct {
	Message string `json:"message"`
}

type StockInfoResponse struct {
	Symbol       string  `json:"symbol"`
	CompanyName  string  `json:"company_name"`
	Sector       string  `json:"sector"`
	SubIndustry  string  `json:"sub_industry"`
	Headquarters string  `json:"headquarters"`
	Founded      string  `json:"founded"`
	Price        float32 `json:"price"`
	PctChange    float32 `json:"pct_change"`
}

type StocksPctChangesResponse map[string]float32

type StockPriceResponse struct {
	Symbol   string  `json:"symbol"`
	Date     string  `json:"date"`
	Open     float32 `json:"open"`
	Close    float32 `json:"close"`
	High     float32 `json:"high"`
	Low      float32 `json:"low"`
	Volume   float32 `json:"volume"`
	Turnover float32 `json:"turnover"`
}

func toStockPricesResponse(raw []repositories.StockPrice) []StockPriceResponse {
	response := make([]StockPriceResponse, len(raw))
	for i, price := range raw {
		response[i] = StockPriceResponse{
			Symbol:   price.Symbol,
			Date:     price.Date,
			Open:     price.Open,
			Close:    price.Close,
			High:     price.High,
			Low:      price.Low,
			Volume:   price.Volume,
			Turnover: price.Turnover,
		}
	}
	return response
}

type PriceMomentumResponse struct {
	Date       string  `json:"date"`
	Ma5        float32 `json:"ma_5"`
	Ma20       float32 `json:"ma_20"`
	Ma60       float32 `json:"ma_60"`
	Ma5Bias    float32 `json:"ma_5_bias"`
	Ma20Bias   float32 `json:"ma_20_bias"`
	Ma60Bias   float32 `json:"ma_60_bias"`
	Return5d   float32 `json:"return_5d"`
	Return20d  float32 `json:"return_20d"`
	Return60d  float32 `json:"return_60d"`
	UpRatio5d  float32 `json:"up_ratio_5d"`
	UpRatio20d float32 `json:"up_ratio_20d"`
}

func toPriceMomentumResponse(raw []repositories.StockFeature) []PriceMomentumResponse {
	response := make([]PriceMomentumResponse, len(raw))
	for i, features := range raw {
		response[i] = PriceMomentumResponse{
			Date:       features.Date,
			Ma5:        features.Ma5,
			Ma20:       features.Ma20,
			Ma60:       features.Ma60,
			Ma5Bias:    features.Ma5Bias,
			Ma20Bias:   features.Ma20Bias,
			Ma60Bias:   features.Ma60Bias,
			Return5d:   features.Return5d,
			Return20d:  features.Return20d,
			Return60d:  features.Return60d,
			UpRatio5d:  features.UpRatio5d,
			UpRatio20d: features.UpRatio20d,
		}
	}
	return response
}

type VolumeMomentumResponse struct {
	Date           string  `json:"date"`
	VolMa5Bias     float32 `json:"vol_ma_5_bias"`
	VolMa10Bias    float32 `json:"vol_ma_10_bias"`
	VolMa20Bias    float32 `json:"vol_ma_20_bias"`
	VolMa60Bias    float32 `json:"vol_ma_60_bias"`
	VolChange5d    float32 `json:"vol_change_5d"`
	VolChange10d   float32 `json:"vol_change_10d"`
	VolChange20d   float32 `json:"vol_change_20d"`
	VolChange60d   float32 `json:"vol_change_60d"`
	VolMa510Ratio  float32 `json:"vol_ma_5_10_ratio"`
	VolMa1020Ratio float32 `json:"vol_ma_10_20_ratio"`
	VolMa2060Ratio float32 `json:"vol_ma_20_60_ratio"`
}

func toVolumeMomentumResponse(raw []repositories.StockFeature) []VolumeMomentumResponse {
	response := make([]VolumeMomentumResponse, len(raw))
	for i, features := range raw {
		response[i] = VolumeMomentumResponse{
			Date:           features.Date,
			VolMa5Bias:     features.VolMa5Bias,
			VolMa10Bias:    features.VolMa10Bias,
			VolMa20Bias:    features.VolMa20Bias,
			VolMa60Bias:    features.VolMa60Bias,
			VolChange5d:    features.VolChange5d,
			VolChange10d:   features.VolChange10d,
			VolChange20d:   features.VolChange20d,
			VolChange60d:   features.VolChange60d,
			VolMa510Ratio:  features.VolMa510Ratio,
			VolMa1020Ratio: features.VolMa1020Ratio,
			VolMa2060Ratio: features.VolMa2060Ratio,
		}
	}
	return response
}

type VolatilityResponse struct {
	Date           string  `json:"date"`
	VolatilityLog  float32 `json:"volatility_log"`
	VolatilityRank float32 `json:"volatility_rank"`
}

func toVolatilityResponse(raw []repositories.StockFeature) []VolatilityResponse {
	response := make([]VolatilityResponse, len(raw))
	for i, features := range raw {
		response[i] = VolatilityResponse{
			Date:           features.Date,
			VolatilityLog:  features.VolatilityLog,
			VolatilityRank: features.VolatilityRank,
		}
	}
	return response
}

type OBVFeatureResponse struct {
	Date                string  `json:"date"`
	ObvStrength5        float32 `json:"obv_strength_5"`
	ObvStrength20       float32 `json:"obv_strength_20"`
	ObvStrengthAccel520 float32 `json:"obv_strength_accel_5_20"`
}

func toOBVFeatureResponse(raw []repositories.StockFeature) []OBVFeatureResponse {
	response := make([]OBVFeatureResponse, len(raw))
	for i, features := range raw {
		response[i] = OBVFeatureResponse{
			Date:                features.Date,
			ObvStrength5:        features.ObvStrength5,
			ObvStrength20:       features.ObvStrength20,
			ObvStrengthAccel520: features.ObvStrengthAccel520,
		}
	}
	return response
}

type MarketActivityResponse struct {
	Date                       string  `json:"date"`
	Amplitude                  float32 `json:"amplitude"`
	AmplitudeMa5               float32 `json:"amplitude_ma_5"`
	AmplitudeMa20              float32 `json:"amplitude_ma_20"`
	ActivityScore60            float32 `json:"activity_score_60"`
	ThinTradeAmplitudeScore60  float32 `json:"thin_trade_amplitude_score_60"`
	TurnoverWithoutMoveScore60 float32 `json:"turnover_without_move_score_60"`
	AmplitudeQuantile60        float32 `json:"amplitude_quantile_60"`
	TurnoverQuantile60         float32 `json:"turnover_quantile_60"`
}

func toMarketActivityResponse(raw []repositories.StockFeature) []MarketActivityResponse {
	response := make([]MarketActivityResponse, len(raw))
	for i, features := range raw {
		response[i] = MarketActivityResponse{
			Date:                       features.Date,
			Amplitude:                  features.Amplitude,
			AmplitudeMa5:               features.AmplitudeMa5,
			AmplitudeMa20:              features.AmplitudeMa20,
			ActivityScore60:            features.ActivityScore60,
			ThinTradeAmplitudeScore60:  features.ThinTradeAmplitudeScore60,
			TurnoverWithoutMoveScore60: features.TurnoverWithoutMoveScore60,
			AmplitudeQuantile60:        features.AmplitudeQuantile60,
			TurnoverQuantile60:         features.TurnoverQuantile60,
		}
	}
	return response
}

type MACDResponse struct {
	Date        string  `json:"date"`
	MacdEmaSlow float32 `json:"macd_ema_slow"`
	MacdEmaFast float32 `json:"macd_ema_fast"`
	MacdDiff    float32 `json:"macd_diff"`
	MacdDea     float32 `json:"macd_dea"`
	MacdHist    float32 `json:"macd_hist"`
	MacdGold    int32   `json:"macd_gold"`
	MacdDead    int32   `json:"macd_dead"`
}

func toMACDResponse(raw []repositories.StockFeature) []MACDResponse {
	response := make([]MACDResponse, len(raw))
	for i, features := range raw {
		response[i] = MACDResponse{
			Date:        features.Date,
			MacdEmaSlow: features.MacdEmaSlow,
			MacdEmaFast: features.MacdEmaFast,
			MacdDiff:    features.MacdDiff,
			MacdDea:     features.MacdDea,
			MacdHist:    features.MacdHist,
			MacdGold:    features.MacdGold,
			MacdDead:    features.MacdDead,
		}
	}
	return response
}

type BollingerBandsResponse struct {
	Date       string  `json:"date"`
	BbUpper    float32 `json:"bb_upper"`
	BbLower    float32 `json:"bb_lower"`
	BbMid      float32 `json:"bb_mid"`
	BbWidth    float32 `json:"bb_width"`
	BbPosition float32 `json:"bb_position"`
}

func toBollingerBandsResponse(raw []repositories.StockFeature) []BollingerBandsResponse {
	response := make([]BollingerBandsResponse, len(raw))
	for i, features := range raw {
		response[i] = BollingerBandsResponse{
			Date:       features.Date,
			BbUpper:    features.BbUpper,
			BbLower:    features.BbLower,
			BbMid:      features.BbMid,
			BbWidth:    features.BbWidth,
			BbPosition: features.BbPosition,
		}
	}
	return response
}

type DEMAResponse struct {
	Date           string  `json:"date"`
	Dema510Fast    float32 `json:"dema_5_10_fast"`
	Dema1020Fast   float32 `json:"dema_10_20_fast"`
	Dema2060Fast   float32 `json:"dema_20_60_fast"`
	Dema510Slow    float32 `json:"dema_5_10_slow"`
	Dema1020Slow   float32 `json:"dema_10_20_slow"`
	Dema2060Slow   float32 `json:"dema_20_60_slow"`
	Dema510Spread  float32 `json:"dema_5_10_spread"`
	Dema1020Spread float32 `json:"dema_10_20_spread"`
	Dema2060Spread float32 `json:"dema_20_60_spread"`
	Dema510Gold    int32   `json:"dema_5_10_gold"`
	Dema1020Gold   int32   `json:"dema_10_20_gold"`
	Dema2060Gold   int32   `json:"dema_20_60_gold"`
	Dema510Dead    int32   `json:"dema_5_10_dead"`
	Dema1020Dead   int32   `json:"dema_10_20_dead"`
	Dema2060Dead   int32   `json:"dema_20_60_dead"`
}

func toDEMAResponse(raw []repositories.StockFeature) []DEMAResponse {
	response := make([]DEMAResponse, len(raw))
	for i, features := range raw {
		response[i] = DEMAResponse{
			Date:           features.Date,
			Dema510Fast:    features.Dema510Fast,
			Dema1020Fast:   features.Dema1020Fast,
			Dema2060Fast:   features.Dema2060Fast,
			Dema510Slow:    features.Dema510Slow,
			Dema1020Slow:   features.Dema1020Slow,
			Dema2060Slow:   features.Dema2060Slow,
			Dema510Spread:  features.Dema510Spread,
			Dema1020Spread: features.Dema1020Spread,
			Dema2060Spread: features.Dema2060Spread,
			Dema510Gold:    features.Dema510Gold,
			Dema1020Gold:   features.Dema1020Gold,
			Dema2060Gold:   features.Dema2060Gold,
			Dema510Dead:    features.Dema510Dead,
			Dema1020Dead:   features.Dema1020Dead,
			Dema2060Dead:   features.Dema2060Dead,
		}
	}
	return response
}

type RSIResponse struct {
	Date  string  `json:"date"`
	Rsi6  float32 `json:"rsi_6"`
	Rsi14 float32 `json:"rsi_14"`
}

func toRSIResponse(raw []repositories.StockFeature) []RSIResponse {
	response := make([]RSIResponse, len(raw))
	for i, features := range raw {
		response[i] = RSIResponse{
			Date:  features.Date,
			Rsi6:  features.Rsi6,
			Rsi14: features.Rsi14,
		}
	}
	return response
}

type KDJResponse struct {
	Date     string  `json:"date"`
	KdjLow9  float32 `json:"kdj_low_9"`
	KdjHigh9 float32 `json:"kdj_high_9"`
	KdjK     float32 `json:"kdj_k"`
	KdjD     float32 `json:"kdj_d"`
	KdjJ     float32 `json:"kdj_j"`
}

func toKDJResponse(raw []repositories.StockFeature) []KDJResponse {
	response := make([]KDJResponse, len(raw))
	for i, features := range raw {
		response[i] = KDJResponse{
			Date:     features.Date,
			KdjLow9:  features.KdjLow9,
			KdjHigh9: features.KdjHigh9,
			KdjK:     features.KdjK,
			KdjD:     features.KdjD,
			KdjJ:     features.KdjJ,
		}
	}
	return response
}

type CCIResponse struct {
	Date   string  `json:"date"`
	Tp     float32 `json:"tp"`
	TpSma  float32 `json:"tp_sma"`
	Cci    float32 `json:"cci"`
	CciMa5 float32 `json:"cci_ma_5"`
}

func toCCIResponse(raw []repositories.StockFeature) []CCIResponse {
	response := make([]CCIResponse, len(raw))
	for i, features := range raw {
		response[i] = CCIResponse{
			Date:   features.Date,
			Tp:     features.Tp,
			TpSma:  features.TpSma,
			Cci:    features.Cci,
			CciMa5: features.CciMa5,
		}
	}
	return response
}

// schemas for market dto
type SubIndustryWithStocks struct {
	SubIndustry string           `json:"sub_industry"`
	PctChange   float32          `json:"pct_change"`
	Stocks      []StockPctChange `json:"stocks"`
}

type StockPctChange struct {
	Symbol      string  `json:"symbol"`
	CompanyName string  `json:"company_name"`
	PctChange   float32 `json:"pct_change"`
}

type RankBySubIndustryResponse []SubIndustryWithStocks

type StockPctChangeResponse struct {
	Symbol       string  `json:"symbol"`
	CompanyName  string  `json:"company_name"`
	Sector       string  `json:"sector"`
	Date         string  `json:"date"`
	SubIndustry  string  `json:"sub_industry"`
	PctChange1D  float32 `json:"pct_change_1d"`
	PctChange5D  float32 `json:"pct_change_5d"`
	PctChange10D float32 `json:"pct_change_10d"`
	PctChange20D float32 `json:"pct_change_20d"`
}

func toStockPctChangeResponse(
	raw []repositories.StockPctChange,
) []StockPctChangeResponse {
	response := make([]StockPctChangeResponse, len(raw))
	for i, data := range raw {
		response[i] = StockPctChangeResponse{
			Symbol:       data.Symbol,
			CompanyName:  data.CompanyName,
			Sector:       data.Sector,
			Date:         data.Date,
			SubIndustry:  data.SubIndustry,
			PctChange1D:  data.PctChange1D,
			PctChange5D:  data.PctChange5D,
			PctChange10D: data.PctChange10D,
			PctChange20D: data.PctChange20D,
		}
	}
	return response
}

type StockTrendingRecord struct {
	Symbol      string  `json:"symbol"`
	CompanyName string  `json:"company_name"`
	PctChange1D float32 `json:"pct_change_1d"`
}

type StockTrendingResponse = []StockTrendingRecord

func toStockTrendingResponse(raw []repositories.StockPctChange) *StockTrendingResponse {
	response := make(StockTrendingResponse, len(raw))
	for i, stockData := range raw {
		response[i] = StockTrendingRecord{
			CompanyName: stockData.CompanyName,
			Symbol:      stockData.Symbol,
			PctChange1D: stockData.PctChange1D,
		}
	}
	return &response
}

type IndustryPctChangeResponse struct {
	SubIndustry  string  `json:"sub_industry"`
	PctChange1D  float32 `json:"pct_change_1d"`
	PctChange5D  float32 `json:"pct_change_5d"`
	PctChange10D float32 `json:"pct_change_10d"`
	PctChange20D float32 `json:"pct_change_20d"`
}

func toIndustryPctChangeResponse(raw []repositories.IndustryPctChange) []IndustryPctChangeResponse {
	response := make([]IndustryPctChangeResponse, len(raw))
	for i, data := range raw {
		response[i] = IndustryPctChangeResponse{
			SubIndustry:  data.SubIndustry,
			PctChange1D:  data.PctChange1D,
			PctChange5D:  data.PctChange5D,
			PctChange10D: data.PctChange10D,
			PctChange20D: data.PctChange20D,
		}
	}
	return response
}

// schemas for model dto
type BacktestStrategy struct {
	TopK        int     `json:"top_k"`
	EntryOffset int     `json:"entry_offset"`
	ExitOffset  int     `json:"exit_offset"`
	InitialCash float32 `json:"initial_cash"`
	BuyCost     float32 `json:"buy_cost"`
	SellCost    float32 `json:"sell_cost"`
}

type BacktestSummary struct {
	MeanIC               float32 `json:"mean_ic"`
	MeanRankIC           float32 `json:"mean_rank_ic"`
	TotalReturn          float32 `json:"total_return"`
	AnualizedReturn      float32 `json:"anualized_return"`
	AnualizedVolatility  float32 `json:"anualized_volatility"`
	MaxDrawdown          float32 `json:"max_drawdown"`
	TotalTransactionCost float32 `json:"total_transaction_cost"`
}

type TrainResultResponse struct {
	Experiment      string           `json:"experiment"`
	TrainingRunID   string           `json:"training_run_id"`
	TrainSegment    [2]string        `json:"train_segment"`
	ValidateSegment [2]string        `json:"validate_segment"`
	BacktestSegment [2]string        `json:"backtest_segment"`
	Strategy        BacktestStrategy `json:"strategy"`
	Summary         BacktestSummary  `json:"summary"`
}

func toTrainResultResponse(raw repositories.TrainResult) *TrainResultResponse {
	return &TrainResultResponse{
		Experiment:      raw.Experiment,
		TrainingRunID:   raw.TrainingRunID,
		TrainSegment:    raw.TrainSegment,
		ValidateSegment: raw.ValidateSegment,
		BacktestSegment: raw.BacktestSegment,
		Strategy:        BacktestStrategy(raw.Strategy),
		Summary:         BacktestSummary(raw.Summary),
	}
}

type BacktestRecord struct {
	Date     string  `json:"date"`
	Nav      float32 `json:"nav"`
	Drawdown float32 `json:"drawdown"`
}

type BacktestReportResponse []*BacktestRecord

func toBacktestReportResponse(
	raw repositories.BacktestReport) BacktestReportResponse {
	response := make(BacktestReportResponse, len(raw))
	for i, record := range raw {
		parsedRecord := BacktestRecord{
			Date:     record.Date,
			Nav:      record.Nav,
			Drawdown: record.Drawdown,
		}
		response[i] = &parsedRecord
	}
	return response
}

type TradeRecord struct {
	Date       string  `json:"date"`
	SignalDate string  `json:"signal_date"`
	Instrument string  `json:"instrument"`
	Side       string  `json:"side"`
	Quantity   float32 `json:"quantity"`
	Price      float32 `json:"price"`
}

type TradeHistoryResponse []*TradeRecord

func toTradeHistoryResponse(
	raw repositories.TradeHistory) TradeHistoryResponse {
	response := make(TradeHistoryResponse, len(raw))
	for i, record := range raw {
		parsedRecord := TradeRecord{
			Date:       record.Date,
			SignalDate: record.SignalDate,
			Instrument: record.Instrument,
			Side:       record.Side,
			Quantity:   record.Quantity,
			Price:      record.Price,
		}
		response[i] = &parsedRecord
	}
	return response
}

type ICRecord struct {
	Date   string  `json:"date"`
	IC     float32 `json:"ic"`
	RankIC float32 `json:"rank_ic"`
}

type SignalMetricsResponse []*ICRecord

func toSignalMetrics(raw repositories.SignalMetrics) SignalMetricsResponse {
	response := make(SignalMetricsResponse, len(raw))
	for i, record := range raw {
		parsedRecord := ICRecord(record)
		response[i] = &parsedRecord
	}
	return response
}

type Prediction struct {
	SignalDate string  `json:"signal_date"`
	Instrument string  `json:"instrument"`
	Score      float32 `json:"score"`
	EntryDate  string  `json:"entry_date"`
	ExitDate   string  `json:"exit_date"`
}

type PredictionsResponse []*Prediction

func toPredictionsResponse(raw repositories.Predictions) PredictionsResponse {
	response := make(PredictionsResponse, len(raw))
	for i, prediction := range raw {
		response[i] = &Prediction{
			prediction.SignalDate,
			prediction.Instrument,
			prediction.Score,
			prediction.EntryDate,
			prediction.ExitDate,
		}
	}
	return response
}
