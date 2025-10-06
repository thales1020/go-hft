package logger

import (
	"encoding/csv"
	"log"
	"os"
	"strconv"
)

type TradeLog struct {
	Timestamp string
	Side      string
	Price     float64
	Qty       float64
	QuoteQty  float64
	TradeID   int
}

type Logger struct {
	writer *csv.Writer
	file   *os.File
}

func NewLogger(path string) *Logger {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("❌ Không thể mở file log: %v", err)
	}

	w := csv.NewWriter(f)

	// Ghi header nếu file mới
	info, _ := f.Stat()
	if info.Size() == 0 {
		_ = w.Write([]string{"Timestamp", "Side", "Price", "Qty", "QuoteQty", "TradeID"})
	}

	return &Logger{
		writer: w,
		file:   f,
	}
}

func (l *Logger) Write(logEntry TradeLog) {
	record := []string{
		logEntry.Timestamp,
		logEntry.Side,
		strconv.FormatFloat(logEntry.Price, 'f', 6, 64),
		strconv.FormatFloat(logEntry.Qty, 'f', 6, 64),
		strconv.FormatFloat(logEntry.QuoteQty, 'f', 6, 64),
		strconv.Itoa(logEntry.TradeID),
	}

	_ = l.writer.Write(record)
	l.writer.Flush()
}

func (l *Logger) Close() {
	l.file.Close()
}
