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

// Clone 返回一份独立快照，Payload 底层数组与 Metadata 映射均与原值脱钩。
func (m Message) Clone() Message {
	return Message{
		DeliveryID: m.DeliveryID,
		UserID:    m.UserID,
		ChannelID: m.ChannelID,
		Payload:   cloneBytes(m.Payload),
		Metadata:  cloneStringMap(m.Metadata),
	}
}

func cloneBytes(b []byte) []byte {
	if b == nil {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

func cloneStringMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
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
	// 存档留一份独立快照，避免后续改动调用方数据回流到已投递消息。
	t.messages = append(t.messages, message.Clone())
	return nil
}

func (t *MemoryTransport) Messages() []Message {
	t.mu.Lock()
	defer t.mu.Unlock()
	items := make([]Message, len(t.messages))
	for i, m := range t.messages {
		items[i] = m.Clone()
	}
	return items
}
