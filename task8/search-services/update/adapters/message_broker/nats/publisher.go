package message_publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"yadro.com/course/update/core"
)

type NatsBroker struct {
	subject string
	conn    *nats.Conn
}

func Connect(url, subject string) (*NatsBroker, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}
	return &NatsBroker{subject: subject, conn: nc}, nil
}

func (b *NatsBroker) Publish(ctx context.Context, update core.UpdateMessage) error {
	data, err := json.Marshal(update)
	if err != nil {
		return fmt.Errorf("marshal update: %w", err)
	}

	if err := b.conn.Publish(b.subject, data); err != nil {
		return fmt.Errorf("publish update: %w", err)
	}

	flushCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := b.conn.FlushWithContext(flushCtx); err != nil {
		return fmt.Errorf("flush NATS: %w", err)
	}
	return nil
}
