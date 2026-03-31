package main

import (
	"github.com/Kialakun/gotradebot/algo"
	"github.com/Kialakun/gotradebot/stubs/openapi"
)

type window struct {
	price        []float64        // list of prices to be used with stochastics
	highzs       []algo.Z         // list of high prices to be used with fractals
	lowzs        []algo.Z         // list of low prices to be used with fractals
	stochastics  algo.Stochastics // stochastics history
	highFractals algo.Fractals    // high fractals history
	lowFractals  algo.Fractals    // low fractals history
}

// This function updates the window, then computes stochastics and appends it to the stochastics slice
// in window. This function should be run after the UKF kalamn filter update and the resulting estimate
// should be fed into as price.
func GetStochastics(price float64, timestamp int64, w window) (float64, []float64, algo.Stochastics) {
	mu.RLock()
	kwindow := STOCHASTIC_PRICE_WINDOW_MAX
	mu.RUnlock()
	w.price = algo.UpdateWindow(price, price, w.price, kwindow)
	k, r, h, l := algo.GetStochasticRange(price, w.price)
	w.stochastics = append(w.stochastics, algo.Stochastic{Timestamp: timestamp, K: k, Range: r, PriceHigh: h, PriceLow: l})
	return k, w.price, w.stochastics
}

// function that computes fractals. This function uses NOT CONVERTED values of price, int64 cast to float64, not converted to decimal price
func ComputeFractals(lowPrice, highPrice float64, timestamp int64, lowzs, highzs []algo.Z, lowFractals, highFractals algo.Fractals) ([]algo.Z, []algo.Z, algo.Fractals, algo.Fractals) {
	if len(lowzs) > FRACTAL_PRICE_WINDOW_MAX {
		lowzs = lowzs[1:]
	}
	if len(highzs) > FRACTAL_PRICE_WINDOW_MAX {
		highzs = highzs[1:]
	}
	highzs = append(highzs, algo.Z{Price: highPrice, Timestamp: timestamp})
	lowzs = append(lowzs, algo.Z{Price: lowPrice, Timestamp: timestamp})
	if len(highzs) >= FRACTAL_PRICE_WINDOW_MAX {
		if algo.IsFractal("high", FRACTAL_MID_POINT, highzs) {
			highFractals = append(
				highFractals,
				algo.Z{
					Price:     highzs[FRACTAL_MID_POINT].Price,
					Timestamp: highzs[FRACTAL_MID_POINT].Timestamp})
		}
	}
	if len(lowzs) >= FRACTAL_PRICE_WINDOW_MAX {
		if algo.IsFractal("low", FRACTAL_MID_POINT, lowzs) {
			lowFractals = append(
				lowFractals,
				algo.Z{
					Price:     lowzs[FRACTAL_MID_POINT].Price,
					Timestamp: lowzs[FRACTAL_MID_POINT].Timestamp})
		}
	}
	return lowzs, highzs, lowFractals, highFractals
}

func GetHighestZsPrice(zs []algo.Z) float64 {
	result := zs[0].Price
	for _, z := range zs {
		if z.Price > result {
			result = z.Price
		}
	}
	return result
}

func GetLowestZsPrice(zs []algo.Z) float64 {
	result := zs[0].Price
	for _, z := range zs {
		if z.Price < result {
			result = z.Price
		}
	}
	return result
}

// get tradside of fractals, this usually shows the trend or market structure
func CheckFractalTradeside(f algo.Fractals) *openapi.ProtoOATradeSide {
	if f.GetFractalDeltaPrice() > 0 {
		tradeside := openapi.ProtoOATradeSide_BUY
		return &tradeside
	}
	if f.GetFractalDeltaPrice() < 0 {
		tradeside := openapi.ProtoOATradeSide_SELL
		return &tradeside
	}
	return nil
}
