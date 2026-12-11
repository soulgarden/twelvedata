# Twelve data go api client

[![Go Report Card](https://goreportcard.com/badge/github.com/soulgarden/twelvedata)](https://goreportcard.com/report/github.com/soulgarden/twelvedata)
![Tests and linters](https://github.com/soulgarden/twelvedata/actions/workflows/main.yml/badge.svg)

## Install

```bash
go get github.com/soulgarden/twelvedata@latest
```

Requires Go 1.25 or newer. CI validates the latest patch releases of Go 1.25 and Go 1.26.

If you're upgrading from `v0.1.x`, see `MIGRATION.md`.

# Covered:

## Market data

* [x] Time series **High demand**
* [x] Time series cross
* [x] Quote **High demand**
* [x] Latest price **High demand**
* [x] End of day price
* [x] Market movers **High demand**

## Reference Data

### Asset Catalogs
* [x] Stocks
* [x] Forex pairs
* [x] Cryptocurrency pairs
* [x] ETFs
* [x] Funds
* [x] Commodities
* [x] Fixed income

### Discovery
* [x] Symbol search **High demand**
* [x] Cross listings
* [x] Earliest timestamp

### Markets
* [x] Exchanges **High demand**
* [x] Exchanges schedule
* [x] Cryptocurrency exchanges
* [x] Market state

### Supporting Metadata
* [x] Countries
* [x] Instrument type
* [x] Technical indicators

## Fundamentals

* [x] Logo
* [x] Profile **Useful**
* [x] Dividends
* [x] Dividends calendar
* [x] Splits
* [x] Splits calendar
* [x] Earnings
* [x] Earnings calendar
* [x] IPO calendar
* [x] Statistics
* [x] Press releases **New**
* [x] Income statement
* [x] Income statement consolidated **New**
* [x] Balance sheet
* [x] Balance sheet consolidated **New**
* [x] Cash flow
* [x] Cash flow consolidated **New**
* [x] Key executives **Useful**
* [x] Market capitalization **New**
* [x] Last changes **New**

## Currencies

* [x] Exchange rate
* [x] Currency conversion **Useful**

## ETFs

* [x] ETFs directory **Useful**
* [x] ETF full data **High demand**
* [x] Summary
* [x] Performance **High demand**
* [x] Risk
* [x] Composition **High demand**
* [x] ETFs families
* [x] ETFs types

## Mutual Funds

* [x] MFs directory **Useful**
* [x] MF full data **High demand**
* [x] Summary
* [x] Performance **High demand**
* [x] Risk
* [x] Ratings
* [x] Composition **High demand**
* [x] Purchase info
* [x] Sustainability
* [x] MFs families
* [x] MFs types

## Technical Indicators

### Overlap Studies
* [x] Bollinger Bands **High demand**
* [x] Double Exponential Moving Average (DEMA)
* [x] Exponential Moving Average (EMA) **High demand**
* [ ] Hilbert Transform Instantaneous Trendline
* [ ] Ichimoku Cloud
* [x] Kaufman Adaptive Moving Average (KAMA)
* [ ] Keltner Channel
* [x] Moving Average
* [ ] MESA Adaptive Moving Average (MAMA)
* [ ] McGinley Dynamic Indicator
* [ ] Midpoint
* [ ] Midprice
* [ ] Pivot Points High Low
* [x] Parabolic Stop and Reverse (SAR)
* [ ] Parabolic Stop and Reverse Extended (SAREXT)
* [x] Simple Moving Average (SMA) **High demand**
* [ ] Triple Exponential Moving Average (T3MA)
* [x] Triple Exponential Moving Average (TEMA)
* [x] Triangular Moving Average
* [x] Volume Weighted Average Price
* [x] Weighted Moving Average

### Momentum Indicators
* [x] Average Directional Index (ADX) **High demand**
* [ ] Average Directional Movement Index Rating
* [ ] Absolute Price Oscillator
* [ ] Aroon Indicator
* [ ] Aroon Oscillator
* [ ] Balance of Power
* [x] Commodity Channel Index
* [ ] Chande Momentum Oscillator
* [ ] Coppock Curve
* [ ] Connors Relative Strength Index
* [ ] Detrended Price Oscillator
* [ ] Directional Movement Index
* [ ] Know Sure Thing
* [x] Moving Average Convergence Divergence (MACD) **High demand**
* [ ] MACD Slope
* [ ] MACD Extension
* [ ] Money Flow Index
* [ ] Minus Directional Indicator
* [ ] Minus Directional Movement
* [x] Momentum
* [x] Percent B **High demand**
* [ ] Plus Directional Indicator
* [ ] Plus Directional Movement
* [ ] Percentage Price Oscillator
* [x] Rate of Change
* [ ] Rate of Change Percentage
* [ ] Rate of Change Ratio
* [ ] Rate of Change Ratio 100
* [x] Relative Strength Index (RSI) **High demand**
* [x] Stochastic Oscillator **High demand**
* [ ] Stochastic Fast
* [ ] Stochastic Relative Strength Index
* [ ] Ultimate Oscillator
* [x] Williams %R

### Volume Indicators
* [x] Accumulation/Distribution
* [ ] Accumulation/Distribution Oscillator
* [x] On Balance Volume
* [ ] Relative Volume

### Volatility Indicators
* [x] Average True Range (ATR)
* [x] Normalized Average True Range (NATR)
* [ ] Supertrend
* [ ] Supertrend Heikin Ashi candles
* [x] True Range

### Price Transform
* [ ] Addition
* [ ] Average
* [ ] Average Price
* [ ] Ceiling
* [ ] Division
* [ ] Exponential
* [ ] Floor
* [ ] Heikinashi Candles
* [ ] High, Low, Close Average
* [ ] Natural Logarithm
* [ ] Base-10 Logarithm
* [ ] Median Price
* [ ] Multiplication
* [ ] Square Root
* [ ] Subtraction
* [ ] Summation
* [ ] Typical Price
* [ ] Weighted Close Price

### Cycle Indicators
* [ ] Hilbert Transform Dominant Cycle Period
* [ ] Hilbert Transform Dominant Cycle Phase
* [ ] Hilbert Transform Phasor Components
* [ ] Hilbert Transform Sine Wave
* [ ] Hilbert Transform Trend vs Cycle Mode

### Statistic Functions
* [ ] Beta Indicator
* [ ] Correlation
* [ ] Linear Regression
* [ ] Linear Regression Angle
* [ ] Linear Regression Intercept
* [ ] Linear Regression Slope
* [ ] Maximum
* [ ] Maximum Index
* [ ] Minimum
* [ ] Minimum Index
* [ ] Minimum and Maximum
* [ ] Minimum and Maximum Index
* [ ] Standard Deviation
* [ ] Time Series Forecast
* [ ] Variance

## Analysis

* [x] Earnings estimate **Useful**
* [x] Revenue estimate
* [x] EPS trend
* [x] EPS revisions
* [x] Growth estimates
* [x] Recommendations **High demand**
* [x] Price target **High demand**
* [x] Analyst ratings snapshot
* [x] Analyst ratings US equities

## Regulatory

* [x] EDGAR filings
* [x] Insider transaction
* [x] Institutional holders
* [x] Fund holders
* [x] Direct holders
* [x] Tax information
* [x] Sanctioned entities

## Advanced

* [x] Batches **Useful**
* [x] API usage

## WebSocket

* [x] Real-time price **Useful**


# Usage

[http example](https://github.com/soulgarden/twelvedata/blob/main/examples/etf_example/etfs.go)

[ws example](https://github.com/soulgarden/twelvedata/blob/main/examples/ws_example/ws.go)

[error handling example](https://github.com/soulgarden/twelvedata/blob/main/examples/error_handling/error_handling.go)
