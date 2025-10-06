package engine

import (
	"encoding/csv"
	"fmt"
	"os"
	"time"

	"go-hft/internal/execution"
	"go-hft/internal/strategy"
)


type Runner struct {
	Strategy strategy.Strategy   
	Executor *execution.Executor // Bộ gửi lệnh
	Interval time.Duration
}


func (r *Runner) Start(getPrice func() (float64, float64, error)) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	// Tạo file CSV log
	logFile, err := os.Create(fmt.Sprintf("logs/tick-%d.csv", time.Now().Unix()))
	if err != nil {
		panic("không thể tạo file log")
	}
	defer logFile.Close()

	writer := csv.NewWriter(logFile)
	defer writer.Flush()

	// Ghi header
	writer.Write([]string{"timestamp", "bid", "ask", "spread", "action", "price", "size"})

	for range ticker.C {
		bid, ask, err := getPrice()
		if err != nil {
			fmt.Println("❌ Không lấy được giá:", err)
			continue
		}

		spread := ask - bid
		signal := r.Strategy.OnTick(bid, ask)

		fmt.Printf("🧠 Strategy: %s @ %.2f (%.4f)\n",
			signal.Action, signal.Price, signal.Size)

		// Ghi dòng log vào CSV
		writer.Write([]string{
			time.Now().Format(time.RFC3339Nano),
			fmt.Sprintf("%.2f", bid),
			fmt.Sprintf("%.2f", ask),
			fmt.Sprintf("%.2f", spread),
			signal.Action,
			fmt.Sprintf("%.2f", signal.Price),
			fmt.Sprintf("%.4f", signal.Size),
		})

		if signal.Action == "buy" || signal.Action == "sell" {
			r.Executor.SendOrder(signal)
		}
	}
}
