package repositories

// schmas for stock store

type StockInfo struct {
	Symbol       string
	CompanyName  string
	Sector       string
	SubIndustry  string
	Headquarters string
	DateAdded    string // Preserve YYYY-MM-DD exactly; parse later if needed.
	CIK          string
	Founded      string // string, the value can be like 2019 (1860)
}

type StockPrice struct {
	Symbol   string  `parquet:"symbol"`
	Date     string  `parquet:"date"`
	Open     float32 `parquet:"open"`
	Close    float32 `parquet:"close"`
	High     float32 `parquet:"high"`
	Low      float32 `parquet:"low"`
	Volume   float32 `parquet:"volume"`
	Turnover float32 `parquet:"turnover"`
}

type StockFeature struct {
	Symbol string `parquet:"symbol"`
	Date   string `parquet:"date"`
	// Price momentum features
	Ma5        float32 `parquet:"ma_5"`
	Ma20       float32 `parquet:"ma_20"`
	Ma60       float32 `parquet:"ma_60"`
	Ma5Bias    float32 `parquet:"ma_5_bias"`
	Ma20Bias   float32 `parquet:"ma_20_bias"`
	Ma60Bias   float32 `parquet:"ma_60_bias"`
	Return5d   float32 `parquet:"return_5d"`
	Return20d  float32 `parquet:"return_20d"`
	Return60d  float32 `parquet:"return_60d"`
	UpRatio5d  float32 `parquet:"up_ratio_5d"`
	UpRatio20d float32 `parquet:"up_ratio_20d"`

	// Volume momentum features
	VolMa5Bias     float32 `parquet:"vol_ma_5_bias"`
	VolMa10Bias    float32 `parquet:"vol_ma_10_bias"`
	VolMa20Bias    float32 `parquet:"vol_ma_20_bias"`
	VolMa60Bias    float32 `parquet:"vol_ma_60_bias"`
	VolChange5d    float32 `parquet:"vol_change_5d"`
	VolChange10d   float32 `parquet:"vol_change_10d"`
	VolChange20d   float32 `parquet:"vol_change_20d"`
	VolChange60d   float32 `parquet:"vol_change_60d"`
	VolMa510Ratio  float32 `parquet:"vol_ma_5_10_ratio"`
	VolMa1020Ratio float32 `parquet:"vol_ma_10_20_ratio"`
	VolMa2060Ratio float32 `parquet:"vol_ma_20_60_ratio"`

	// Volatility
	VolatilityLog  float32 `parquet:"volatility_log"`
	VolatilityRank float32 `parquet:"volatility_rank"`

	// OBV features
	ObvStrength5        float32 `parquet:"obv_strength_5"`
	ObvStrength20       float32 `parquet:"obv_strength_20"`
	ObvStrengthAccel520 float32 `parquet:"obv_strength_accel_5_20"`

	// Market activity features
	Amplitude                  float32 `parquet:"amplitude"`
	AmplitudeMa5               float32 `parquet:"amplitude_ma_5"`
	AmplitudeMa20              float32 `parquet:"amplitude_ma_20"`
	ActivityScore60            float32 `parquet:"activity_score_60"`
	ThinTradeAmplitudeScore60  float32 `parquet:"thin_trade_amplitude_score_60"`
	TurnoverWithoutMoveScore60 float32 `parquet:"turnover_without_move_score_60"`
	AmplitudeQuantile60        float32 `parquet:"amplitude_quantile_60"`
	TurnoverQuantile60         float32 `parquet:"turnover_quantile_60"`

	// MACD features
	MacdEmaSlow float32 `parquet:"macd_ema_slow"`
	MacdEmaFast float32 `parquet:"macd_ema_fast"`
	MacdDiff    float32 `parquet:"macd_diff"`
	MacdDea     float32 `parquet:"macd_dea"`
	MacdHist    float32 `parquet:"macd_hist"`
	MacdGold    int32   `parquet:"macd_gold"`
	MacdDead    int32   `parquet:"macd_dead"`

	// Bollinger Bands features
	BbUpper    float32 `parquet:"bb_upper"`
	BbLower    float32 `parquet:"bb_lower"`
	BbMid      float32 `parquet:"bb_mid"`
	BbWidth    float32 `parquet:"bb_width"`
	BbPosition float32 `parquet:"bb_position"`

	// DEMA features
	Dema510Fast    float32 `parquet:"dema_5_10_fast"`
	Dema1020Fast   float32 `parquet:"dema_10_20_fast"`
	Dema2060Fast   float32 `parquet:"dema_20_60_fast"`
	Dema510Slow    float32 `parquet:"dema_5_10_slow"`
	Dema1020Slow   float32 `parquet:"dema_10_20_slow"`
	Dema2060Slow   float32 `parquet:"dema_20_60_slow"`
	Dema510Spread  float32 `parquet:"dema_5_10_spread"`
	Dema1020Spread float32 `parquet:"dema_10_20_spread"`
	Dema2060Spread float32 `parquet:"dema_20_60_spread"`
	Dema510Gold    int32   `parquet:"dema_5_10_gold"`
	Dema1020Gold   int32   `parquet:"dema_10_20_gold"`
	Dema2060Gold   int32   `parquet:"dema_20_60_gold"`
	Dema510Dead    int32   `parquet:"dema_5_10_dead"`
	Dema1020Dead   int32   `parquet:"dema_10_20_dead"`
	Dema2060Dead   int32   `parquet:"dema_20_60_dead"`

	// RSI features
	Rsi6  float32 `parquet:"rsi_6"`
	Rsi14 float32 `parquet:"rsi_14"`

	// KDJ features
	KdjLow9  float32 `parquet:"kdj_low_9"`
	KdjHigh9 float32 `parquet:"kdj_high_9"`
	KdjK     float32 `parquet:"kdj_k"`
	KdjD     float32 `parquet:"kdj_d"`
	KdjJ     float32 `parquet:"kdj_j"`

	// CCI features
	Tp     float32 `parquet:"tp"`
	TpSma  float32 `parquet:"tp_sma"`
	Cci    float32 `parquet:"cci"`
	CciMa5 float32 `parquet:"cci_ma_5"`
}

