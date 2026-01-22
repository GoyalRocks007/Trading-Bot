package bot

import (
	"context"
	"sync"
	"time"
	feedclient "trading-bot/internal/client/feed_client"
	"trading-bot/internal/models"
	executionmodule "trading-bot/internal/modules/execution_module"
	ingressmodule "trading-bot/internal/modules/ingress_module"
	riskmodule "trading-bot/internal/modules/risk_module"
	tradestrategymodule "trading-bot/internal/modules/trade_strategy_module"
	"trading-bot/logger"

	"gorm.io/gorm"
)

type Bot struct {
	TotalCapital   float64
	RemCapital     float64
	Strategy       tradestrategymodule.ITradeStrategyModule
	Execution      executionmodule.IExecutionStrategy
	FeedClient     feedclient.IFeedClient
	IngressModule  ingressmodule.IIngressModule
	Bus            *models.Bus
	Risk           riskmodule.IRiskModule
	OpenPositions  map[string]*models.Position
	wg             *sync.WaitGroup
	ctx            context.Context
	cancel         context.CancelFunc
	candleDuration time.Duration
	StateRunning   bool
	StrategyType   tradestrategymodule.TradeStrategyName
	mu             sync.RWMutex
}

func NewBot(strategy tradestrategymodule.TradeStrategyName, execution executionmodule.ExecutionStrategyName, bus *models.Bus, risk riskmodule.RiskStrategyName, db *gorm.DB, candleInterval time.Duration) *Bot {
	riskInstance := riskmodule.RiskFactory(risk)
	strategyInstance := tradestrategymodule.TradeStrategyFactory(strategy, riskInstance)
	executionInstance := executionmodule.ExecutionFactory(execution, db)
	feedclientInstance := feedclient.FeedClientFactory(feedclient.ZERODHA)
	ingressmoduleInstance := ingressmodule.GetIngressModule()

	return &Bot{
		Strategy:       strategyInstance,
		Execution:      executionInstance,
		FeedClient:     feedclientInstance,
		IngressModule:  ingressmoduleInstance,
		Bus:            bus,
		Risk:           riskInstance,
		OpenPositions:  map[string]*models.Position{},
		candleDuration: candleInterval,
		StrategyType:   strategy,
		StateRunning:   false,
	}
}

func (b *Bot) Start() error {
	if !b.TryStart() {
		logger.Log.Info("bot is already running")
		return nil
	}
	logger.Log.Info("starting bot....")
	bus := models.NewBus(20000)
	b.Bus = bus
	b.wg = &sync.WaitGroup{}
	b.Strategy = tradestrategymodule.TradeStrategyFactory(b.StrategyType, b.Risk)
	b.ctx, b.cancel = context.WithCancel(context.Background())
	b.FeedClient.Start(b.wg, b.Bus)
	b.IngressModule.Runner(b.ctx, b.Bus, b.candleDuration, b.wg)
	b.Strategy.Runner(b.ctx, b.Bus, b.wg)
	b.Execution.Runner(b.ctx, b.Bus, b.wg)

	b.wg.Wait()
	b.TryStop()
	logger.Log.Info("bot stopped successfully")
	return nil
}

func (b *Bot) Stop() error {
	if !b.TryStop() {
		logger.Log.Info("bot is not running")
		return nil
	}
	logger.Log.Info("stopping bot....")
	b.FeedClient.Stop()
	if b.cancel != nil {
		b.cancel()
	}
	return nil
}

func (b *Bot) TryStart() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.StateRunning {
		return false
	}

	b.StateRunning = true
	return true
}

func (b *Bot) TryStop() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.StateRunning {
		return false
	}

	b.StateRunning = false
	return true
}
