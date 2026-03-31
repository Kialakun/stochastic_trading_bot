package main

import "github.com/Kialakun/gotradebot/ctrader"

// For trading support and resistance

var RESISTANCE_STOP_PRICE *int64 = nil
var SUPPORT_STOP_PRICE *int64 = nil

// This function sets the support and resistance and stop price. Support will be the low of the rangebar
// and resistance will be the high of the rangebar that triggered a BUY or SELL. The stop price will be
// low or high of the rangebar whether it is a BUY or SELL respectively.
func SetSupportResistanceAndStopPrice(tradeside string, rangebar ctrader.Rangebar) {
	switch tradeside {
	case "BUY":
		buyTarget := float64(rangebar.High) / 100000
		BUY_TARGET_PRICE = &buyTarget
		buyStopPrice := rangebar.Low
		SUPPORT_STOP_PRICE = &buyStopPrice
	case "SELL":
		sellTarget := float64(rangebar.Low) / 100000
		SELL_TARGET_PRICE = &sellTarget
		sellStopPrice := rangebar.High
		RESISTANCE_STOP_PRICE = &sellStopPrice
	}
}

func CheckValidateSupportResistance(tradeside string, rangebar ctrader.Rangebar) bool {
	switch tradeside {
	case "BUY":
		if float64(rangebar.Low)/100000 > *BUY_TARGET_PRICE+TARGET_PRICE_SWEEP_PIPS {
			return true
		}
	case "SELL":
		if float64(rangebar.High)/100000 < *SELL_TARGET_PRICE+TARGET_PRICE_SWEEP_PIPS {
			return true
		}
	}
	return false
}

func CheckInvalidateSupportResistance(tradeside string, price int64) bool {
	switch tradeside {
	case "BUY":
		buyStopPrice := *SUPPORT_STOP_PRICE
		if price < buyStopPrice {
			return true
		}
	case "SELL":
		sellStopPrice := *RESISTANCE_STOP_PRICE
		if price > sellStopPrice {
			return true
		}
	}
	return false
}

func TestForOpenSupportResistance(lastRangebar, currentRangebar ctrader.Rangebar) {
	//
}

func ClearResistance() {
	SELL_TARGET_PRICE = nil
	RESISTANCE_STOP_PRICE = nil
}

func ClearSupport() {
	BUY_TARGET_PRICE = nil
	SUPPORT_STOP_PRICE = nil
}
