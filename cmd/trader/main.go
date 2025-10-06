package main

import (
	"go-hft/internal/collector"
	"go-hft/internal/config"
	"go-hft/internal/engine"
	"go-hft/internal/execution"
	"go-hft/internal/strategy"
	"go-hft/internal/logger"
	"log"
	"time"
)

func main() {
	cfg := config.LoadConfig("configs/trader.yaml")

	collector, err := collector.NewCollector(cfg.Symbol)
	if err != nil {
		log.Fatal("Collector lỗi:", err)
	}

	time.Sleep(1 * time.Second)

	strat, err := strategy.NewStrategy(
    cfg.Strategy,
    cfg.SpreadThreshold,
    cfg.SellSpreadThreshold,
    cfg.TradeSize,
)


	if err != nil {
		log.Fatal("❌ Không khởi tạo được strategy:", err)
	}

	logWriter := logger.NewLogger("logs/trades.csv")
	defer logWriter.Close()

	exec := &execution.Executor{
		Size:   cfg.TradeSize,
		Logger: logWriter,
	}


	runner := engine.Runner{
		Strategy: strat,
		Executor: exec,
		Interval: time.Duration(cfg.TickIntervalMs) * time.Millisecond,
	}

	log.Println("🚀 Bắt đầu bot...")
	runner.Start(collector.GetBestPrice)
}
