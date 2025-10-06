package strategy

type Signal struct {
    Action string  // "buy", "sell", "none"
    Price  float64 // Giá thực hiện đề xuất
    Size   float64 // Khối lượng
}

type Strategy interface {
    OnTick(bid, ask float64) Signal
}
