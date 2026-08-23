// Package service 实现业务逻辑层。
package service

import (
	"notification/internal/config"
	"notification/internal/delivery"
	"notification/internal/store"
	"notification/pkg/logger"
)

// Service 业务服务聚合。
type Service struct {
	store       store.Store
	log         *logger.Logger
	cfg         *config.Config
	transport   delivery.Transport
	asyncRunner *delivery.AsyncRunner
}

// New 创建业务服务。
func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return NewWithTransport(st, log, cfg, delivery.NewMemoryTransport())
}

func NewWithTransport(st store.Store, log *logger.Logger, cfg *config.Config, transport delivery.Transport) *Service {
	return &Service{store: st, log: log, cfg: cfg, transport: transport, asyncRunner: &delivery.AsyncRunner{}}
}
