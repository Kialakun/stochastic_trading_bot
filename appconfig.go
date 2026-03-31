package main

import (
	"encoding/json"
	"log"
	"os"
)

type AppConfig struct {
	TradeAccountID int64
	TradeSymbolID  int64
	TradeVolume    int64
	AccessToken    string
	ClientID       string
	ClientSecret   string
	CertFile       string
	KeyFile        string
	ProxyAddress   string
}

// Get application configuration setitings
func GetAppConfig() (c AppConfig) {
	content, err := os.ReadFile("config.json")
	if err != nil {
		log.Fatal("Error when opening file: ", err)
	}
	err = json.Unmarshal(content, &c)
	if err != nil {
		log.Fatal("Error while marshalling credentials JSON file:", err)
	}
	return c
}
