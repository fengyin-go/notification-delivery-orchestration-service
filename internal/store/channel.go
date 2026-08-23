package store

import (
	"notification/internal/model"
)

func (s *MemoryStore) CreateChannel(c *model.Channel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.channels[c.ID] = c
	return nil
}

func (s *MemoryStore) GetChannel(id string) (*model.Channel, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.channels[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListChannels() []*model.Channel {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Channel, 0, len(s.channels))
	for _, c := range s.channels {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) UpdateChannel(c *model.Channel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.channels[c.ID]; !ok {
		return ErrNotFound
	}
	s.channels[c.ID] = c
	return nil
}

func (s *MemoryStore) DeleteChannel(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.channels[id]; !ok {
		return ErrNotFound
	}
	delete(s.channels, id)
	return nil
}
