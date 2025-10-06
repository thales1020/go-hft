# go-hft — High-Frequency Crypto Trader in Go (Binance WS/REST)

Pipeline:
- **Collector:** Collect realtime data from Binance WebSocket  
- **Strategy:** Spread mean-reversion 
- **Executor:** Gửi lệnh REST ký HMAC  
- **Runner:**  tick/event loop
- **Logger:** Ghi CSV tick/trade để backtest.

## Quickstart
```bash
git clone https://github.com/<yourname>/go-hft.git
cd go-hft
cp .env.example .env
go run ./cmd/trader
