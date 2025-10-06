package strategy

import (
	"fmt"
)

func NewStrategy(name string, buyThreshold, sellThreshold, tradeSize float64) (Strategy, error) {
	switch name {
	case "spreadtrader":
		return NewSpreadTrader(buyThreshold, sellThreshold, tradeSize), nil
	default:
		return nil, fmt.Errorf("unknown strategy: %s", name)
	}
}
