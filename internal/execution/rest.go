package execution

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"time"

	"go-hft/internal/logger"
	"go-hft/internal/strategy"

	"github.com/go-resty/resty/v2"
	"github.com/joho/godotenv"
)

type Executor struct {
	Size      float64
	lastOrder time.Time
	Logger    *logger.Logger
}

func init() { _ = godotenv.Load() }

// ===== Struct minimal để parse JSON trả về từ Binance testnet =====
type orderFill struct {
	Price string `json:"price"`
	Qty   string `json:"qty"`
	// commission, commissionAsset,… có thể bổ sung sau
	TradeID int `json:"tradeId"`
}
type orderResp struct {
	CummulativeQuoteQty string      `json:"cummulativeQuoteQty"`
	Fills               []orderFill `json:"fills"`
}

func (e *Executor) SendOrder(sig strategy.Signal) {
	// 1) bỏ qua nếu không phải buy/sell
	if sig.Action != "buy" && sig.Action != "sell" {
		return
	}

	// 2) Cool-down 5 giây để không spam lệnh
	if time.Since(e.lastOrder) < 5*time.Second {
		log.Println("⏳ Cool-down – bỏ qua lệnh")
		return
	}
	e.lastOrder = time.Now()

	// 3) Chuẩn bị REST request
	endpoint := "https://testnet.binance.vision/api/v3/order"
	apiKey := os.Getenv("BINANCE_API_KEY")
	secretKey := os.Getenv("BINANCE_API_SECRET")
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)

	data := url.Values{}
	data.Set("symbol", "BTCUSDT")
	data.Set("side", sig.Action)
	data.Set("type", "MARKET")
	data.Set("quantity", fmt.Sprintf("%.6f", sig.Size))
	data.Set("timestamp", ts)

	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(data.Encode()))
	data.Set("signature", hex.EncodeToString(mac.Sum(nil)))

	// 4) Gửi yêu cầu
	client := resty.New()
	resp, err := client.R().
		SetHeader("X-MBX-APIKEY", apiKey).
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetBody(data.Encode()).
		Post(endpoint)
	if err != nil {
		log.Println("❌ Lỗi gửi lệnh:", err)
		return
	}
	log.Printf("✅ Phản hồi lệnh %s: %s\n", sig.Action, resp.String())

	// 5) Parse JSON để lấy thông tin log
	var ord orderResp
	if err := json.Unmarshal(resp.Body(), &ord); err != nil {
		log.Println("❗ Không parse được JSON:", err)
		return
	}
	if len(ord.Fills) == 0 {
		log.Println("❗ Không có fill trong phản hồi")
		return
	}

	price, _ := strconv.ParseFloat(ord.Fills[0].Price, 64)
	qty, _ := strconv.ParseFloat(ord.Fills[0].Qty, 64)
	quoteQty, _ := strconv.ParseFloat(ord.CummulativeQuoteQty, 64)
	tradeID := ord.Fills[0].TradeID

	// 6) Ghi vào CSV
	e.Logger.Write(logger.TradeLog{
		Timestamp: time.Now().Format("2006-01-02 15:04:05"),
		Side:      sig.Action,
		Price:     price,
		Qty:       qty,
		QuoteQty:  quoteQty,
		TradeID:   tradeID,
	})
}
