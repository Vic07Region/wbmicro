package app

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"wbmicrotw/internal/config"
	"wbmicrotw/internal/entity"
	httph "wbmicrotw/internal/http"
	"wbmicrotw/internal/repository/cache"
	"wbmicrotw/internal/repository/kafka"
	"wbmicrotw/internal/repository/postgres"
	"wbmicrotw/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Run(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Printf("failed to connect to postgres: %v", err)
		return err
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Printf("failed to ping postgres: %v", err)
		return err
	}

	repo := postgres.NewRepo(pool, cfg.QueryTTL)

	c := cache.NewLRUCache[string, *entity.Order](cfg.CacheCapacity, cfg.ShardCount, cfg.CacheTTL, cfg.CleanupTick)

	svc := service.NewOrderService(repo, c)
	if err := svc.WarmUp(ctx, cfg.WarmupLimit); err != nil {
		log.Printf("cache warmup error: %v", err)
	}

	consumer := kafka.NewConsumer(cfg.KafkaBrokers, cfg.KafkaTopic, cfg.KafkaGroup, svc)
	go func() {
		if err := consumer.Run(ctx); err != nil {
			log.Printf("consumer stopped: %v", err)
		}
	}()

	mux := http.NewServeMux()
	h := httph.NewHandler(svc)
	mux.HandleFunc("/order/", h.GetOrder)
	mux.HandleFunc("/healthz", h.Health)
	mux.Handle("/", httph.UIHandler())

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: mux}
	go func() {
		log.Printf("HTTP listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Printf("shutting down...")
	ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctxTimeout)
	_ = consumer.Close()
	c.Stop()
	return nil
}
