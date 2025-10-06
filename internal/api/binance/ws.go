package binance

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"sync"

	"go-hft/internal/orderbook"

	"github.com/gorilla/websocket"
)

var (
	mu     sync.RWMutex
	lastOB *orderbook.OrderBookUpdate
)

// ConnectWS mở WebSocket đến Binance để nhận dữ liệu order book
func ConnectWS(symbol string) {
	u := url.URL{
		Scheme: "wss",
		Host:   "stream.binance.com:9443",
		Path:   fmt.Sprintf("/ws/%s@depth5@100ms", symbol),
	}

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal("WebSocket error:", err)
	}
	log.Println("✅ WebSocket connected:", u.String())

	go func() {
		defer conn.Close()
		for {
			_, message, err := conn.ReadMessage()
			if err != nil {
				log.Println("read error:", err)
				return
			}

			var ob orderbook.OrderBookUpdate
			if err := json.Unmarshal(message, &ob); err != nil {
				log.Println("unmarshal error:", err)
				continue
			}

			mu.Lock()
			lastOB = &ob
			mu.Unlock()
		}
	}()
}

func GetBestPrice() (float64, float64, error) {
	mu.RLock()
	defer mu.RUnlock()

	if lastOB == nil {
		return 0, 0, fmt.Errorf("chưa có dữ liệu")
	}

	bid, ask := lastOB.BestBidAsk()
	return bid, ask, nil // ✅ thêm nil error vào
}
