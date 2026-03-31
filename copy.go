package main

import (
	"log"
	"sync"

	"github.com/Kialakun/gotradebot/ctrader"
	"github.com/Kialakun/gotradebot/stubs/openapi"
)

type Account struct {
	TraderLogin       int64
	AccountID         int64   // Trade account ID
	TradeVolume       int64   // TradeVolume
	TradeVolumeFactor float64 // Trade Volume factor to be multiplied to volume
	PositionID        int64   // Trade Position ID
	OrderID           int64
	hasActiveTrade    bool // If true the account has an active trade
}

type CopyTradeConfig struct {
	Accounts map[int64]Account
	mu       sync.RWMutex
}

// authenticates copy trade accounts
func AuthenticateCopyTradeAccounts() {
	COPYTRADE.mu.RLock()
	for id, account := range COPYTRADE.Accounts {
		log.Println("authenticating copy trade account", id)
		err := CLIENT.SendMessage(ctrader.AccountAuthReq(APP.AccessToken, account.AccountID))
		if err != nil {
			panic(err)
		}
	}
	COPYTRADE.mu.RUnlock()
}

func CopyMarketOrder(trade TradeState) {
	if trade.Tradeside == "" {
		panic("no tradeside provided")
	}
	tside := trade.Tradeside
	// sl := int64(400000)
	tp := trade.TradeRelativeTakeProfit
	// trailing := true
	COPYTRADE.mu.RLock()
	for _, account := range COPYTRADE.Accounts {
		tradeside := openapi.ProtoOATradeSide(openapi.ProtoOATradeSide_value[tside])
		go func(account Account, tradeside openapi.ProtoOATradeSide) {
			err := CLIENT.SendMessage(
				ctrader.NewMarketOrderReq(
					tradeside, APP.TradeSymbolID, int64(float64(account.TradeVolume)*account.TradeVolumeFactor),
					account.AccountID, nil, &tp, nil))
			if err != nil {
				panic(err)
			}
		}(account, tradeside)
	}
	COPYTRADE.mu.RUnlock()
}

// Copy trade creates a goroutine for each copy account and sends the open trade request
func CopyStopOrder(trade TradeState) {
	if trade.Tradeside == "" {
		panic("no tradeside provided")
	}
	tside := trade.Tradeside
	// targetPrice := trade.TradeTargetPrice
	// sl := int64(400000)
	tp := trade.TradeRelativeTakeProfit
	// trailing := true
	COPYTRADE.mu.RLock()
	for _, account := range COPYTRADE.Accounts {
		tradeside := openapi.ProtoOATradeSide(openapi.ProtoOATradeSide_value[tside])
		go func(account Account, tradeside openapi.ProtoOATradeSide) {
			// triggerMethod := openapi.ProtoOAOrderTriggerMethod_DOUBLE_OPPOSITE
			// if tradeside == openapi.ProtoOATradeSide_SELL {
			// 	triggerMethod = openapi.ProtoOAOrderTriggerMethod_DOUBLE_TRADE
			// }
			// err := CLIENT.SendMessage(
			// 	ctrader.NewStopOrderReq(
			// 		tradeside, APP.TradeSymbolID, int64(float64(account.TradeVolume)*account.TradeVolumeFactor),
			// 		account.AccountID, targetPrice,
			// 		triggerMethod, nil, &tp, nil))
			err := CLIENT.SendMessage(ctrader.NewMarketOrderReq(tradeside, APP.TradeSymbolID, account.TradeVolume, account.AccountID, nil, &tp, nil))
			if err != nil {
				panic(err)
			}
		}(account, tradeside)
	}
	COPYTRADE.mu.RUnlock()
}

// Copy close pending order
func CopyClosePendingOrder() {}

// Copy trade creates a goroutine for each copy account and sends the close trade request
func CopyCloseTrade() {
	COPYTRADE.mu.Lock()
	for i, account := range COPYTRADE.Accounts {
		if account.hasActiveTrade {
			go func(account Account) {
				err := CLIENT.SendMessage(ctrader.CloseOrderReq(account.PositionID, account.TradeVolume, account.AccountID))
				if err != nil {
					panic(err)
				}
			}(account)
			account.hasActiveTrade = false
			account.PositionID = 0
			COPYTRADE.Accounts[i] = account
		}
	}
	COPYTRADE.mu.Unlock()
}

// Copies the stop loss and take profit for all copy trade accounts
func CopyAmmendTradeStopLossTakeProfit(sl, tp float64, trailing bool) {
	COPYTRADE.mu.RLock()
	for _, account := range COPYTRADE.Accounts {
		go func(account Account) {
			err := CLIENT.SendMessage(ctrader.AmmendPositionStopLossTakeProfit(account.AccountID, account.PositionID, sl, tp, trailing))
			if err != nil {
				panic(err)
			}
		}(account)
	}
	COPYTRADE.mu.RUnlock()
}
