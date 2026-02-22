package main

import (
	"context"
	"log"
	"os"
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

	go func() {
		log.Printf("Server starting on port %s", cfg.ServerPort)
		if err := appContainer.Fiber.Listen(":" + cfg.ServerPort); err != nil {
			log.Printf("Server stopped: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	signal.Stop(quit)

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := appContainer.Fiber.ShutdownWithContext(ctx); err != nil {
		log.Printf("Fiber shutdown error: %v", err)
	}

	appContainer.DB.Close()
	appContainer.Redis.Close()

	log.Println("Server exited properly")
}
