package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ptbji/internal/app"
	"ptbji/internal/config"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("pengaturan: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	a, err := app.Open(ctx, cfg)
	cancel()
	if err != nil {
		log.Fatalf("start: %v", err)
	}
	server := a.Router()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		_ = server.ShutdownWithTimeout(5 * time.Second)
		os.Exit(0) // unfinished jobs are marked failed on next start
	}()

	log.Printf("backend listening on %s", cfg.Addr)
	if err := server.Listen(cfg.Addr); err != nil {
		log.Fatal(err)
	}
	select {}
}
