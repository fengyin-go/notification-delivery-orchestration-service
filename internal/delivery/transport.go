// Package delivery owns external notification transport contracts.
package delivery

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Message is an immutable transport request.
type Message struct {
	DeliveryID string
	UserID     string
	ChannelID  string
	Payload    []byte
	Metadata   map[string]string
}

func (m Message) Clone() Message {
	return m
}

type Transport interface {
	Send(context.Context, Message) error
}

type TemporaryError struct{ Err error }

func (e *TemporaryError) Error() string { return fmt.Sprintf("temporary delivery failure: %v", e.Err) }
func (e *TemporaryError) Unwrap() error { return e.Err }

func IsTemporary(err error) bool {
	var temporary *TemporaryError
	return errors.As(err, &temporary)
}

// MemoryTransport is deterministic and useful for local deployments.
type MemoryTransport struct {
	mu       sync.Mutex
	messages []Message
}

func NewMemoryTransport() *MemoryTransport { return &MemoryTransport{} }

func (t *MemoryTransport) Send(ctx context.Context, message Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.messages = append(t.messages, message)
	return nil
}

func (t *MemoryTransport) Messages() []Message {
	t.mu.Lock()
	defer t.mu.Unlock()
	items := append([]Message(nil), t.messages...)
	return items
}
