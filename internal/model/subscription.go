package model

import (
	"strings"
	"time"
)

// Subscription 用户订阅实体。
type Subscription struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	ChannelID string    `json:"channel_id"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验订阅字段。
func (s *Subscription) Validate() error {
	s.UserID = strings.TrimSpace(s.UserID)
	s.ChannelID = strings.TrimSpace(s.ChannelID)
	if s.UserID == "" {
		return NewValidationError("user_id", "用户ID不能为空")
	}
	if s.ChannelID == "" {
		return NewValidationError("channel_id", "渠道ID不能为空")
	}
	return nil
}

// SubscriptionFilter 订阅筛选条件。
type SubscriptionFilter struct {
	UserID    string
	ChannelID string
}

// Match 判断订阅是否命中筛选条件。
func (f SubscriptionFilter) Match(s *Subscription) bool {
	if f.UserID != "" && s.UserID != f.UserID {
		return false
	}
	if f.ChannelID != "" && s.ChannelID != f.ChannelID {
		return false
	}
	return true
}
