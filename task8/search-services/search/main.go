package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	searchpb "yadro.com/course/proto/search"
	"yadro.com/course/search/adapters/db"
	searchgrpc "yadro.com/course/search/adapters/grpc"
	message_subscriber "yadro.com/course/search/adapters/message_broker/nats"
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

	defer func() {
		if cerr := listener.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("error stopping listener %v", cerr))
		}
	}()

	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	server := grpc.NewServer(grpc.MaxRecvMsgSize(8 << 10))
	searchpb.RegisterSearchServer(server, searchgrpc.NewSearchServer(searcher, logger))
	reflection.Register(server)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// message broker
	natsSubscriber, err := message_subscriber.Connect(cfg.BrokerAddress, "message.updates", logger)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS server: %w", err)
	}
	defer natsSubscriber.Close()

	err = natsSubscriber.Subscribe(ctx, searcher.BuildIndex)
	if err != nil {
		return fmt.Errorf("error adding update event subscription: %w", err)
	}
	if cfg.IndexTTL <= 0 {
		return fmt.Errorf("index TTL must be positive")
	}

	startBuildingIndex(ctx, cfg.IndexTTL, searcher, logger)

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

func startBuildingIndex(ctx context.Context, indexTTL time.Duration, searcher *core.SearchService, logger *slog.Logger) {
	err := searcher.BuildIndex(ctx)

	if err != nil {
		logger.Error("error while building index", "error", err)
	}

	go func() {
		ticker := time.NewTicker(indexTTL)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return

			case <-ticker.C:
				if ctx.Err() != nil {
					return
				}
				if err := searcher.BuildIndex(ctx); err != nil && ctx.Err() == nil {
					logger.Error("rebuild index", "error", err)
				}
			}
		}
	}()
}
