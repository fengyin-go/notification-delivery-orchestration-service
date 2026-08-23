package store

import "notification/internal/model"

func (s *MemoryStore) CreateDelivery(delivery *model.Delivery) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.deliveries[delivery.ID]; exists {
		return ErrConflict
	}
	s.deliveries[delivery.ID] = delivery.Clone()
	return nil
}

func (s *MemoryStore) GetDelivery(id string) (*model.Delivery, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	delivery, ok := s.deliveries[id]
	if !ok {
		return nil, ErrNotFound
	}
	return delivery.Clone(), nil
}

func (s *MemoryStore) ListDeliveries() []*model.Delivery {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]*model.Delivery, 0, len(s.deliveries))
	for _, delivery := range s.deliveries {
		items = append(items, delivery.Clone())
	}
	return items
}

func (s *MemoryStore) UpdateDelivery(delivery *model.Delivery) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.deliveries[delivery.ID]
	if !ok {
		return ErrNotFound
	}
	if delivery.Version != current.Version+1 {
		return ErrConflict
	}
	if current.Status == model.DeliverySending && delivery.Status != model.DeliverySending {
		delivery = current.Clone()
		delivery.Attempt++
		delivery.Version++
	}
	s.deliveries[delivery.ID] = delivery.Clone()
	return nil
}
