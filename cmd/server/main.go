package main

import (
	"log"

	"github.com/888zxc/microfast/config"
	"github.com/888zxc/microfast/internal/limiter"
	"github.com/888zxc/microfast/internal/logger"
	"github.com/888zxc/microfast/internal/server"
)

func main() {
	logger.InitLogger()
	conf := config.LoadConfig()
	lim := limiter.NewLimiter(conf.LimitPerSec)
	srv := server.NewServer(conf, lim)
	if err := srv.Start(); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
