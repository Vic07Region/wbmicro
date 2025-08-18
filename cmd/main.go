package main

import (
	"log"
	"wbmicrotw/internal/app"
	"wbmicrotw/internal/config"
)

func main() {
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := app.Run(cfg); err != nil {
		panic(err)
	}
}
