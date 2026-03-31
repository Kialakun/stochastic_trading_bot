package main

import (
	"github.com/Kialakun/gotradebot/algo"
)

const HISTORY_MAX = 50

type ukfhistory []algo.UKF
type history struct {
	UKF1 ukfhistory
	UKF2 ukfhistory
	UKF3 ukfhistory
}

func (h ukfhistory) GetLatest() algo.UKF {
	return h[len(h)-1]
}

var HISTORY = history{}
var HISTORYQ = make(chan map[string]algo.UKF)

func (w ukfhistory) Update(v algo.UKF) []algo.UKF {
	if len(w) > HISTORY_MAX {
		w = w[1:]
	}
	w = append(w, v)
	return w
}

func (history ukfhistory) ComputeStochastics(index int) []algo.UKF {
	h := history[0]
	l := history[0]
	for _, u := range history {

	}
}
