package main

import (
	"sync"

	"github.com/Kialakun/gotradebot/ctrader"
)

const FRACTAL_MID_POINT int = 2
const FRACTAL_PRICE_WINDOW_MAX int = 5

var STOCHASTIC_PRICE_WINDOW_MAX int = 5

const STOCHASTIC_BUY_OPEN_TARGET float64 = 0
const STOCHASTIC_SELL_OPEN_TARGET float64 = 1
const STOCHASTIC_BUY_CLOSE_TARGET float64 = 0.1
const STOCHASTIC_SELL_CLOSE_TARGET float64 = 0.9

const DEFAULT_TRAILING bool = false
const DEFAULT_RELATIVE_STOP_LOSS int64 = 100000
const DEFAULT_RELATIVE_TAKE_PROFIT int64 = 500000
const DEFAULT_SLIPPAGE_IN_POINTS int32 = 25

var PIPRANGE int64 = 100000

const TESTING bool = false

var COPYTRADE = CopyTradeConfig{
	Accounts: map[int64]Account{
		// 24256537: {
		// 	AccountID:         24256537,
		// 	TradeVolume:       1000,
		// 	TradeVolumeFactor: 1,
		// },
		25587574: {
			AccountID:         25587574,
			TraderLogin:       3073054,
			TradeVolume:       100,
			TradeVolumeFactor: 1,
		},
	},
}
var OPENTRADEQ = make(chan TradeState)
var CLOSETRADEQ = make(chan TradeState)
var KILL = make(chan struct{})
var KILLED = make(chan struct{})

// to handle HTTP responses
type M map[string]interface{}

var WEBSOCKETQ = make(chan M, 1)
var STREAMQ = make(chan M, 1)

// channel for processing Tick data
var TICKQ = make(chan TickData, 1)
var RANGEBARQ = make(chan ctrader.Rangebar, 1)
var INIT_RANGEBARS = make(chan ctrader.Rangebar)
var APP = GetAppConfig()
var CLIENT ctrader.ClientInterface

var mu sync.RWMutex
var DEFAULT_TRADESTATE = TradeState{
	EN:                      false,
	PositionOpened:          false,
	AllowOpenTrades:         false, // DEFAULT Open trades DISABLED
	AllowCloseTrades:        true,  // DEFAULT Close trades ENABLED
	AllowBUY:                true,
	AllowSELL:               true,
	CheckFractals:           true, // DEFAULT Check Fractals ENABLED
	TradeVolume:             APP.TradeVolume,
	TradeRelativeStopLoss:   DEFAULT_RELATIVE_STOP_LOSS,
	TradeRelativeTakeProfit: DEFAULT_RELATIVE_TAKE_PROFIT,
	TradeTrailingStopLoss:   DEFAULT_TRAILING,
}
var TRADESTATE = DEFAULT_TRADESTATE
