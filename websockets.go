package main

import (
	"context"
	"log"
	"sync"

	"github.com/labstack/echo/v4"
	"golang.org/x/net/websocket"
)

const WEBSOCKET_WINDOW_MAX int = 100

var WEBSOCKETMSG = make(chan []M)

func WebsocketBroker(ctx context.Context, wg *sync.WaitGroup) {
	stream := make([]M, 0)
	for {
		select {
		case msg := <-WEBSOCKETQ:
			if len(stream) > WEBSOCKET_WINDOW_MAX {
				stream = stream[1:]
			}
			stream = append(stream, msg)
		case <-ctx.Done():
			wg.Done()
			if TESTING {
				log.Println("no websocket broker shutting down")
			}
			return
		}
		select {
		case WEBSOCKETMSG <- stream:
		default:
			if TESTING {
				log.Println("no websocket receiver")
			}
		}
	}
}

// for monitoring the algorithm
func HandleWebsocketStream(c echo.Context) error {
	websocket.Handler(func(ws *websocket.Conn) {
		defer ws.Close()
		for {
			// Write
			msg := <-WEBSOCKETMSG
			err := websocket.JSON.Send(ws, msg)
			if err != nil {
				c.Logger().Error(err)
			}
		}
	}).ServeHTTP(c.Response(), c.Request())
	return nil
}
