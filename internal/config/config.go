package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	PostgresDSN   string        `yaml:"postgres_dsn"`
	MigrationPath string        `yaml:"migration_path"`
	KafkaBrokers  string        `yaml:"kafka_brokers"`
	KafkaTopic    string        `yaml:"kafka_topic"`
	KafkaGroup    string        `yaml:"kafka_group"`
	HTTPAddr      string        `yaml:"http_addr"`
	CacheCapacity int           `yaml:"cache_capacity"`
	ShardCount    int           `yaml:"shard_count"`
	CleanupTick   time.Duration `yaml:"cleanup_tick"`
	CacheTTL      time.Duration `yaml:"cache_ttl"`
	WarmupLimit   int           `yaml:"warmup_limit"`
	QueryTTL      time.Duration `yaml:"query_ttl"`
}

func LoadConfig(path string) (Config, error) {
	cfg := Config{}
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	err = yaml.Unmarshal(b, &cfg)
	if err != nil {
		return cfg, err
	}

	if v := os.Getenv("POSTGRES_DSN"); v != "" {
		cfg.PostgresDSN = v
	}
	if v := os.Getenv("MIGRATION_PATH"); v != "" {
		cfg.MigrationPath = v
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
		_, err := fmt.Sscanf(v, "%d", &cfg.CacheCapacity)
		if err != nil {
			return Config{}, err
		}
	}
	if v := os.Getenv("SHARD_COUNT"); v != "" {
		_, err := fmt.Sscanf(v, "%d", &cfg.CacheCapacity)
		if err != nil {
			return Config{}, err
		}
	}
	if v := os.Getenv("CACHE_TTL"); v != "" {
		d, _ := time.ParseDuration(v)
		if d > 0 {
			cfg.CacheTTL = d
		}
	}
	if v := os.Getenv("WARMUP_LIMIT"); v != "" {
		_, err := fmt.Sscanf(v, "%d", &cfg.WarmupLimit)
		if err != nil {
			return Config{}, err
		}
	}

	if v := os.Getenv("CLEANUP_TICK"); v != "" {
		d, _ := time.ParseDuration(v)
		if d > 0 {
			cfg.QueryTTL = d
		} else {
			cfg.QueryTTL = 10 * time.Second
		}
	}

	if v := os.Getenv("QUERY_TTL"); v != "" {
		d, _ := time.ParseDuration(v)
		if d > 0 {
			cfg.QueryTTL = d
		} else {
			cfg.QueryTTL = 30 * time.Second
		}
	}

	cfg, err = setDefault(cfg)
	if err != nil {
		return cfg, err
	}

	return cfg, nil
}

func setDefault(cfg Config) (Config, error) {
	if cfg.PostgresDSN == "" || cfg.KafkaBrokers == "" || cfg.KafkaTopic == "" || cfg.KafkaGroup == "" {
		return Config{}, fmt.Errorf("invalid config: missing required fields")
	}
	if cfg.MigrationPath == "" {
		cfg.MigrationPath = "./migrations"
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
