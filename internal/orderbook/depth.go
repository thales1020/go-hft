package orderbook

import (
	"strconv"
)

// OrderBookUpdate đại diện cho một cập nhật order book từ Binance
type OrderBookUpdate struct {
	LastUpdateID int64      `json:"lastUpdateId"`
	Bids         [][]string `json:"bids"` // [price, quantity]
	Asks         [][]string `json:"asks"` // [price, quantity]
}

// BestBidAsk trích xuất giá bid và ask tốt nhất từ order book
func (o *OrderBookUpdate) BestBidAsk() (float64, float64) {
	if len(o.Bids) == 0 || len(o.Asks) == 0 {
		return 0, 0
	}

	bid := stringToFloat(o.Bids[0][0])
	ask := stringToFloat(o.Asks[0][0])
	return bid, ask
}

// stringToFloat chuyển đổi chuỗi về float64
func stringToFloat(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
