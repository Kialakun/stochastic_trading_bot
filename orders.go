package main

import (
	"log"

	"github.com/Kialakun/gotradebot/ctrader"
)

// closes all pending orders
func CancelAllOrders() {
	mu.Lock()
	orderid := TRADESTATE.OrderID
	TRADESTATE.OrderID = 0
	go func(accountid, orderid int64) {
		err := CLIENT.SendMessage(ctrader.CancelOrderReq(accountid, orderid))
		if err != nil {
			log.Println("error ->", err.Error())
		}
	}(APP.TradeAccountID, orderid)
	mu.Unlock()
	COPYTRADE.mu.Lock()
	for _, account := range COPYTRADE.Accounts {
		go func(account Account) {
			err := CLIENT.SendMessage(ctrader.CancelOrderReq(account.AccountID, account.OrderID))
			if err != nil {
				panic(err)
			}
		}(account)
	}
	COPYTRADE.mu.Unlock()
}

// not implemented yet
func CheckOrders(tradeside string, price, orderPrice int64) bool {
	switch tradeside {
	case "SELL":
		if price > orderPrice {
			return true
		}
	case "BUY":
		if price < orderPrice {
			return true
		}
	}
	return false
}
