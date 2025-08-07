package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"

	"github.com/majid-cj/crypto-trading-bot/config"
	"github.com/majid-cj/crypto-trading-bot/entity"
	"github.com/majid-cj/crypto-trading-bot/repository"
)

// MemeCoinAPI ...
type MemeCoinAPI struct {
	Config *config.AppConfig
}

// NewMemeCoinAPI creates a new MemeCoinAPI instance.
func NewMemeCoinAPI(config *config.AppConfig) *MemeCoinAPI {
	return &MemeCoinAPI{
		Config: config,
	}
}

var _ repository.AppConfigRepository = &MemeCoinAPI{}

const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

var seededRand *rand.Rand = rand.New(rand.NewSource(time.Now().UnixNano()))

// String ...
func String(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return "$" + string(b)
}

// GetDexScreenerCoinPairs ...
func (dex *MemeCoinAPI) GetDexScreenerCoinPairs(ctx context.Context) {
	ticker := time.NewTicker(time.Second * 30)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			req, err := http.NewRequestWithContext(ctx, "GET", dex.Config.PairURL, nil)
			if err != nil {
				dex.Config.ErrChan <- err
				continue
			}
			client := &http.Client{Timeout: 10 * time.Second}
			res, err := client.Do(req)
			if err != nil {
				dex.Config.ErrChan <- err
				continue
			}
			body, err := io.ReadAll(res.Body)
			if err != nil {
				dex.Config.ErrChan <- err
				res.Body.Close()
				continue
			}
			res.Body.Close()

			var coins entity.DexCoinPairs
			if err := json.Unmarshal(body, &coins); err != nil {
				dex.Config.ErrChan <- err
				continue
			}
			for _, value := range coins {
				if value.ChainId == "solana" {
					URL := fmt.Sprintf("%s/solana/%s", dex.Config.CoinURL, value.TokenAddress)
					select {
					case dex.Config.DexCoinURL <- URL:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}
}

// GetDexScreenerMemeCoins ...
func (dex *MemeCoinAPI) GetDexScreenerMemeCoins(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case URL, ok := <-dex.Config.DexCoinURL:
			if !ok {
				return
			}
			req, err := http.NewRequestWithContext(ctx, "GET", URL, nil)
			if err != nil {
				dex.Config.ErrChan <- err
				continue
			}
			client := &http.Client{Timeout: 10 * time.Second}
			res, err := client.Do(req)
			if err != nil {
				dex.Config.ErrChan <- err
				continue
			}
			body, err := io.ReadAll(res.Body)
			if err != nil {
				dex.Config.ErrChan <- err
				res.Body.Close()
				continue
			}
			res.Body.Close()

			var dexMemeCoin entity.DexMemeCoins
			if err := json.Unmarshal(body, &dexMemeCoin); err != nil {
				dex.Config.ErrChan <- err
				continue
			}
			if len(dexMemeCoin) > 0 {
				memeCoin := dexMemeCoin[0]
				if memeCoin.LiquidityValuable() && memeCoin.MarketCapValuable() {
					memeCoin.URL = fmt.Sprintf("%s/%s", dex.Config.SolSnifferURL, memeCoin.BaseToken.Address)
					select {
					case dex.Config.DexMemeCoin <- memeCoin:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}
}

// GetMemeCoinsSolSnifferStatus ...
func (dex *MemeCoinAPI) GetMemeCoinsSolSnifferStatus(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case dexMemeCoin, ok := <-dex.Config.DexMemeCoin:
			if !ok {
				return
			}
			coin, err := dex.Config.SaveMemeCoin(dexMemeCoin.PrepareMemeCoin(String(5), uint16(rand.Intn(100))))
			if err != nil {
				dex.Config.ErrChan <- err
				continue
			}
			select {
			case dex.Config.MemeCoin <- coin:
			case <-ctx.Done():
				return
			}
		}
	}
}

// MemeCoinPriceUpdate ...
func (dex *MemeCoinAPI) MemeCoinPriceUpdate(ctx context.Context) {
	ticker := time.NewTicker(time.Millisecond * 500)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			coins, _, _ := dex.Config.GetMemeCoins()
			for _, value := range coins {
				URL := fmt.Sprintf("%s/%s%s", dex.Config.CoinURL, value.ChainId, value.TokenAddress)
				req, err := http.NewRequestWithContext(ctx, "GET", URL, nil)
				if err != nil {
					dex.Config.ErrChan <- err
					continue
				}
				client := &http.Client{Timeout: 10 * time.Second}
				res, err := client.Do(req)
				if err != nil {
					dex.Config.ErrChan <- err
					continue
				}
				body, err := io.ReadAll(res.Body)
				if err != nil {
					dex.Config.ErrChan <- err
					res.Body.Close()
					continue
				}
				res.Body.Close()
				var dexMemeCoin entity.DexMemeCoins
				if err := json.Unmarshal(body, &dexMemeCoin); err != nil {
					dex.Config.ErrChan <- err
					continue
				}
				if len(dexMemeCoin) > 0 {
					memeCoin := dexMemeCoin[0]
					if memeCoin.LiquidityValuable() && memeCoin.MarketCapValuable() {
						memeCoin.URL = fmt.Sprintf("%s/%s", dex.Config.SolSnifferURL, memeCoin.BaseToken.Address)
						select {
						case dex.Config.DexMemeCoin <- memeCoin:
						case <-ctx.Done():
							return
						}
					}
				}
			}
		}
	}
}

// GetMemeCoinsSolSnifferStatus ...
// func (dex *MemeCoinAPI) GetMemeCoinsSolSnifferStatus(ctx context.Context) {
// 	for {
// 		select {
// 		case <-ctx.Done():
// 			return
// 		case dexMemeCoin, ok := <-dex.Config.DexMemeCoin:
// 			if !ok {
// 				return
// 			}
// 			req, _ := http.NewRequest("GET", dexMemeCoin.URL, nil)
// 			res, err := http.DefaultClient.Do(req)
// 			if err != nil {
// 				dex.Config.ErrChan <- err
// 				continue
// 			}
// 			body, err := io.ReadAll(res.Body)
// 			if err != nil {
// 				dex.Config.ErrChan <- err
// 				continue
// 			}
// 			res.Body.Close()
// 			var solSniffer entity.SolSniffer
// 			err = json.Unmarshal(body, &solSniffer)
// 			if err != nil {
// 				dex.Config.ErrChan <- err
// 				continue
// 			}
// 			if solSniffer.GetAuditRisk() {
// 				dex.Config.SaveMemeCoin(dexMemeCoin.PrepareMemeCoin(solSniffer.TokenData.IndicatorData.TokenSymbol, solSniffer.TokenData.IndicatorData.Score))
// 			}
// 			coin, err := dex.Config.SaveMemeCoin(dexMemeCoin.PrepareMemeCoin(solSniffer.TokenData.IndicatorData.TokenSymbol, solSniffer.TokenData.IndicatorData.Score))
// 			if err != nil {
// 				dex.Config.ErrChan <- err
// 				continue
// 			}
// 			select {
// 			case dex.Config.MemeCoin <- coin:
// 			case <-ctx.Done():
// 				return
// 			}
// 		}
// 	}
// }
