package server

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/reuseport"
	"go.uber.org/zap"

	"github.com/888zxc/microfast/config"
	"github.com/888zxc/microfast/internal/handler"
	"github.com/888zxc/microfast/internal/limiter"
	"github.com/888zxc/microfast/internal/logger"
	"github.com/888zxc/microfast/internal/middleware"
)

// Server wraps a fasthttp.Server with its runtime configuration.
type Server struct {
	server *fasthttp.Server
	cfg    *config.Config
}

// NewServer creates a ready-to-start Server with the full middleware chain.
func NewServer(cfg *config.Config, lim *limiter.Limiter) *Server {
	h := middleware.Chain(
		middleware.Recovery(),
		middleware.RequestID(),
		middleware.Logging(),
		middleware.RateLimit(lim),
		middleware.SecureHeaders(),
		middleware.CORS(),
	)(handler.MainHandler)

	return &Server{
		server: &fasthttp.Server{
			Handler:            h,
			Name:               "microfast",
			Logger:             log.New(os.Stderr, "[microfast] ", log.LstdFlags),
			ReadTimeout:        cfg.ReadTimeout,
			WriteTimeout:       cfg.WriteTimeout,
			IdleTimeout:        cfg.IdleTimeout,
			MaxConnsPerIP:      cfg.MaxConnsPerIP,
			MaxRequestsPerConn: cfg.MaxRequestsPerConn,
		},
		cfg: cfg,
	}
}

// Start binds to the configured port and blocks until SIGINT/SIGTERM.
// Shutdown is bounded by ShutdownTimeout to prevent hanging on idle conns.
func (s *Server) Start() error {
	ln, err := reuseport.Listen("tcp4", ":"+s.cfg.Port)
	if err != nil {
		return err
	}

	serveErr := make(chan error, 1)
	go func() {
		logger.L().Info("listening",
			zap.String("port", s.cfg.Port),
			zap.Duration("read_timeout", s.cfg.ReadTimeout),
			zap.Duration("write_timeout", s.cfg.WriteTimeout),
			zap.Duration("idle_timeout", s.cfg.IdleTimeout),
		)
		serveErr <- s.server.Serve(ln)
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-stop:
		logger.L().Info("shutdown signal received", zap.String("signal", sig.String()))
	case err := <-serveErr:
		return err
	}

	logger.L().Info("shutting down", zap.Duration("timeout", s.cfg.ShutdownTimeout))
	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.ShutdownTimeout)
	defer cancel()

	if err := s.server.ShutdownWithContext(ctx); err != nil {
		logger.L().Error("graceful shutdown failed", zap.Error(err))
		return s.server.Shutdown()
	}

	logger.L().Info("server stopped")
	return nil
}
