package collector

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"sync"

	"go-hft/internal/orderbook"

	"github.com/gorilla/websocket"
)

type Collector struct {
	Symbol string
	Conn   *websocket.Conn
	mu     sync.RWMutex
	ob     *orderbook.OrderBookUpdate
}

// NewCollector khởi tạo và kết nối tới WebSocket Binance
func NewCollector(symbol string) (*Collector, error) {
	u := url.URL{
		Scheme: "wss",
		Host:   "stream.binance.com:9443",
		Path:   fmt.Sprintf("/ws/%s@depth5@100ms", symbol),
	}

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return nil, err
	}

	c := &Collector{
		Symbol: symbol,
		Conn:   conn,
	}

	go c.listen()
	return c, nil
}

// listen chạy ngầm, cập nhật dữ liệu order book liên tục
func (c *Collector) listen() {
	defer c.Conn.Close()

	for {
		_, msg, err := c.Conn.ReadMessage()
		if err != nil {
			log.Println("read error:", err)
			return
		}

		var ob orderbook.OrderBookUpdate
		if err := json.Unmarshal(msg, &ob); err != nil {
			continue
		}

		c.mu.Lock()
		c.ob = &ob
		c.mu.Unlock()
	}
}

// GetBestPrice trả về bid/ask mới nhất
func (c *Collector) GetBestPrice() (float64, float64, error) {
    c.mu.RLock()
    defer c.mu.RUnlock()

    if c.ob == nil {
        return 0, 0, fmt.Errorf("chưa có dữ liệu")
    }

    bid, ask := c.ob.BestBidAsk()
    return bid, ask, nil
}
