package main

import (
	"log"

	"github.com/Kialakun/gotradebot/ctrader"
	"github.com/Kialakun/gotradebot/stubs/openapi"
	"google.golang.org/protobuf/proto"
)

func AuthenticateApllication() {
	err := CLIENT.SendMessage(ctrader.ApplicationAuthReq(APP.ClientID, APP.ClientSecret))
	if err != nil {
		panic(err)
	}
}

func OnOrderErrorEvent(data []byte) {
	m := &openapi.ProtoOAOrderErrorEvent{}
	err := proto.Unmarshal(data, m)
	if err != nil {
		panic(err)
	}
	log.Println("OnOrderErrorEvent:", m.GetErrorCode(), m.GetDescription())
	SendToStreamQ(M{"error": true, "code": m.GetErrorCode(), "description": m.GetDescription(), "pid": m.GetPositionId()})
}

func OnGetAccountsByAccessToken(data []byte) {
	m := &openapi.ProtoOAGetAccountListByAccessTokenRes{}
	err := proto.Unmarshal(data, m)
	if err != nil {
		panic(err)
	}
	log.Println("ProtoOA -> Accounts List:", m.GetCtidTraderAccount())
}

func OnError(data []byte) {
	log.Println("OnError ->", string(data))
}

func OnEnd(data []byte) {
	log.Println("OnEnd ->", string(data))
	go Reboot()
}

func OnProtoOAError(data []byte) {
	m := &openapi.ProtoOAErrorRes{}
	err := proto.Unmarshal(data, m)
	if err != nil {
		panic(err)
	}
	log.Println("ProtoOA ERROR", m.GetErrorCode(), "->", m.GetDescription())
}

// Callback when application auth response
func OnApplicationAtuhRes(data []byte) {
	// application authenticated
	log.Println("ProtoOA -> Application Authenticated.")
	// authorize account
	log.Println("ProtoOA -> Authorizing Account...")
	err := CLIENT.SendMessage(ctrader.AccountAuthReq(APP.AccessToken, APP.TradeAccountID))
	if err != nil {
		panic(err)
	}
	// authenticate copy trade accounts
	log.Println("Authenticating copy trade accounts...")
	AuthenticateCopyTradeAccounts()
}

func OnAccountAuthRes(data []byte) {
	log.Println("ProtoOA -> Account Authenticated.")
	m := &openapi.ProtoOAAccountAuthRes{}
	err := proto.Unmarshal(data, m)
	if err != nil {
		panic(err)
	}
	accountid := m.GetCtidTraderAccountId()
	if accountid != APP.TradeAccountID {
		log.Println("copy trade account authenticated", accountid)
		return
	}
	log.Println("trade account authenticated", accountid)
	// log.Println("retreiving accounst...")
	// err = CLIENT.SendMessage(ctrader.AccountsListReq(APP.AccessToken))
	// if err != nil {
	// 	panic(err)
	// }
	InitializeSystem()
}

func OnSpotEvent(data []byte) {
	m := &openapi.ProtoOASpotEvent{}
	err := proto.Unmarshal(data, m)
	if err != nil {
		panic(err)
	}
	// get parameters
	tick := TickData{
		Price:     int64(m.GetBid()),
		Timestamp: m.GetTimestamp(),
	}
	if TESTING {
		log.Println("ProtoOA -> Spot Event received:")
		log.Println("TICK", m.GetTimestamp(), m)
	}
	TICKQ <- tick
}

