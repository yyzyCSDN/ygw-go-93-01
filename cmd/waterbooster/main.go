package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg, err := parseConfig(os.Args[1:])
	if err != nil {
		log.Fatalf("parse config: %v", err)
	}
	service, err := NewService(cfg.Dir)
	if err != nil {
		log.Fatalf("init service: %v", err)
	}
	defer service.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go service.Run(ctx)
	log.Printf("service: %s", service)

	server := &http.Server{
		Addr:    cfg.Addr,
		Handler: service.Handler(),
	}
	log.Printf("waterbooster listening on %s", cfg.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}
