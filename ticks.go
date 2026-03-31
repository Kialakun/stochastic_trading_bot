package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/Kialakun/gotradebot/ctrader"
)

type TickData struct {
	Price     int64
	Timestamp int64
}

// Handle tick data from protobuf
func WatchTickDataChannelRoutine(ctx context.Context, wg *sync.WaitGroup) {
	en := false
	mu.RLock()
	piprange := PIPRANGE
	mu.RUnlock()
	rangebar := &ctrader.Rangebar{
		PipRange: piprange,
	}
	lastTick := TickData{
		Timestamp: time.Now().UnixMicro(),
	}
	for {
		select {
		case tick := <-TICKQ:
			if tick.Timestamp == 0 {
				tick.Timestamp = time.Now().UTC().UnixMilli()
			}
			if tick.Price == 0 {
				tick.Price = lastTick.Price
			}
			// check for close trade stop loss
			mu.Lock()
			if TRADESTATE.PositionOpened {
				if TRADESTATE.AllowCloseTrades {
					TestForCloseTrade(tick.Price)
				}
			}
			mu.Unlock()
			if TESTING {
				log.Println("tick received", tick.Price, tick.Timestamp)
			}
			if !en {
				rangebar.Open = tick.Price
				rangebar.Low = tick.Price
				rangebar.Close = tick.Price
				rangebar.High = tick.Price
				rangebar.UtcTimestampInMinutes = tick.Timestamp
				en = true
			}
			nextRangebar := SendTickDataToRangebar(rangebar, tick)
			if nextRangebar != nil {
				rangebar = nextRangebar
			}
			lastTick = tick
		case <-ctx.Done():
			wg.Done()
			return
		default:
			if TESTING {
				time.Sleep(1 * time.Second)
				log.Println("tick beat.")
			}
		}
	}
}

// Converts tick data to rangebars and sends it to the processing channel
func SendTickDataToRangebar(rangebar *ctrader.Rangebar, tick TickData) *ctrader.Rangebar {
	mu.RLock()
	piprange := PIPRANGE
	mu.RUnlock()
	return rangebar.UpdateBasedOnBidAskPrice(tick.Price, tick.Timestamp, piprange, RANGEBARQ)
}
