package main

import (
	"fmt"
	"go-hft/internal/api/binance"
	"time"
)

func main() {
	binance.ConnectWS("btcusdt")

	for {
		bid, ask, err := binance.GetBestPrice()
		if err != nil {
			fmt.Println("🕐 Chờ dữ liệu...")
		} else {
			fmt.Printf("🟩 Bid: %.2f | 🟥 Ask: %.2f | Spread: %.2f\n", bid, ask, ask-bid)
		}
		time.Sleep(1 * time.Second)
	}
}
