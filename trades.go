package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/Kialakun/gotradebot/ctrader"
	"github.com/Kialakun/gotradebot/stubs/openapi"
)

var BUY_TARGET_PRICE *float64 = nil
var SELL_TARGET_PRICE *float64 = nil

type TradeState struct {
	EN                      bool
	Tradeside               string
	TradeVolume             int64
	TradeRelativeStopLoss   int64
	TradeTargetPrice        float64
	TradeRelativeTakeProfit int64
	TradeTrailingStopLoss   bool
	PositionPrice           int64
	PositionTradeside       *openapi.ProtoOATradeSide
	PositionTimestamp       int64
	PositionOpened          bool
	PositionID              int64
	OrderID                 int64
	OrderSent               bool
	PositionVolume          int64
	AllowOpenTrades         bool
	AllowCloseTrades        bool
	AllowBUY                bool
	AllowSELL               bool
	CheckFractals           bool
	CheckSweep              bool
	TriggerMethod           string
}

// checks whether a rangebar is less/greater than the last fractal for sell/buy.
func checkFractal(tradeside string, rangebar ctrader.Rangebar, last_fractal int64, check bool) bool {
	if !check {
		return true
	}
	switch tradeside {
	case "SELL":
		if rangebar.High < last_fractal-PIPRANGE {
			return true
		}
	case "BUY":
		if rangebar.Low > last_fractal+PIPRANGE {
			return true
		}
	default:
		log.Println("tradeside mismatch")
	}
	return false
}

// checks whether or not to engage the trade, i.e: OVERBOUGHT when
// stochac=stic is greater than 80%
func checkEngage(stochastic float64) (bool, string) {
	tradesides := []string{"SELL", "BUY"}
	for _, tradeside := range tradesides {
		switch tradeside {
		case "SELL":
			if stochastic >= STOCHASTIC_SELL_OPEN_TARGET {
				return true, "SELL"
			}
		case "BUY":
			if stochastic <= STOCHASTIC_BUY_OPEN_TARGET {
				return true, "BUY"
			}
		}
	}
	return false, ""
}

func TestForCloseTrade(price int64) {
	tradeside := *TRADESTATE.PositionTradeside
	switch tradeside {
	case openapi.ProtoOATradeSide_BUY:
		supportstopprice := updateStopLossPrice("BUY", price, TRADESTATE.PositionPrice, TRADESTATE.TradeRelativeStopLoss)
		if supportstopprice != 0 {
			// change only when there is a value
			SUPPORT_STOP_PRICE = &supportstopprice
		}
		checkCloseTrade("BUY", TRADESTATE.PositionPrice, price, TRADESTATE.TradeRelativeStopLoss, *SUPPORT_STOP_PRICE)
	case openapi.ProtoOATradeSide_SELL:
		resistancestopprice := updateStopLossPrice("SELL", price, TRADESTATE.PositionPrice, TRADESTATE.TradeRelativeStopLoss)
		if resistancestopprice != 0 {
			// change only when there is a value
			RESISTANCE_STOP_PRICE = &resistancestopprice
		}
		checkCloseTrade("SELL", TRADESTATE.PositionPrice, price, TRADESTATE.TradeRelativeStopLoss, *RESISTANCE_STOP_PRICE)
	}
}

// update stop loss price to make sure break even occurs
func updateStopLossPrice(tradeside string, price, entryPrice, relativeStopLoss int64) int64 {
	switch tradeside {
	case "SELL":
		if price <= entryPrice-relativeStopLoss {
			return entryPrice
		}
	case "BUY":
		if price >= entryPrice+relativeStopLoss {
			return entryPrice
		}
	}
	return 0
}

func checkCloseTrade(tradeside string, entryPrice, price int64, stoploss int64, stopLossPrice int64) {
	switch tradeside {
	case "SELL":
		if stopLossPrice == 0 {
			if price > entryPrice+stoploss {
				CLOSETRADEQ <- TRADESTATE
			}
		} else {
			if price > stopLossPrice {
				CLOSETRADEQ <- TRADESTATE
			}
		}
	case "BUY":
		if stopLossPrice == 0 {
			if price < entryPrice-stoploss {
				CLOSETRADEQ <- TRADESTATE
			}
		} else {
			if price < stopLossPrice {
				CLOSETRADEQ <- TRADESTATE
			}
		}
	}
}

// check stochastic condition
func checkStochastic(tradeside string, stochastic, target float64) bool {
	switch tradeside {
	case "SELL":
		if stochastic < target {
			return true
		}
	case "BUY":
		if stochastic > target {
			return true
		}
	}
	return false
}

