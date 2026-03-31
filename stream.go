package main

import "log"

func SendToStreamQ(msg M) {
	select {
	case STREAMQ <- msg:
	default:
		log.Println("couldnt send message to STREAMQ", msg)
	}
}
