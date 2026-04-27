package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/egocucumber/task-tracker/internal/config"
	"github.com/egocucumber/task-tracker/internal/handler"
	"github.com/egocucumber/task-tracker/internal/service"
	"github.com/egocucumber/task-tracker/internal/storage"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	store, err := storage.New(ctx, cfg.PostgresURL)
	if err != nil {
		log.Fatalf("storage: %v", err)
	}
	defer store.Close()

	authSvc := service.NewAuth(store, cfg.JWTSecret, cfg.JWTExpiry)
	taskSvc := service.NewTask(store)
	h := handler.New(authSvc, taskSvc, cfg.JWTSecret)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	h.Register(r)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-quit
	log.Println("shutting down...")

	shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Println("done.")
}
