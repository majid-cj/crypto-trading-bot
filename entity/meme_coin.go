package entity

import (
	"fmt"
	"math"
	"strconv"
)

// MemeCoin
type MemeCoin struct {
	ChainId               string  `gorm:"type:varchar(16)"`
	TokenAddress          string  `gorm:"type:varchar(44);uniqueIndex"`
	Symbol                string  `gorm:"type:varchar(8);uniqueIndex"`
	Price                 string  `gorm:"type:longText"`
	FullyDilutedValuation string  `gorm:"type:longText"`
	MarketCap             string  `gorm:"type:longText"`
	SentimentScore        float64 `gorm:"type:float"`
	SafetyScore           uint16  `gorm:"type:smallint"`
	Flagged               bool    `gorm:"type:bool;default:false"`
}

// MemeCoins ...
type MemeCoins []MemeCoin

// DexMemeCoin ...
type DexCoinPair struct {
	ChainId      string `json:"chainId"`
	TokenAddress string `json:"tokenAddress"`
}

// DexCoinPairs ...
type DexCoinPairs []DexCoinPair

// DexMemeCoin ...
type DexMemeCoin struct {
	ChainID               string       `json:"chainId"`
	PairAddress           string       `json:"pairAddress"`
	BaseToken             BaseToken    `json:"baseToken"`
	PriceNative           string       `json:"priceNative"`
	PriceUSD              string       `json:"priceUsd"`
	Transactions          Transactions `json:"txns"`
	Liquidity             Liquidity    `json:"liquidity"`
	FullyDilutedValuation float64      `json:"fdv"`
	MarketCap             float64      `json:"marketCap"`
	URL                   string       `json:"url"`
}

// BaseToken ...
type BaseToken struct {
	Address string `json:"address"`
	Name    string `json:"name"`
	Symbol  string `json:"symbol"`
}

// Transactions ...
type Transactions struct {
	M5 Transaction `json:"m5"`
}

// Transaction ...
type Transaction struct {
	Buy  uint16 `json:"buys"`
	Sell uint16 `json:"sell"`
}

// Liquidity ...
type Liquidity struct {
	USD   float64 `json:"usd"`
	Base  float64 `json:"base"`
	Quote float64 `json:"quote"`
}

// DexMemeCoins ...
type DexMemeCoins []DexMemeCoin

// MarketCapValuable ...
func (dex *DexMemeCoin) MarketCapValuable() bool {
	marketCap := dex.MarketCap
	liquidity := dex.Liquidity.USD

	return marketCap != 0 && liquidity != 0 && (marketCap/liquidity) > 7
}

// LiquidityValuable ...
func (dex *DexMemeCoin) LiquidityValuable() bool {
	return dex.Liquidity.USD > 65000
}

// FullyDilutedValuation ...
func (dex *DexMemeCoin) FullyDilutedValuationValue() bool {
	return dex.FullyDilutedValuation < 100000000
}

func (dex *DexMemeCoin) PrepareMemeCoin(symbol string, safetyScore uint16) MemeCoin {
	return MemeCoin{
		Symbol:                symbol,
		Price:                 dex.PriceUSD,
		SafetyScore:           safetyScore,
		ChainId:               dex.ChainID,
		TokenAddress:          dex.BaseToken.Address,
		FullyDilutedValuation: fmt.Sprintf("%.2f", dex.FullyDilutedValuation),
		MarketCap:             fmt.Sprintf("%.2f", dex.MarketCap),
		SentimentScore:        0,
		Flagged:               false,
	}
}

// SolSniffer ...
type SolSniffer struct {
	TokenData TokenData `json:"tokenData"`
}

// TokenData ...
type TokenData struct {
	IndicatorData IndicatorData `json:"indicatorData"`
}

// IndicatorData ...
type IndicatorData struct {
	Score       uint16    `json:"score"`
	AuditRisk   AuditRisk `json:"auditRisk"`
	TokenSymbol string    `json:"tokenSymbol"`
}

// AuditRisk ...
type AuditRisk struct {
	FreezeDisabled bool `json:"freezeDisabled"`
	MintDisabled   bool `json:"mintDisabled"`
	LPBurned       bool `json:"lpBurned"`
	Top10Holders   bool `json:"top10Holders"`
}

func (ss *SolSniffer) GetAuditRisk() bool {
	return ss.TokenData.IndicatorData.AuditRisk.FreezeDisabled &&
		ss.TokenData.IndicatorData.AuditRisk.MintDisabled &&
		ss.TokenData.IndicatorData.AuditRisk.LPBurned &&
		ss.TokenData.IndicatorData.AuditRisk.Top10Holders &&
		ss.TokenData.IndicatorData.Score > 90
}

// RoundToTwoDecimals ...
func RoundToTwoDecimals(num float64) float64 {
	return math.Round(num*100) / 100
}

// CompareMemeCoinPrice ...
func CompareMemeCoinPrice(oldPrice string, newPrice string) bool {
	_oldPrice, _ := strconv.ParseFloat(oldPrice, 64)
	_newPrice, _ := strconv.ParseFloat(newPrice, 64)
	return _newPrice > _oldPrice
}
