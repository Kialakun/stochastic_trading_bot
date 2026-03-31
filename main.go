package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

var PORT = os.Getenv("PORT")

func main() {

	// Boot up system
	go Boot()

	// ECHO Server
	if PORT == "" {
		PORT = "8081"
	}
	log.Println("starting server on port", PORT)
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
	}))
	e.GET("/ws", HandleWebsocketStream)
	e.GET("/history", HandleHistoryRequest)
	e.GET("/stream", HandleStream)
	e.GET("/stream/history", HandleStreamHistory)
	e.GET("/tradestate", HandleGetTradestate)
	e.POST("/targets/:tradeside/reset", HandleTargetsReset)
	e.POST("/tradestate/reset", HandleTradestateReset)
	e.POST("/tradestate/cancelallorders", HandleCancelAllOrders)
	e.POST("/tradestate/closeallpositions", HandleCloseAllPositions)
	e.POST("/update/trade/volume", HandleUpdateTradeVolume)
	e.POST("/update/copy/trade/volume", HandleUpdateCopyTradeVolume)
	e.POST("/update/trade/sltp/:op", HandleUpdateTradeStopLossTakeProfit)
	e.POST("/update/trade/operation/:op", HandleUpdateTradeOpenCloseTradesideEnableDisable)
	e.POST("/update/stochastic/windowmax", HandleUpdateStochasticWindowMax)
	e.POST("/update/trade/sweeppips", HandleUpdateSweepPips)
	e.POST("/update/piprange", HandleUpdatePiprange)
	e.Static("/", "./frontend/public")
	e.Logger.Fatal(e.Start(":" + PORT))
}

func HandleUpdateSweepPips(c echo.Context) error {
	pips, err := strconv.ParseFloat(c.QueryParam("v"), 64)
	if err != nil {
		return err
	}
	mu.Lock()
	TARGET_PRICE_SWEEP_PIPS = pips
	mu.Unlock()
	return c.JSON(200, M{"type": "update_piprange", "msg": "update sucessfully"})
}

func HandleUpdatePiprange(c echo.Context) error {
	piprange, err := strconv.Atoi(c.QueryParam("v"))
	if err != nil {
		return err
	}
	mu.Lock()
	PIPRANGE = int64(piprange)
	mu.Unlock()
	return c.JSON(200, M{"type": "update_piprange", "msg": "update sucessfully"})
}

func HandleUpdateStochasticWindowMax(c echo.Context) error {
	max, err := strconv.Atoi(c.QueryParam("v"))
	if err != nil {
		return err
	}
	mu.Lock()
	STOCHASTIC_PRICE_WINDOW_MAX = max
	mu.Unlock()
	return c.JSON(200, M{"type": "update_stochastic_price_window_max", "msg": "update sucessfully"})
}

func HandleCloseAllPositions(c echo.Context) error {
	mu.Lock()
	CLOSETRADEQ <- TRADESTATE
	mu.Unlock()
	return c.JSON(200, M{"type": "close_all_positions", "msg": "closed all positions sucessfully"})
}

func HandleTargetsReset(c echo.Context) error {
	tradeside := c.Param("tradeside")
	switch tradeside {
	case "buy":
		mu.Lock()
		ClearSupport()
		mu.Unlock()
	case "sell":
		mu.Lock()
		ClearResistance()
		mu.Unlock()
	}
	return c.JSON(200, M{"type": "targets_reset", "msg": "reset " + tradeside + " sucessfully"})
}

func HandleTradestateReset(c echo.Context) error {
	mu.Lock()
	TRADESTATE = DEFAULT_TRADESTATE
	mu.Unlock()
	return c.JSON(200, M{"type": "tradestate_reset", "msg": "reset sucessfully"})
}

func HandleCancelAllOrders(c echo.Context) error {
	CancelAllOrders()
	return c.JSON(200, M{"type": "cancel_all_orders", "msg": "orders cancelled"})
}

func HandleGetTradestate(c echo.Context) error {
	mu.RLock()
	resp := M{
		"tradestate":                  TRADESTATE,
		"buy_target_price":            BUY_TARGET_PRICE,
		"sell_target_price":           SELL_TARGET_PRICE,
		"stochastic_price_window_max": STOCHASTIC_PRICE_WINDOW_MAX,
		"piprange":                    PIPRANGE,
		"sweep_pips":                  TARGET_PRICE_SWEEP_PIPS,
		"support_stop_price":          SUPPORT_STOP_PRICE,
		"resistance_stop_price":       RESISTANCE_STOP_PRICE,
	}
	mu.RUnlock()
	return c.JSON(200, resp)
}

