package engine

import (
	"fmt"
	"time"

	"go-hft/internal/execution"
	"go-hft/internal/strategy"
)

// Runner chạy vòng lặp chính
type Runner struct {
	Strategy strategy.Strategy
	Executor *execution.Executor
	Interval time.Duration
}

// Start gọi strategy mỗi tick, xử lý lệnh trả về
func (r *Runner) Start(getPrice func() (float64, float64, error)) {
	ticker := time.NewTicker(r.Interval)
	defer ticker.Stop()

	for range ticker.C {
		bid, ask, err := getPrice()
		if err != nil {
			fmt.Println("❌ Không lấy được giá:", err)
			continue
		}

		signal := r.Strategy.OnTick(bid, ask)

		fmt.Printf("🧠 Strategy: %s @ %.2f (%.4f)\n", signal.Action, signal.Price, signal.Size)

		if signal.Action == "buy" || signal.Action == "sell" {
			r.Executor.SendOrder(signal)
		}
	}
}
