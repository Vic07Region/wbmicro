package main

import (
	"log"
	"os"

	"wbmicrotw/internal/app"
	"wbmicrotw/internal/config"
)

func main() {
	configPath := "config/config.yaml"
	if v := os.Getenv("CONFIG_PATH"); v != "" {
		configPath = v
	}
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := app.Run(cfg); err != nil {
		panic(err)
	}
}
