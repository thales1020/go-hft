package strategy

import "log"

type SpreadTrader struct {
	BuyThreshold  float64
	SellThreshold float64
	TradeSize     float64
	Position      string // "flat" or "long"
	LastBuyPrice  float64
	CumulativePnL float64
}

func NewSpreadTrader(buyThres, sellThres, size float64) *SpreadTrader {
	return &SpreadTrader{
		BuyThreshold:  buyThres,
		SellThreshold: sellThres,
		TradeSize:     size,
		Position:      "flat",
	}
}

func (s *SpreadTrader) OnTick(bid, ask float64) Signal {
	spread := ask - bid
	mid := (ask + bid) / 2
	log.Printf("📊 Spread: %.4f | Mid: %.2f | Pos: %s", spread, mid, s.Position)

	switch s.Position {
	case "flat":
		if spread < s.BuyThreshold {
			s.Position = "long"
			s.LastBuyPrice = bid
			log.Printf("🟢 MUA @ %.2f", bid)
			return Signal{
				Action: "buy",
				Price:  bid,
				Size:   s.TradeSize,
			}
		}

	case "long":
		if spread > s.SellThreshold {
			s.Position = "flat"
			sellPrice := ask
			pnl := (sellPrice - s.LastBuyPrice) * s.TradeSize
			s.CumulativePnL += pnl
			log.Printf("🔴 BÁN @ %.2f | Lãi: %.2f | PnL tổng: %.2f", sellPrice, pnl, s.CumulativePnL)

			return Signal{
				Action: "sell",
				Price:  ask,
				Size:   s.TradeSize,
			}
		}
	}

	return Signal{Action: "none"}
}
