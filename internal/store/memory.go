package store

import (
	"sync"

	"notification/internal/model"
)

// MemoryStore 基于内存的 Store 实现。
type MemoryStore struct {
	mu            sync.RWMutex
	channels      map[string]*model.Channel
	templates     map[string]*model.Template
	subscriptions map[string]*model.Subscription
	notifications map[string]*model.Notification
	deliveries    map[string]*model.Delivery
}

// NewMemoryStore 创建空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		channels:      make(map[string]*model.Channel),
		templates:     make(map[string]*model.Template),
		subscriptions: make(map[string]*model.Subscription),
		notifications: make(map[string]*model.Notification),
		deliveries:    make(map[string]*model.Delivery),
	}
}

var _ Store = (*MemoryStore)(nil)
