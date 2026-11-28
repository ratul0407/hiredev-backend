package main

import (
	"github.com/ratul0407/hiredev-backend/internal/config"
	"github.com/ratul0407/hiredev-backend/internal/server"
)

func main() {
	cfg := config.LoadEnv()
	server.Start(cfg)
}