// Tests whether open trade conditions are met
func TestForOpenTrade(rangebar ctrader.Rangebar, k float64, w window) {
	log.Println("Last Fractal:", w.highFractals.GetLatestFractal().Price, rangebar.Close)
	if !TRADESTATE.EN {
		TRADESTATE.EN, TRADESTATE.Tradeside = checkEngage(k)
		return
	}
	if TRADESTATE.EN {
		switch TRADESTATE.Tradeside {
		case "BUY":
			if checkStochastic("BUY", k, STOCHASTIC_BUY_OPEN_TARGET) &&
				checkFractal("BUY", rangebar, int64(w.lowFractals.GetLatestFractal().Price), TRADESTATE.CheckFractals) {
				// clear any pending setups
				ClearSupport()
				if TRADESTATE.OrderID != 0 {
					CancelAllOrders()
				}
				// setup trade
				TRADESTATE.PositionTimestamp = int64(rangebar.GetUtcTimestampInMinutes())
				SetSupportResistanceAndStopPrice("BUY", rangebar)
				if TRADESTATE.AllowOpenTrades && !TRADESTATE.OrderSent {
					log.Println("BUY target:", *BUY_TARGET_PRICE)
					trade := TRADESTATE
					trade.Tradeside = "BUY"
					trade.TradeTargetPrice = *BUY_TARGET_PRICE
					OPENTRADEQ <- trade
					TRADESTATE.OrderSent = true
				}
			}
			TRADESTATE.EN = false // release engage, if not released every consecutive tick will be triggered
			return
		case "SELL":
			if checkStochastic("SELL", k, STOCHASTIC_SELL_OPEN_TARGET) &&
				checkFractal("SELL", rangebar, int64(w.highFractals.GetLatestFractal().Price), TRADESTATE.CheckFractals) {
				// clear any pending setups
				ClearResistance()
				if TRADESTATE.OrderID != 0 {
					CancelAllOrders()
				}
				// setup trade
				TRADESTATE.PositionTimestamp = int64(rangebar.GetUtcTimestampInMinutes())
				SetSupportResistanceAndStopPrice("SELL", rangebar)
				if TRADESTATE.AllowOpenTrades && !TRADESTATE.OrderSent {
					log.Println("SELL target:", *SELL_TARGET_PRICE)
					trade := TRADESTATE
					trade.Tradeside = "SELL"
					trade.TradeTargetPrice = *SELL_TARGET_PRICE
					OPENTRADEQ <- trade
					TRADESTATE.OrderSent = true
				}
			}
			TRADESTATE.EN = false // release engage, if not released every consecutive tick will be triggered
			return
		default:
			log.Println("no tradeside provided or mismatch in tradeside")
		}
	}
}

// Watches for open trades on the trade channel
func WatchTradeChannelsRoutine(ctx context.Context, wg *sync.WaitGroup) {
	for {
		select {
		case trade := <-OPENTRADEQ:
			log.Println("open trade received, processing...")
			if trade.OrderID != 0 {
				log.Println("cancelling all pending orders...")
				CancelAllOrders()
			}
			if TESTING {
				t := time.Unix(trade.PositionTimestamp, 0)
				log.Println("OPEN TRADE -> H", t.Hour(), "M", t.Minute(), trade.Tradeside, trade.PositionPrice)
				continue
			}
			trade.OpenTrade()
			log.Println("copying open stop order trade...")
			CopyStopOrder(trade)
		case trade := <-CLOSETRADEQ:
			if TESTING {
				t := time.Unix(trade.PositionTimestamp, 0)
				log.Println("CLOSE TRADE -> H", t.Hour(), "M", t.Minute(), trade.Tradeside, trade.PositionPrice)
				mu.Lock()
				TRADESTATE = DEFAULT_TRADESTATE
				mu.Unlock()
				continue
			}
			log.Println("closing trade received...")
			trade.CloseTrade()
			log.Println("copying close trade...")
			CopyCloseTrade()
		case <-ctx.Done():
			wg.Done()
			return
		default:
			if TESTING {
				time.Sleep(1 * time.Second)
				log.Println("trades beat.")
			}
		}
	}
}

// close trade for the trade state
func (trade TradeState) CloseTrade() {
	if trade.PositionID == 0 {
		log.Println("CloseTrade() -> Error: NO Order Position provided")
		return
	}
	err := CLIENT.SendMessage(ctrader.CloseOrderReq(trade.PositionID, trade.TradeVolume, APP.TradeAccountID))
	if err != nil {
		panic(err)
	}
}

// opens a trade for the trade state
func (trade TradeState) OpenTrade() {
	if trade.Tradeside == "" {
		log.Println("OpenTrade() -> Error: no tradeside provided")
		return
	}
	tradeside := openapi.ProtoOATradeSide(openapi.ProtoOATradeSide_value[trade.Tradeside])
	// triggerMethod := openapi.ProtoOAOrderTriggerMethod_DOUBLE_TRADE
	// err := CLIENT.SendMessage(ctrader.NewStopOrderReq(tradeside, APP.TradeSymbolID, trade.TradeVolume, APP.TradeAccountID, trade.TradeTargetPrice, triggerMethod, nil, &trade.TradeRelativeTakeProfit, nil))
	err := CLIENT.SendMessage(ctrader.NewMarketOrderReq(tradeside, APP.TradeSymbolID, trade.TradeVolume, APP.TradeAccountID, nil, &trade.TradeRelativeTakeProfit, nil))
	if err != nil {
		panic(err)
	}
}

// TARGET_PRICE_SWEEP_PIPS is the number of pips to wait for on market makers trying
var TARGET_PRICE_SWEEP_PIPS float64 = 6 * 0.1 // 10 PIPS

func CheckTargetPrice(tradeside string, price float64, target float64, checkSweep bool) bool {
	switch tradeside {
	case "SELL":
		if checkSweep {
			target = target + TARGET_PRICE_SWEEP_PIPS
		}
		if price > target {
			return true
		}
	case "BUY":
		if checkSweep {
			target = target - TARGET_PRICE_SWEEP_PIPS
		}
		if price < target {
			return true
		}
	}
	return false
}
