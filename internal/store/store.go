// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"notification/internal/model"
)

var (
	// ErrNotFound 记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 记录已存在或状态冲突。
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法。
type Store interface {
	// Channel
	CreateChannel(c *model.Channel) error
	GetChannel(id string) (*model.Channel, error)
	ListChannels() []*model.Channel
	UpdateChannel(c *model.Channel) error
	DeleteChannel(id string) error

	// Template
	CreateTemplate(t *model.Template) error
	GetTemplate(id string) (*model.Template, error)
	ListTemplates() []*model.Template
	UpdateTemplate(t *model.Template) error
	DeleteTemplate(id string) error

	// Subscription
	CreateSubscription(s *model.Subscription) error
	GetSubscription(id string) (*model.Subscription, error)
	ListSubscriptions() []*model.Subscription
	UpdateSubscription(s *model.Subscription) error
	DeleteSubscription(id string) error

	// Notification
	CreateNotification(n *model.Notification) error
	GetNotification(id string) (*model.Notification, error)
	ListNotifications() []*model.Notification
	UpdateNotification(n *model.Notification) error
	DeleteNotification(id string) error

	// Delivery
	CreateDelivery(d *model.Delivery) error
	GetDelivery(id string) (*model.Delivery, error)
	ListDeliveries() []*model.Delivery
	UpdateDelivery(d *model.Delivery) error
}
