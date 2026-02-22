package main

import (
	"log"
	"simple_project/internal/configs"
)

func main() {

	cfg, err := configs.LoadAppProps()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	appContainer, err := NewAppDI(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}
	defer appContainer.DB.Close()

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := appContainer.Fiber.Listen(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}

}
