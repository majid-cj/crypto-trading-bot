package main

import (
	"context"
	"os/signal"
	"sync"
	"syscall"

	"github.com/joho/godotenv"

	"github.com/majid-cj/crypto-trading-bot/api"
	"github.com/majid-cj/crypto-trading-bot/config"
	"github.com/majid-cj/crypto-trading-bot/entity"
)

func init() {
	_ = godotenv.Load()
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	appConfig, err := config.NewAppConfig(ctx)
	if err != nil {
		panic(err)
	}
	defer appConfig.Close()

	dex := api.NewMemeCoinAPI(appConfig)

	var records entity.MemeCoins
	appConfig.DB.Find(&records)
	appConfig.Logger(len(records))
	appConfig.Logger(records)

	var wg sync.WaitGroup
	wg.Add(4)
	go func() {
		defer wg.Done()
		dex.GetDexScreenerCoinPairs(appConfig.AppContext)
	}()
	go func() {
		defer wg.Done()
		dex.GetDexScreenerMemeCoins(appConfig.AppContext)
	}()
	go func() {
		defer wg.Done()
		dex.GetMemeCoinsSolSnifferStatus(appConfig.AppContext)
	}()
	go func() {
		defer wg.Done()
		dex.MemeCoinPriceUpdate(appConfig.AppContext)
	}()

	go func() {
		for err := range appConfig.ErrChan {
			appConfig.Logger(err)
		}
	}()

	<-appConfig.AppContext.Done()
	appConfig.Logger("Shutting down...")
	wg.Wait()
}
