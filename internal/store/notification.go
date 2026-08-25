package store

import (
	"notification/internal/model"
)

func (s *MemoryStore) CreateNotification(n *model.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notifications[n.ID] = n.Clone()
	return nil
}

func (s *MemoryStore) GetNotification(id string) (*model.Notification, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, ok := s.notifications[id]
	if !ok {
		return nil, ErrNotFound
	}
	return n.Clone(), nil
}

func (s *MemoryStore) ListNotifications() []*model.Notification {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Notification, 0, len(s.notifications))
	for _, n := range s.notifications {
		list = append(list, n.Clone())
	}
	return list
}

// UpdateNotification replaces the stored notification. It returns ErrConflict if
// the stored status no longer permits the transition in `to`, ensuring two
// concurrent transitions to terminal states cannot both win.
func (s *MemoryStore) UpdateNotification(n *model.Notification) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.notifications[n.ID]
	if !ok {
		return ErrNotFound
	}
	if !model.CanNotificationTransition(current.Status, n.Status) {
		return ErrConflict
	}
	s.notifications[n.ID] = n.Clone()
	return nil
}

func (s *MemoryStore) DeleteNotification(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.notifications[id]; !ok {
		return ErrNotFound
	}
	delete(s.notifications, id)
	return nil
}
