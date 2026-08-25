package service

import (
	"sort"
	"time"

	"notification/internal/model"
	"notification/pkg/idgen"
)

// CreateChannel 创建通知渠道。
func (s *Service) CreateChannel(name, typ, config string, enabled bool) (*model.Channel, error) {
	now := time.Now()
	c := &model.Channel{
		ID:        idgen.Hex(),
		Name:      name,
		Type:      typ,
		Config:    config,
		Enabled:   enabled,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateChannel(c); err != nil {
		return nil, err
	}
	return c, nil
}

// GetChannel 获取渠道详情。
func (s *Service) GetChannel(id string) (*model.Channel, error) {
	return s.store.GetChannel(id)
}

// ListChannels 分页查询渠道。
func (s *Service) ListChannels(filter model.ChannelFilter, page, size int) ([]*model.Channel, int, error) {
	all := s.store.ListChannels()
	matched := make([]*model.Channel, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Channel{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// UpdateChannel 更新渠道。
func (s *Service) UpdateChannel(id, name, typ, config string, enabled bool) (*model.Channel, error) {
	existing, err := s.store.GetChannel(id)
	if err != nil {
		return nil, err
	}
	existing.Name = name
	existing.Type = typ
	existing.Config = config
	existing.Enabled = enabled
	existing.UpdatedAt = time.Now()
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateChannel(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteChannel 删除渠道。
func (s *Service) DeleteChannel(id string) error {
	return s.store.DeleteChannel(id)
}

// ChannelStats 渠道统计结果。
type ChannelStats struct {
	ChannelID   string `json:"channel_id"`
	Name        string `json:"name"`
	Total       int    `json:"total"`
	Sent        int    `json:"sent"`
	Failed      int    `json:"failed"`
	Subscribers int    `json:"subscribers"`
}

// StatsChannels 统计每个渠道的通知量与订阅数。
func (s *Service) StatsChannels() ([]*ChannelStats, error) {
	stats := make([]*ChannelStats, 0, len(s.store.ListChannels()))
	for _, ch := range s.store.ListChannels() {
		cs := &ChannelStats{ChannelID: ch.ID, Name: ch.Name}
		for _, n := range s.store.ListNotifications() {
			if n.ChannelID != ch.ID {
				continue
			}
			cs.Total++
			switch n.Status {
			case model.NotificationSent:
				cs.Sent++
			case model.NotificationFailed:
				cs.Failed++
			}
		}
		for _, sub := range s.store.ListSubscriptions() {
			if sub.ChannelID == ch.ID {
				cs.Subscribers++
			}
		}
		stats = append(stats, cs)
	}
	return stats, nil
}
