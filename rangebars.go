package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/Kialakun/gotradebot/algo"
)

// watch for new rangebars and compute stochastics and
// run Test for trade Open
func WatchRangebarsChannelRoutine(ctx context.Context, wg *sync.WaitGroup) {
	// initialize window
	k := 0.
	w := window{
		price:        make([]float64, 0),
		highzs:       make([]algo.Z, 0),
		lowzs:        make([]algo.Z, 0),
		stochastics:  algo.Stochastics{},
		highFractals: algo.Fractals{algo.Z{Price: 0, Timestamp: time.Now().UnixMicro()}},
		lowFractals:  algo.Fractals{algo.Z{Price: 0, Timestamp: time.Now().UnixMicro()}},
	}
	for {
		select {
		case rangebar := <-INIT_RANGEBARS:
			// initialize rangebars and pre train UKF algorithm
			timestamp := rangebar.UtcTimestampInMinutes * 60 * 1000
			// run filter
			mu.Lock()
			HISTORY.UKF1 = HISTORY.UKF1.Update(
				NextUKF(HISTORY.UKF1.GetLatest(),
					float64(rangebar.Close), rangebar.UtcTimestampInMinutes, 0.1, 10))
			HISTORY.UKF2 = HISTORY.UKF2.Update(
				NextUKF(HISTORY.UKF2.GetLatest(),
					float64(rangebar.Close), rangebar.UtcTimestampInMinutes, 0.1, 100))
			HISTORY.UKF3 = HISTORY.UKF3.Update(
				NextUKF(HISTORY.UKF3.GetLatest(),
					float64(rangebar.Close), rangebar.UtcTimestampInMinutes, 0.1, 10000))
			mu.Unlock()
			// compute stochastics
			_, w.price, w.stochastics = GetStochastics(float64(int64(UKF.X[0][0])), timestamp, w)
			// compute fractals
			w.lowzs, w.highzs, w.lowFractals, w.highFractals = ComputeFractals(float64(rangebar.Low), float64(rangebar.High), timestamp, w.lowzs, w.highzs, w.lowFractals, w.highFractals)
		case rangebar := <-RANGEBARQ:
			// rangebar received
			log.Println("H:", rangebar.High, "L:", rangebar.Low, "O:", rangebar.Open, "C:", rangebar.Close, "Timestammp:", rangebar.UtcTimestampInMinutes)
<<<<<<< HEAD
			// update history
			history["rangebar"] = AddItem[ctrader.Rangebar](history["rangebar"], rangebar)
			history["ukf1"] = AddItem[algo.UKF](history["ukf1"], NextUKF(float64(rangebar.Close), rangebar.UtcTimestampInMinutes, 0.1, 10))
			history["ukf2"] = AddItem[algo.UKF](history["ukf2"], NextUKF(float64(rangebar.Close), rangebar.UtcTimestampInMinutes, 0.1, 10))
			history["ukf3"] = AddItem[algo.UKF](history["ukf3"], NextUKF(float64(rangebar.Close), rangebar.UtcTimestampInMinutes, 0.1, 10))
=======
			// run Unscented Kalman Filter algorithm to compute next UKF
			mu.Lock()
			HISTORY.UKF1 = HISTORY.UKF1.Update(
				NextUKF(HISTORY.UKF1.GetLatest(),
					float64(rangebar.Close), rangebar.UtcTimestampInMinutes, 0.1, 10))
			HISTORY.UKF2 = HISTORY.UKF2.Update(
				NextUKF(HISTORY.UKF2.GetLatest(),
					float64(rangebar.Close), rangebar.UtcTimestampInMinutes, 0.1, 100))
			HISTORY.UKF3 = HISTORY.UKF3.Update(
				NextUKF(HISTORY.UKF3.GetLatest(),
					float64(rangebar.Close), rangebar.UtcTimestampInMinutes, 0.1, 10000))
			// send history to frontend stream
			HISTORYQ <- map[string]algo.UKF{
				"UKF1": HISTORY.UKF1.GetLatest(),
				"UKF2": HISTORY.UKF2.GetLatest(),
				"UKF3": HISTORY.UKF3.GetLatest(),
			}
			mu.Unlock()
>>>>>>> 6ec500845c501c64ddbeb62be9f7cbc172ff5a85
			// compute stochastics and store them
			k, w.price, w.stochastics = GetStochastics(float64(int64(UKF.X[0][0])), rangebar.UtcTimestampInMinutes, w)
			// compute fractals and store them
			w.lowzs, w.highzs, w.lowFractals, w.highFractals = ComputeFractals(float64(rangebar.Low), float64(rangebar.High), rangebar.UtcTimestampInMinutes, w.lowzs, w.highzs, w.lowFractals, w.highFractals)
			// send to the websocket stream
			WEBSOCKETQ <- M{"rangebar": rangebar, "k": k}
			// TRADE
			mu.Lock()
			if !TRADESTATE.PositionOpened {
				TestForOpenTrade(rangebar, k, w)
			}
			mu.Unlock()
		case <-ctx.Done():
			// shutdown goroutine signal received
			wg.Done()
			return
		default:
			// default response
			if TESTING {
				time.Sleep(1 * time.Second)
				log.Println("rangebar beat.")
			}
		}
	}
}
