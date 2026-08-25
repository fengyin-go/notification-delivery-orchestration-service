package model

import (
	"strings"
	"time"
)

const (
	NotificationPending = "pending"
	NotificationSent    = "sent"
	NotificationFailed  = "failed"
)

var notificationTransitions = map[string]map[string]bool{
	NotificationPending: {NotificationSent: true, NotificationFailed: true},
	NotificationSent:    {},
	NotificationFailed:  {NotificationPending: true},
}

// CanNotificationTransition 判断通知状态是否可流转。
func CanNotificationTransition(from, to string) bool {
	if m, ok := notificationTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Notification 通知送达记录实体。
type Notification struct {
	ID         string     `json:"id"`
	TemplateID string     `json:"template_id"`
	ChannelID  string     `json:"channel_id"`
	UserID     string     `json:"user_id"`
	Title      string     `json:"title"`
	Content    string     `json:"content"`
	Status     string     `json:"status"`
	Error      string     `json:"error,omitempty"`
	SentAt     *time.Time `json:"sent_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// Validate 校验通知字段。
func (n *Notification) Validate() error {
	n.TemplateID = strings.TrimSpace(n.TemplateID)
	n.ChannelID = strings.TrimSpace(n.ChannelID)
	n.UserID = strings.TrimSpace(n.UserID)
	n.Title = strings.TrimSpace(n.Title)
	n.Content = strings.TrimSpace(n.Content)
	if n.UserID == "" {
		return NewValidationError("user_id", "用户ID不能为空")
	}
	if n.Status == "" {
		n.Status = NotificationPending
	}
	if n.Status != NotificationPending && n.Status != NotificationSent && n.Status != NotificationFailed {
		return NewValidationError("status", "通知状态不合法")
	}
	return nil
}

// NotificationFilter 通知筛选条件。
type NotificationFilter struct {
	UserID    string
	ChannelID string
	Status    string
}

// Match 判断通知是否命中筛选条件。
func (f NotificationFilter) Match(n *Notification) bool {
	if f.UserID != "" && n.UserID != f.UserID {
		return false
	}
	if f.ChannelID != "" && n.ChannelID != f.ChannelID {
		return false
	}
	if f.Status != "" && n.Status != f.Status {
		return false
	}
	return true
}
