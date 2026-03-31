package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/Kialakun/gotradebot/ctrader"
	"github.com/Kialakun/gotradebot/stubs/openapi"
	"google.golang.org/protobuf/proto"
)

// reboots system
func Reboot() {
	KILL <- struct{}{}
	<-KILLED
	go Boot()
}

// boot should only be run in a single go routine at a time
func Boot() {
	// create a new client
	CLIENT = ctrader.NewClient(ctrader.ClientConfig{
		Address:      APP.ProxyAddress,
		ClientID:     APP.ClientID,
		ClientSecret: APP.ClientSecret,
		CertFile:     APP.CertFile,
		KeyFile:      APP.KeyFile,
		Token:        APP.AccessToken,
		AccountID:    APP.TradeAccountID,
		SymbolID:     APP.TradeAccountID,
		Volume:       APP.TradeVolume,
	})

	// connect to ctrader server
	log.Println("connecting client to ctrader server ...")
	err := CLIENT.Connect()
	if err != nil {
		panic(err)
	}
	log.Println("connected.")

	// setup Event bus handlers
	log.Println("Setting up Event Bus Handlers...")
	CLIENT.On("error", OnError)
	CLIENT.On("end", OnEnd)
	CLIENT.On("message", CLIENT.OnMessageHandler)
	CLIENT.On(openapi.ProtoOAPayloadType_PROTO_OA_APPLICATION_AUTH_RES.String(), OnApplicationAtuhRes)
	CLIENT.On(openapi.ProtoOAPayloadType_PROTO_OA_ACCOUNT_AUTH_RES.String(), OnAccountAuthRes)
	CLIENT.On(openapi.ProtoOAPayloadType_PROTO_OA_GET_ACCOUNTS_BY_ACCESS_TOKEN_RES.String(), OnGetAccountsByAccessToken)
	CLIENT.On(openapi.ProtoOAPayloadType_PROTO_OA_GET_TRENDBARS_RES.String(), CompleteInitialization)
	CLIENT.On(openapi.ProtoOAPayloadType_PROTO_OA_SPOT_EVENT.String(), OnSpotEvent)
	CLIENT.On(openapi.ProtoOAPayloadType_PROTO_OA_EXECUTION_EVENT.String(), OnExecutionEvent)
	CLIENT.On(openapi.ProtoOAPayloadType_PROTO_OA_ERROR_RES.String(), OnProtoOAError)
	CLIENT.On(openapi.ProtoOAPayloadType_PROTO_OA_ORDER_ERROR_EVENT.String(), OnOrderErrorEvent)
	log.Println("done.")

	// authenticate apllicationa and account
	log.Println("Authenticating application...")
	AuthenticateApllication()

	// Start Goroutines
	log.Println("starting goroutines...")
	wg := &sync.WaitGroup{}
	ctx, cancel := context.WithCancel(context.Background())
	wg.Add(4)
	go WebsocketBroker(ctx, wg)
	go WatchTickDataChannelRoutine(ctx, wg)
	go WatchRangebarsChannelRoutine(ctx, wg)
	go WatchTradeChannelsRoutine(ctx, wg)
	for {
		select {
		case <-KILL:
			cancel()
			wg.Wait()
			CLIENT.Disconnect()
			log.Println("all processes closed and client disconnected.")
			KILLED <- struct{}{}
			return
		default:
			if TESTING {
				time.Sleep(3 * time.Second)
				log.Println("beat.")
			}
		}
	}
}

// initialize system by retreiving trendbars
func InitializeSystem() {
	to := time.Now().UnixMilli() // now
	from := to - 4*60*60*1000    // 4 hours ago
	err := CLIENT.SendMessage(ctrader.GetTrendbarsReq(APP.TradeSymbolID, APP.TradeAccountID, from, to, openapi.ProtoOATrendbarPeriod_M1))
	if err != nil {
		panic(err)
	}
}

// complete initialization when trendbar data received
func CompleteInitialization(data []byte) {
	m := &openapi.ProtoOAGetTrendbarsRes{}
	proto.Unmarshal(data, m)
	log.Println("initializing rangebars...")
	mu.RLock()
	piprange := PIPRANGE
	mu.RUnlock()
	rangebar := ctrader.NewRangebar(m.GetTrendbar()[0], piprange)
	for i, trendbar := range m.GetTrendbar() {
		nextRangebar := rangebar.UpdateBasedOnTrendbar(trendbar, piprange, INIT_RANGEBARS)
		if nextRangebar != nil {
			rangebar = nextRangebar
			dis := ""
			for k := 0; k < i; k++ {
				dis = dis + "."
			}
			log.Println(dis)
		}
	}
	err := CLIENT.SendMessage(ctrader.SubscribeSpotEventReq(APP.TradeAccountID, []int64{APP.TradeSymbolID}))
	if err != nil {
		panic(err)
	}
	log.Println("subscribed to spot events.")
}
