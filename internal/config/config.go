package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	PostgresDSN   string        `yaml:"postgres_dsn"`
	KafkaBrokers  string        `yaml:"kafka_brokers"`
	KafkaTopic    string        `yaml:"kafka_topic"`
	KafkaGroup    string        `yaml:"kafka_group"`
	HTTPAddr      string        `yaml:"http_addr"`
	CacheCapacity int           `yaml:"cache_capacity"`
	CacheTTL      time.Duration `yaml:"cache_ttl"`
	WarmupLimit   int           `yaml:"warmup_limit"`
	QueryTTL      time.Duration `yaml:"query_ttl"`
}

func LoadConfig(path string) (Config, error) {
	cfg := Config{}
	b, _ := os.ReadFile(path)
	_ = yaml.Unmarshal(b, &cfg)

	if v := os.Getenv("POSTGRES_DSN"); v != "" {
		cfg.PostgresDSN = v
	}
	if v := os.Getenv("KAFKA_BROKERS"); v != "" {
		cfg.KafkaBrokers = v
	}
	if v := os.Getenv("KAFKA_TOPIC"); v != "" {
		cfg.KafkaTopic = v
	}
	if v := os.Getenv("KAFKA_GROUP"); v != "" {
		cfg.KafkaGroup = v
	}
	if v := os.Getenv("HTTP_ADDR"); v != "" {
		cfg.HTTPAddr = v
	}
	if v := os.Getenv("CACHE_CAPACITY"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.CacheCapacity)
	}
	if v := os.Getenv("CACHE_TTL"); v != "" {
		d, _ := time.ParseDuration(v)
		if d > 0 {
			cfg.CacheTTL = d
		}
	}
	if v := os.Getenv("WARMUP_LIMIT"); v != "" {
		fmt.Sscanf(v, "%d", &cfg.WarmupLimit)
	}

	if v := os.Getenv("QUERY_TTL"); v != "" {
		d, _ := time.ParseDuration(v)
		if d > 0 {
			cfg.QueryTTL = d
		} else {
			cfg.QueryTTL = 30 * time.Second
		}
	}

	if cfg.PostgresDSN == "" || cfg.KafkaBrokers == "" || cfg.KafkaTopic == "" || cfg.KafkaGroup == "" {
		return cfg, fmt.Errorf("invalid config: missing required fields")
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = ":8081"
	}
	if cfg.CacheCapacity == 0 {
		cfg.CacheCapacity = 10000
	}
	if cfg.CacheTTL == 0 {
		cfg.CacheTTL = 5 * time.Minute
	}
	if cfg.WarmupLimit == 0 {
		cfg.WarmupLimit = 1000
	}
	return cfg, nil
}
