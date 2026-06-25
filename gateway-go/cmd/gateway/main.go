package main

import (
	"log"

	"trustfleet/gateway-go/internal/config"
	"trustfleet/gateway-go/internal/server"
)

func main() {
	cfg := config.FromEnv()
	if err := server.Run(cfg); err != nil {
		log.Fatalf("gateway stopped: %v", err)
	}
}
