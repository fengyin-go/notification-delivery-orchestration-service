package model

import (
	"strings"
	"time"
)

const (
	ChannelEmail   = "email"
	ChannelSMS     = "sms"
	ChannelPush    = "push"
	ChannelWebhook = "webhook"
)

// Channel 通知渠道实体。
type Channel struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Config    string    `json:"config"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验渠道字段。
func (c *Channel) Validate() error {
	c.Name = strings.TrimSpace(c.Name)
	c.Type = strings.TrimSpace(c.Type)
	if c.Name == "" {
		return NewValidationError("name", "渠道名称不能为空")
	}
	if c.Type == "" {
		c.Type = ChannelEmail
	}
	switch c.Type {
	case ChannelEmail, ChannelSMS, ChannelPush, ChannelWebhook:
	default:
		return NewValidationError("type", "渠道类型不合法")
	}
	return nil
}

// ChannelFilter 渠道筛选条件。
type ChannelFilter struct {
	Type    string
	Keyword string
}

// Match 判断渠道是否命中筛选条件。
func (f ChannelFilter) Match(c *Channel) bool {
	if f.Type != "" && c.Type != f.Type {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(c.Name), k) {
			return false
		}
	}
	return true
}
