package model

import (
	"strings"
	"time"
)

const (
	DeliveryQueued    = "queued"
	DeliverySending   = "sending"
	DeliveryDelivered = "delivered"
	DeliveryFailed    = "failed"
	DeliveryCanceled  = "canceled"
)

// Delivery describes one externally dispatched notification.
type Delivery struct {
	ID             string            `json:"id"`
	NotificationID string            `json:"notification_id"`
	UserID         string            `json:"user_id"`
	ChannelID      string            `json:"channel_id"`
	Payload        []byte            `json:"payload"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	Status         string            `json:"status"`
	Attempt        int               `json:"attempt"`
	Version        uint64            `json:"version"`
	Error          string            `json:"error,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

func (d *Delivery) Validate() error {
	d.NotificationID = strings.TrimSpace(d.NotificationID)
	d.UserID = strings.TrimSpace(d.UserID)
	d.ChannelID = strings.TrimSpace(d.ChannelID)
	if d.NotificationID == "" {
		return NewValidationError("notification_id", "通知ID不能为空")
	}
	if d.UserID == "" {
		return NewValidationError("user_id", "用户ID不能为空")
	}
	if d.ChannelID == "" {
		return NewValidationError("channel_id", "渠道ID不能为空")
	}
	if d.Status == "" {
		d.Status = DeliveryQueued
	}
	return nil
}

// Clone transfers ownership of all mutable fields to the caller.
func (d *Delivery) Clone() *Delivery {
	if d == nil {
		return nil
	}
	out := *d
	out.Payload = append([]byte(nil), d.Payload...)
	// Metadata 是引用类型，浅拷贝会让多条记录共享同一个 map，
	// 后续写入会把别的记录也改掉，必须深拷贝。
	if d.Metadata != nil {
		out.Metadata = make(map[string]string, len(d.Metadata))
		for key, value := range d.Metadata {
			out.Metadata[key] = value
		}
	}
	return &out
}
