package tradestrategymodule

import (
	"time"
	riskmodule "trading-bot/internal/modules/risk_module"
	orbstrategy "trading-bot/internal/modules/trade_strategy_module/strategy/orb"
	"trading-bot/internal/modules/utils"
)

type TradeStrategyName string

const (
	ORB TradeStrategyName = "ORB"
)

func GetCurTime() time.Time {
	curTime := time.Now()
	if utils.WithinMarketHours() {
		curTime, _ = utils.GetCurrentLocalTime()
	} else {
		curTime, _ = utils.GetParticularLocalTime(9, 15)
	}
	return curTime
}

func TradeStrategyFactory(tradeStrategyName TradeStrategyName, riskmodule riskmodule.IRiskModule) ITradeStrategyModule {
	switch tradeStrategyName {
	case ORB:
		return orbstrategy.NewORB(GetCurTime(), 15*time.Minute, riskmodule)
	default:
		return orbstrategy.NewORB(GetCurTime(), 15*time.Minute, riskmodule)
	}
}
