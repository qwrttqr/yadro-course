package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	searchpb "yadro.com/course/proto/search"
	"yadro.com/course/search/adapters/db"
	searchgrpc "yadro.com/course/search/adapters/grpc"
	"yadro.com/course/search/config"
	"yadro.com/course/search/core"
)

func main() {
	configPath := flag.String("config", "config.yaml", "server configuration file")
	flag.Parse()
	cfg := config.MustLoad(*configPath)

	var logOutput io.Writer
	if cfg.LogFile != "" {
		file, err := os.OpenFile(cfg.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			log.Fatalf("open log file: %v", err)
		}
		defer file.Close()
		logOutput = file
	}

	logger := mustMakeLogger(cfg.LogLevel, logOutput)
	if err := run(cfg, logger); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func run(cfg config.Config, logger *slog.Logger) error {
	logger.Info("starting server")

	storage, err := db.New(logger, cfg.DBAddress)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	searcher := core.NewSearchService(storage, logger)

	listener, err := net.Listen("tcp", cfg.SearchAddress)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	server := grpc.NewServer(grpc.MaxRecvMsgSize(8 << 10))
	searchpb.RegisterSearchServer(server, searchgrpc.NewSearchServer(searcher, logger))
	reflection.Register(server)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		logger.Debug("shutting down server")
		server.GracefulStop()
	}()

	if err := server.Serve(listener); err != nil {
		return fmt.Errorf("serve gRPC: %w", err)
	}
	return nil
}

func mustMakeLogger(logLevel string, output io.Writer) *slog.Logger {
	var level slog.Level
	if err := level.UnmarshalText([]byte(logLevel)); err != nil {
		panic(err)
	}
	options := &slog.HandlerOptions{Level: level}
	if output != nil {
		return slog.New(slog.NewJSONHandler(output, options))
	}
	return slog.New(slog.NewTextHandler(os.Stderr, options))
}