type StockPctChange struct {
	Symbol       string  `parquet:"symbol"`
	CompanyName  string  `parquet:"company_name"`
	Date         string  `parquet:"date"`
	Sector       string  `parquet:"sector"`
	SubIndustry  string  `parquet:"sub_industry"`
	PctChange1D  float32 `parquet:"pct_change_1d"`
	PctChange5D  float32 `parquet:"pct_change_5d"`
	PctChange10D float32 `parquet:"pct_change_10d"`
	PctChange20D float32 `parquet:"pct_change_20d"`
}

type StockPctChangeMap map[string]StockPctChange

type IndustryPctChange struct {
	SubIndustry  string  `parquet:"sub_industry"`
	PctChange1D  float32 `parquet:"pct_change_1d"`
	PctChange5D  float32 `parquet:"pct_change_5d"`
	PctChange10D float32 `parquet:"pct_change_10d"`
	PctChange20D float32 `parquet:"pct_change_20d"`
}

// schemas for model store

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

type TrainResult struct {
	Experiment      string           `json:"experiment"`
	TrainingRunID   string           `json:"training_run_id"`
	TrainSegment    [2]string        `json:"train_segment"`
	ValidateSegment [2]string        `json:"validate_segment"`
	BacktestSegment [2]string        `json:"backtest_segment"`
	Strategy        BacktestStrategy `json:"strategy"`
	Summary         BacktestSummary  `json:"summary"`
}

type BacktestRecord struct {
	Date            string  `csv:"date"`
	Cash            float32 `csv:"cash"`
	MarketValue     float32 `csv:"market_value"`
	Equity          float32 `csv:"equity"`
	TransactionCost float32 `csv:"transaction_cost"`
	NetReturn       float32 `csv:"net_return"`
	Nav             float32 `csv:"nav"`
	Drawdown        float32 `csv:"drawdown"`
}

type BacktestReport []BacktestRecord

type TradeRecord struct {
	Date       string  `csv:"date"`
	SignalDate string  `csv:"signal_date"`
	Instrument string  `csv:"instrument"`
	Side       string  `csv:"side"`
	Quantity   float32 `csv:"quantity"`
	Price      float32 `csv:"price"`
	Notional   float32 `csv:"notional"`
	Cost       float32 `csv:"cost"`
}

type TradeHistory []TradeRecord

type ICRecord struct {
	Date   string  `csv:"date"`
	IC     float32 `csv:"ic"`
	RankIC float32 `csv:"rank_ic"`
}

type SignalMetrics []ICRecord

type Prediction struct {
	SignalDate string  `csv:"signal_date"`
	Instrument string  `csv:"instrument"`
	Score      float32 `csv:"score"`
	EntryDate  string  `csv:"entry_date"`
	ExitDate   string  `csv:"exit_date"`
}

type Predictions []Prediction

// schmas for user store

type UserRole string

const (
	RoleUser  UserRole = "user"
	RoleAdmin UserRole = "admin"
)

type UserStatus string

const (
	StatusActive    UserStatus = "active"
	StatusSuspended UserStatus = "suspended"
)

type UserPlan string

const (
	PlanFree UserPlan = "free"
	PlanPro  UserPlan = "pro"
)

type User struct {
	ID          string     `json:"id"`
	ClerkUserID string     `json:"clerk_user_id"`
	Role        UserRole   `json:"role"`
	Status      UserStatus `json:"status"`
	PlanCode    UserPlan   `json:"plan_code"`
	CreatedAt   int64      `json:"created_at"`
	UpdatedAt   int64      `json:"updated_at"`
}

type WatchlistItem struct {
	Symbol    string `json:"symbol"`
	CreatedAt int64  `json:"created_at"`
}

type WatchlistQueryResponse struct {
	Results []WatchlistItem `json:"results"`
}