func HandleUpdateTradeOpenCloseTradesideEnableDisable(c echo.Context) error {
	op := c.Param("op")
	allowed, err := strconv.ParseBool(c.QueryParam("v"))
	if err != nil {
		return err
	}
	mu.Lock()
	switch op {
	case "checksweep":
		TRADESTATE.CheckSweep = allowed
		DEFAULT_TRADESTATE.CheckSweep = allowed
	case "checkfractals":
		TRADESTATE.CheckFractals = allowed
		DEFAULT_TRADESTATE.CheckFractals = allowed
	case "open":
		TRADESTATE.AllowOpenTrades = allowed
		DEFAULT_TRADESTATE.AllowOpenTrades = allowed
	case "close":
		TRADESTATE.AllowCloseTrades = allowed
		DEFAULT_TRADESTATE.AllowCloseTrades = allowed
	case "sell":
		TRADESTATE.AllowSELL = allowed
		DEFAULT_TRADESTATE.AllowSELL = allowed
	case "buy":
		TRADESTATE.AllowBUY = allowed
		DEFAULT_TRADESTATE.AllowBUY = allowed
	}
	resp := M{"type": "tradestate", "tradestate": TRADESTATE}
	mu.Unlock()
	return c.JSON(200, resp)
}

func HandleUpdateTradeStopLossTakeProfit(c echo.Context) error {
	op := c.Param("op")
	value, err := strconv.Atoi(c.QueryParam("v"))
	if err != nil {
		return err
	}
	mu.Lock()
	switch op {
	case "stoploss":
		TRADESTATE.TradeRelativeStopLoss = int64(value)
		DEFAULT_TRADESTATE.TradeRelativeStopLoss = int64(value)
	case "takeprofit":
		TRADESTATE.TradeRelativeTakeProfit = int64(value)
		DEFAULT_TRADESTATE.TradeRelativeTakeProfit = int64(value)
	}
	resp := M{"type": "tradestate", "tradestate": TRADESTATE}
	mu.Unlock()
	return c.JSON(200, resp)
}

func HandleHistoryRequest(c echo.Context) error {
	mu.Lock()
	resp := HISTORY
	mu.Unlock()
	return c.JSON(200, resp)
}

// Endpoint to handle streaming of history data
func HandleStreamHistory(c echo.Context) error {
	c.Response().Header().Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	c.Response().WriteHeader(http.StatusOK)
	enc := json.NewEncoder(c.Response())
	for {
		msg := <-HISTORYQ
		if err := enc.Encode(msg); err != nil {
			return err
		}
		c.Response().Flush()
	}
}

func HandleStream(c echo.Context) error {
	c.Response().Header().Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	c.Response().WriteHeader(http.StatusOK)
	enc := json.NewEncoder(c.Response())
	for {
		msg := <-STREAMQ
		if err := enc.Encode(msg); err != nil {
			return err
		}
		c.Response().Flush()
	}
}

func HandleUpdateTradeVolume(c echo.Context) error {
	tradeVolume, err := strconv.Atoi(c.QueryParam("v"))
	if err != nil {
		return err
	}
	mu.Lock()
	TRADESTATE.TradeVolume = int64(tradeVolume)
	DEFAULT_TRADESTATE.TradeVolume = int64(tradeVolume)
	resp := M{"type": "tradestate", "tradestate": TRADESTATE}
	mu.Unlock()
	return c.JSON(200, resp)
}

func HandleUpdateCopyTradeVolume(c echo.Context) error {
	tradeVolume, err := strconv.Atoi(c.QueryParam("v"))
	if err != nil {
		return err
	}
	COPYTRADE.mu.Lock()
	for i, account := range COPYTRADE.Accounts {
		account.TradeVolume = int64(tradeVolume)
		COPYTRADE.Accounts[i] = account
	}
	COPYTRADE.mu.Unlock()
	return c.JSON(200, map[string]string{"msg": "completed succesfully", "type": "copy_trade"})
}
