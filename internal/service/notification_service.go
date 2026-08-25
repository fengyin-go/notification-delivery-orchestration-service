package service

import (
	"sort"
	"time"

	"notification/internal/model"
	"notification/pkg/idgen"
)

// SendInput 发送通知入参。
type SendInput struct {
	TemplateID string
	ChannelID  string
	UserID     string
	Title      string
	Vars       map[string]string
}

// SendNotification 渲染模板并创建一条待发送通知。
func (s *Service) SendNotification(in SendInput) (*model.Notification, error) {
	tpl, err := s.store.GetTemplate(in.TemplateID)
	if err != nil {
		return nil, err
	}
	if !tpl.Enabled {
		return nil, model.NewValidationError("template_id", "模板已禁用")
	}
	ch, err := s.store.GetChannel(in.ChannelID)
	if err != nil {
		return nil, err
	}
	if !ch.Enabled {
		return nil, model.NewValidationError("channel_id", "渠道已禁用")
	}
	now := time.Now()
	n := &model.Notification{
		ID:         idgen.Hex(),
		TemplateID: in.TemplateID,
		ChannelID:  in.ChannelID,
		UserID:     in.UserID,
		Title:      in.Title,
		Content:    tpl.Render(in.Vars),
		Status:     model.NotificationPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := n.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateNotification(n); err != nil {
		return nil, err
	}
	return n, nil
}

// GetNotification 获取通知详情。
func (s *Service) GetNotification(id string) (*model.Notification, error) {
	return s.store.GetNotification(id)
}

// ListNotifications 分页查询通知。
func (s *Service) ListNotifications(filter model.NotificationFilter, page, size int) ([]*model.Notification, int, error) {
	all := s.store.ListNotifications()
	matched := make([]*model.Notification, 0, len(all))
	for _, n := range all {
		if filter.Match(n) {
			matched = append(matched, n)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Notification{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// MarkSent 标记通知送达成功。
func (s *Service) MarkSent(id string) (*model.Notification, error) {
	return s.transitionNotification(id, model.NotificationSent, "")
}

// MarkFailed 标记通知发送失败。
func (s *Service) MarkFailed(id, reason string) (*model.Notification, error) {
	return s.transitionNotification(id, model.NotificationFailed, reason)
}

// transitionNotification 转换通知状态。状态校验在存储层加锁后原子地重做，
// 因此两个并发的终态回调（sent/failed）只会成功一个，另一个返回 ErrConflict。
func (s *Service) transitionNotification(id, status, reason string) (*model.Notification, error) {
	existing, err := s.store.GetNotification(id)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	// 在副本上构造新状态，存储层会在锁内重新校验当前状态是否仍允许该流转。
	existing.Status = status
	existing.Error = reason
	existing.SentAt = &now
	existing.UpdatedAt = now
	if err := s.store.UpdateNotification(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// RetryNotification 将失败通知重置为待发送（重试）。
func (s *Service) RetryNotification(id string) (*model.Notification, error) {
	existing, err := s.store.GetNotification(id)
	if err != nil {
		return nil, err
	}
	if existing.Status != model.NotificationFailed {
		return nil, model.NewValidationError("status", "仅失败通知可重试")
	}
	// 由存储层在锁内原子校验：failed -> pending。若并发已被流转到终态，返回 ErrConflict。
	existing.Status = model.NotificationPending
	existing.Error = ""
	existing.SentAt = nil
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateNotification(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// SendToSubscribers 向订阅了指定渠道的全部用户发送通知，返回发送数量。
func (s *Service) SendToSubscribers(templateID, channelID, title string, vars map[string]string) (int, error) {
	tpl, err := s.store.GetTemplate(templateID)
	if err != nil {
		return 0, err
	}
	if !tpl.Enabled {
		return 0, model.NewValidationError("template_id", "模板已禁用")
	}
	ch, err := s.store.GetChannel(channelID)
	if err != nil {
		return 0, err
	}
	if !ch.Enabled {
		return 0, model.NewValidationError("channel_id", "渠道已禁用")
	}
	users, err := s.SubscribedUserIDs(channelID)
	if err != nil {
		return 0, err
	}
	for _, uid := range users {
		if _, err := s.SendNotification(SendInput{
			TemplateID: templateID,
			ChannelID:  channelID,
			UserID:     uid,
			Title:      title,
			Vars:       vars,
		}); err != nil {
			return 0, err
		}
	}
	return len(users), nil
}

// NotificationStats 通知统计结果。
type NotificationStats struct {
	UserID  string `json:"user_id"`
	Total   int    `json:"total"`
	Pending int    `json:"pending"`
	Sent    int    `json:"sent"`
	Failed  int    `json:"failed"`
}

// StatsNotifications 按状态统计通知数量。
func (s *Service) StatsNotifications(userID string) (*NotificationStats, error) {
	stats := &NotificationStats{UserID: userID}
	for _, n := range s.store.ListNotifications() {
		if userID != "" && n.UserID != userID {
			continue
		}
		stats.Total++
		switch n.Status {
		case model.NotificationPending:
			stats.Pending++
		case model.NotificationSent:
			stats.Sent++
		case model.NotificationFailed:
			stats.Failed++
		}
	}
	return stats, nil
}
