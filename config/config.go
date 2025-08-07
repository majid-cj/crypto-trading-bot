package config

import (
	"context"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gagliardetto/solana-go/rpc/jsonrpc"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/majid-cj/crypto-trading-bot/entity"
)

// AppConfig ...
type AppConfig struct {
	sync.RWMutex
	AppContext    context.Context
	CancelFunc    context.CancelFunc
	Log           *zap.SugaredLogger
	Wg            sync.WaitGroup
	ErrChan       chan error
	DexCoinURL    chan string
	DexMemeCoin   chan entity.DexMemeCoin
	MemeCoin      chan entity.MemeCoin
	DB            *gorm.DB
	Client        *rpc.Client
	KeyPair       solana.PrivateKey
	TradeConfig   TradeConfig
	PairURL       string
	CoinURL       string
	SolSnifferURL string
}

// TradeConfig ...
type TradeConfig struct {
	BuyAmount         float64
	Slippage          float64
	ProfitTarget      float64
	MoonBagPercentage float64
	StopLoss          float64
}

// NewAppConfig initializes the application configuration with a cancelable context.
func NewAppConfig(ctx context.Context) (*AppConfig, error) {
	db, err := gorm.Open(sqlite.Open("bot.db"), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	db.AutoMigrate(&entity.MemeCoin{})

	keyPair, err := solana.PrivateKeyFromBase58(os.Getenv("PHANTOM_PRIVATE_KEY"))
	if err != nil {
		return nil, err
	}

	client := rpc.NewWithCustomRPCClient(jsonrpc.NewClientWithOpts(
		os.Getenv("SOLANA_API"),
		&jsonrpc.RPCClientOpts{
			HTTPClient: &http.Client{
				Timeout: 10 * time.Second,
			},
		},
	))

	loggerConfig := zap.NewProductionConfig()
	loggerConfig.EncoderConfig.TimeKey = "timestamp"
	loggerConfig.EncoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.RFC822)
	logger, err := loggerConfig.Build()
	if err != nil {
		return nil, err
	}
	sugar := logger.Sugar()

	tradeConfig := TradeConfig{
		BuyAmount:         1.0,
		Slippage:          0.1,
		ProfitTarget:      15.0,
		MoonBagPercentage: 0.10,
		StopLoss:          0.85,
	}

	appCtx, cancel := context.WithCancel(ctx)

	return &AppConfig{
		AppContext:    appCtx,
		CancelFunc:    cancel,
		Log:           sugar,
		ErrChan:       make(chan error, 100),
		DexCoinURL:    make(chan string, 100),
		DexMemeCoin:   make(chan entity.DexMemeCoin, 100),
		MemeCoin:      make(chan entity.MemeCoin, 100),
		DB:            db,
		Client:        client,
		KeyPair:       keyPair,
		TradeConfig:   tradeConfig,
		PairURL:       os.Getenv("DEX_SCREENER_PROFILE_URL"),
		CoinURL:       os.Getenv("DEX_SCREENER_DETAIL_URL"),
		SolSnifferURL: os.Getenv("SOLSNIFFER_API_URL"),
	}, nil
}

// GetWalletBalance ...
func (config *AppConfig) GetWalletBalance() float64 {
	config.RLock()
	defer config.RUnlock()
	balance, err := config.Client.GetBalance(config.AppContext, config.KeyPair.PublicKey(), rpc.CommitmentProcessed)
	if err != nil {
		config.ErrChan <- err
		return 0
	}
	return float64(balance.Value) / 1e9
}

// Logger ...
func (config *AppConfig) Logger(log interface{}) {
	config.Log.Info(log)
}

// SaveMemeCoin ...
func (config *AppConfig) SaveMemeCoin(coin entity.MemeCoin) (entity.MemeCoin, error) {
	config.Lock()
	defer config.Unlock()
	record := config.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "token_address"}},
		DoUpdates: clause.AssignmentColumns([]string{"price", "fully_diluted_valuation", "market_cap", "sentiment_score", "safety_score", "flagged"}),
	}).Create(&coin)
	return coin, record.Error
}

// GetMemeCoins ...
func (config *AppConfig) GetMemeCoins() (entity.MemeCoins, int64, error) {
	config.Lock()
	defer config.Unlock()
	var coins entity.MemeCoins
	records := config.DB.Find(&coins)
	if records.Error != nil {
		return nil, 0, records.Error
	}
	return coins, records.RowsAffected, nil
}

// Close ...
func (config *AppConfig) Close() {
	config.Lock()
	defer config.Unlock()
	config.Log.Sync()
	sqlDB, _ := config.DB.DB()
	sqlDB.Close()
	close(config.ErrChan)
	close(config.DexCoinURL)
	close(config.DexMemeCoin)
	close(config.MemeCoin)
	config.CancelFunc()
}