func OnExecutionEvent(data []byte) {
	m := &openapi.ProtoOAExecutionEvent{}
	err := proto.Unmarshal(data, m)
	if err != nil {
		panic(err)
	}
	position := m.GetPosition()
	orderid := m.GetOrder().GetOrderId()
	positionid := position.GetPositionId()
	positionstatus := m.GetPosition().GetPositionStatus()
	executionType := m.GetExecutionType()
	accountid := m.GetCtidTraderAccountId()
	log.Println("ProtoOA -> Execution Type:", executionType, "account:", accountid, "position:", positionid, "status:", positionstatus)
	switch executionType {
	case openapi.ProtoOAExecutionType_ORDER_ACCEPTED:
		log.Println("order accepted.")
		if orderid == 0 {
			return
		}
		if accountid == APP.TradeAccountID {
			mu.Lock()
			TRADESTATE.OrderID = orderid
			mu.Unlock()
		} else {
			COPYTRADE.mu.Lock()
			if account, found := COPYTRADE.Accounts[accountid]; found {
				account.OrderID = orderid
				COPYTRADE.Accounts[accountid] = account
			}
			COPYTRADE.mu.Unlock()
		}
	case openapi.ProtoOAExecutionType_ORDER_FILLED:
		// order succesfully filled
		// retreive account id and position id
		switch positionstatus {
		case openapi.ProtoOAPositionStatus_POSITION_STATUS_CLOSED:
			// this works for the closing trades that are done by the algoritm
			mu.RLock()
			activeTradePositionID := TRADESTATE.PositionID
			mu.RUnlock()
			if accountid == APP.TradeAccountID && activeTradePositionID == positionid {
				log.Println("trade state closed", accountid, positionid, positionstatus)
				log.Println("copying trade...")
				mu.Lock()
				TRADESTATE = DEFAULT_TRADESTATE
				mu.Unlock()
				CopyCloseTrade()
				SendToStreamQ(M{"Account ID": accountid, "Status": positionstatus.String(), "Position ID": positionid, "Execution Type": executionType.String()})
			} else {
				COPYTRADE.mu.Lock()
				if account, ok := COPYTRADE.Accounts[accountid]; ok {
					account.hasActiveTrade = false
					account.PositionID = 0
					COPYTRADE.Accounts[accountid] = account
				}
				COPYTRADE.mu.Unlock()
				log.Println("copy trade account closed", accountid, positionid, positionstatus)
				SendToStreamQ(M{"Copy Trade Account ID": accountid, "Status": positionstatus.String(), "Position ID": positionid, "Execution Type": executionType.String()})
			}
		case openapi.ProtoOAPositionStatus_POSITION_STATUS_OPEN:
			if APP.TradeAccountID == accountid {
				mu.Lock()
				log.Println("updated trade state account", accountid, " position ID", positionid, m.GetPosition().GetPositionStatus(), "tradeside:", m.GetPosition().GetTradeData().GetTradeSide().String())
				if !TRADESTATE.PositionOpened {
					// not coming from algorithm (this server)
					TRADESTATE.PositionPrice = int64(position.GetPrice() * 100000)
					TRADESTATE.PositionOpened = true
					TRADESTATE.OrderSent = false
					TRADESTATE.PositionTimestamp = position.GetUtcLastUpdateTimestamp()
					positiontradeside := m.GetPosition().GetTradeData().GetTradeSide()
					TRADESTATE.PositionTradeside = &positiontradeside
					TRADESTATE.PositionID = positionid
					// CopyMarketOrder(TRADESTATE)
				}
				mu.Unlock()
				SendToStreamQ(M{"Trade Account ID": accountid, "Status": positionstatus.String(), "Position ID": positionid, "Execution Type": executionType.String()})
			} else {
				COPYTRADE.mu.Lock()
				if account, found := COPYTRADE.Accounts[accountid]; found {
					log.Println("updated copy trade account", account.AccountID, "position ID", positionid, m.GetPosition().GetPositionStatus())
					account.PositionID = positionid
					account.hasActiveTrade = true
					COPYTRADE.Accounts[accountid] = account
				}
				COPYTRADE.mu.Unlock()
				SendToStreamQ(M{"Copy Trade Account ID": accountid, "Status": positionstatus.String(), "Position ID": positionid, "Execution Type": executionType.String()})
			}
		}
	case openapi.ProtoOAExecutionType_ORDER_REPLACED:
		sl := position.GetStopLoss()
		tp := position.GetTakeProfit()
		trailing := position.GetTrailingStopLoss()
		if accountid == APP.TradeAccountID {
			log.Println("trade state order replaced", accountid, positionid, positionstatus)
			log.Println("copying trade...")
			CopyAmmendTradeStopLossTakeProfit(sl, tp, trailing)
			SendToStreamQ(M{"Trade Account ID": accountid, "Status": positionstatus.String(), "Position ID": positionid, "Execution Type": executionType.String()})
		} else {
			log.Println("copy trade order replaced", accountid, positionid, positionstatus)
			SendToStreamQ(M{"Copy Trade Account ID": accountid, "Status": positionstatus.String(), "Position ID": positionid, "Execution Type": executionType.String()})
		}
	case openapi.ProtoOAExecutionType_ORDER_REJECTED:
		if accountid == APP.TradeAccountID {
			log.Println("trade state account order rejected", accountid)
			SendToStreamQ(M{"Trade Account ID": accountid, "Status": positionstatus.String(), "Position ID": positionid, "Execution Type": executionType.String()})
		} else {
			log.Println("copy trade state account order rejected", accountid)
			SendToStreamQ(M{"Copy Trade Account ID": accountid, "Status": positionstatus.String(), "Position ID": positionid, "Execution Type": executionType.String()})
		}
	case openapi.ProtoOAExecutionType_ORDER_CANCELLED:
		// this works for trading on web platform
		mu.RLock()
		activeTradePositionID := TRADESTATE.PositionID
		mu.RUnlock()
		if accountid == APP.TradeAccountID && activeTradePositionID == positionid {
			if positionstatus == openapi.ProtoOAPositionStatus_POSITION_STATUS_CLOSED {
				log.Println("trade state closed", accountid, positionid, positionstatus)
				log.Println("copying trade...")
				mu.Lock()
				TRADESTATE = DEFAULT_TRADESTATE
				mu.Unlock()
				CopyCloseTrade()
			}
			SendToStreamQ(M{"Trade Account ID": accountid, "Status": positionstatus.String(), "Position ID": positionid, "Execution Type": executionType.String()})
		} else {
			log.Println("copy trade account closed", accountid, positionid, positionstatus)
			SendToStreamQ(M{"Copy Trade Account ID": accountid, "Status": positionstatus.String(), "Position ID": positionid, "Execution Type": executionType.String()})
		}
	}
}
