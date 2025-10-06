package config

import (
	"os"
	"log"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Symbol          string  `yaml:"symbol"`
	SpreadThreshold float64 `yaml:"spreadThreshold"`
	TickIntervalMs  int     `yaml:"tickIntervalMs"`
	TradeSize       float64 `yaml:"tradeSize"`
	Strategy        string  `yaml:"strategy"`
	SellSpreadThreshold float64 `yaml:"sellSpreadThreshold"`
}

func LoadConfig(path string) *Config {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Không thể đọc file config: %v", err)
	}

	var cfg Config
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		log.Fatalf("Không thể parse YAML: %v", err)
	}

	return &cfg
}
