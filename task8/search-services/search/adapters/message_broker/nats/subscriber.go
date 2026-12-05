package message_publisher

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"
)

type NatsBroker struct {
	subject string
	logger  *slog.Logger
	conn    *nats.Conn
}

func Connect(url, subject string, logger *slog.Logger) (*NatsBroker, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	return &NatsBroker{subject: subject, conn: nc, logger: logger}, nil
}

func (b *NatsBroker) Subscribe(
	ctx context.Context,
	onUpdate func(context.Context) error,
) error {
	sub, err := b.conn.Subscribe(b.subject, func(msg *nats.Msg) {
		if ctx.Err() != nil {
			return
		}

		if err := onUpdate(ctx); err != nil {
			b.logger.ErrorContext(ctx, "error updating index by receiving message from NATS", "error", err)
		}
	})

	if err != nil {
		return fmt.Errorf("subscribe to index updates: %w", err)
	}

	<-ctx.Done()

	if err := sub.Unsubscribe(); err != nil {
		return fmt.Errorf("error unsubscribe from NATS subject: %w", err)
	}
	return nil
}
