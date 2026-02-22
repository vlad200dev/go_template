package main

import (
	"context"
	"log"
	"os/signal"
	"simple_project/internal/configs"
	"syscall"
	"time"
)

// @title           SimpleProject API
// @version         1.0
// @description     Production API
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg, err := configs.LoadAppProps()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	appContainer, err := NewAppDI(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	appCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	appContainer.KafkaConsumer.Start(appCtx)

	go func() {
		log.Printf("Server starting on port %s", cfg.ServerPort)
		if err := appContainer.Fiber.Listen(":" + cfg.ServerPort); err != nil {
			log.Printf("Server stopped: %v", err)
		}
	}()

	<-appCtx.Done()
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := appContainer.Fiber.ShutdownWithContext(ctx); err != nil {
		log.Printf("Fiber shutdown error: %v", err)
	}

	if err := appContainer.KafkaConsumer.Close(); err != nil {
		log.Printf("Kafka consumer shutdown error: %v", err)
	}

	if err := appContainer.KafkaProducer.Close(); err != nil {
		log.Printf("Kafka producer shutdown error: %v", err)
	}

	appContainer.DB.Close()

	if err := appContainer.Redis.Close(); err != nil {
		log.Printf("Redis shutdown error: %v", err)
	}

	log.Println("Server exited properly")
}
