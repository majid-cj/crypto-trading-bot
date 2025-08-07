package repository

import "context"

type AppConfigRepository interface {
	GetDexScreenerCoinPairs(context.Context)
	GetDexScreenerMemeCoins(context.Context)
	GetMemeCoinsSolSnifferStatus(context.Context)
	MemeCoinPriceUpdate(context.Context)
}
