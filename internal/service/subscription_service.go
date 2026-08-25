package service

import (
	"sort"
	"time"

	"notification/internal/model"
	"notification/pkg/idgen"
)

// CreateSubscription 为用户订阅渠道。
func (s *Service) CreateSubscription(userID, channelID string) (*model.Subscription, error) {
	if _, err := s.store.GetChannel(channelID); err != nil {
		return nil, err
	}
	now := time.Now()
	sub := &model.Subscription{
		ID:        idgen.Hex(),
		UserID:    userID,
		ChannelID: channelID,
		Enabled:   true,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := sub.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateSubscription(sub); err != nil {
		return nil, err
	}
	return sub, nil
}

// ListSubscriptions 分页查询订阅。
func (s *Service) ListSubscriptions(filter model.SubscriptionFilter, page, size int) ([]*model.Subscription, int, error) {
	all := s.store.ListSubscriptions()
	matched := make([]*model.Subscription, 0, len(all))
	for _, sub := range all {
		if filter.Match(sub) {
			matched = append(matched, sub)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Subscription{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateSubscription 更新订阅（启用/禁用）。
func (s *Service) UpdateSubscription(id string, enabled bool) (*model.Subscription, error) {
	existing, err := s.store.GetSubscription(id)
	if err != nil {
		return nil, err
	}
	existing.Enabled = enabled
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateSubscription(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteSubscription 删除订阅。
func (s *Service) DeleteSubscription(id string) error {
	return s.store.DeleteSubscription(id)
}

// SubscribedUserIDs 返回订阅了指定渠道的启用用户 ID 列表（去重排序）。
func (s *Service) SubscribedUserIDs(channelID string) ([]string, error) {
	if _, err := s.store.GetChannel(channelID); err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	seen := make(map[string]bool)
	for _, sub := range s.store.ListSubscriptions() {
		if sub.ChannelID == channelID && sub.Enabled && !seen[sub.UserID] {
			seen[sub.UserID] = true
			ids = append(ids, sub.UserID)
		}
	}
	sort.Strings(ids)
	return ids, nil
}

// ListUserChannels 返回用户订阅的渠道详情列表。
func (s *Service) ListUserChannels(userID string) ([]*model.Channel, error) {
	channels := make([]*model.Channel, 0)
	for _, sub := range s.store.ListSubscriptions() {
		if sub.UserID == userID && sub.Enabled {
			if ch, err := s.store.GetChannel(sub.ChannelID); err == nil {
				channels = append(channels, ch)
			}
		}
	}
	return channels, nil
}
