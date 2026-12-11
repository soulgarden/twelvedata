// Package dictionary contains API credit costs and other Twelve Data constants.
package dictionary

// API credit cost per request.
const (
	// Market Data.
	TimeSeries      = 1
	TimeSeriesCross = 5
	Quote           = 1
	Price           = 1
	EOD             = 1
	MarketMovers    = 100

	// Reference Data - Asset Catalogs.
	Stocks           = 1
	ForexPairs       = 1
	Cryptocurrencies = 1
	ETFs             = 1
	ETFsDirectory    = 1
	Funds            = 1
	MutualFunds      = 1
	Commodities      = 1
	Bonds            = 1

	// Reference Data - Discovery.
	SymbolSearch      = 1
	CrossListings     = 40
	EarliestTimestamp = 1

	// Reference Data - Markets.
	Exchanges               = 1
	ExchangesSchedule       = 100
	CryptocurrencyExchanges = 1
	MarketState             = 1

	// Reference Data - Supporting Metadata.
	Countries               = 1
	InstrumentType          = 1
	TechnicalIndicatorsList = 1

	// Fundamentals.
	Logo                        = 1
	Profile                     = 10
	Dividends                   = 20
	DividendsCalendar           = 40
	Splits                      = 20
	SplitsCalendar              = 40
	Earnings                    = 20
	EarningsCalendar            = 40
	IPOCalendar                 = 40
	Statistics                  = 50
	PressReleases               = 1
	IncomeStatement             = 100
	IncomeStatementConsolidated = 100
	BalanceSheet                = 100
	BalanceSheetConsolidated    = 100
	CashFlow                    = 100
	CashFlowConsolidated        = 100
	OptionsExpiration           = 50
	OptionsChain                = 100
	KeyExecutives               = 1000
	MarketCapitalization        = 5
	LastChanges                 = 1

	// Currencies.
	ExchangeRate       = 1
	CurrencyConversion = 1

	// ETFs.
	ETFFullData    = 800
	ETFSummary     = 200
	ETFPerformance = 200
	ETFRisk        = 200
	ETFComposition = 200
	ETFsFamilies   = 1
	ETFsTypes      = 1

	// Mutual Funds.
	MFsDirectory     = 1
	MFFullData       = 1000
	MFSummary        = 200
	MFPerformance    = 200
	MFRisk           = 200
	MFRatings        = 200
	MFComposition    = 200
	MFPurchaseInfo   = 200
	MFSustainability = 200
	MFsFamilies      = 1
	MFsTypes         = 1

	// Technical Indicators.
	IndividualIndicators = 1
	BBands               = 1
	SMA                  = 1
	EMA                  = 1
	ADX                  = 1
	MACD                 = 1
	RSI                  = 1
	Stoch                = 1
	PercentB             = 1
	ATR                  = 1
	VWAP                 = 1
	MA                   = 1
	WMA                  = 1
	DEMA                 = 1
	TEMA                 = 1
	TRMA                 = 1
	KAMA                 = 1
	SAR                  = 1
	CCI                  = 1
	WillR                = 1
	ROC                  = 1
	MOM                  = 1
	OBV                  = 1
	AD                   = 1
	NATR                 = 1
	TR                   = 1
	CustomIndicators     = 20

	// Analysis.
	EarningsEstimate         = 20
	RevenueEstimate          = 20
	EPSTrend                 = 20
	EPSRevisions             = 20
	GrowthEstimates          = 20
	Recommendations          = 100
	PriceTarget              = 75
	AnalystRatingsSnapshot   = 75
	AnalystRatingsUSEquities = 200

	// Regulatory.
	InsiderTransactions  = 200
	EDGARFilings         = 50
	InstitutionalHolders = 1500
	FundHolders          = 1500
	DirectHolders        = 1500
	TaxInformation       = 50
	SanctionedEntities   = 50

	// Advanced.
	Usage = 1

	// WebSocket.
	RealTimePrice = 1
)
