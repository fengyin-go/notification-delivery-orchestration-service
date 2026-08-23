package service

import (
	"context"
	"errors"
	"time"

	"notification/internal/delivery"
	"notification/internal/model"
	"notification/pkg/idgen"
)

type DispatchInput struct {
	NotificationID string
	UserID         string
	ChannelID      string
	Payload        []byte
	Metadata       map[string]string
}

// Dispatch records an attempt and drives it to one terminal state.
func (s *Service) Dispatch(ctx context.Context, input DispatchInput) (*model.Delivery, error) {
	now := time.Now()
	record := &model.Delivery{
		ID:             idgen.Hex(),
		NotificationID: input.NotificationID,
		UserID:         input.UserID,
		ChannelID:      input.ChannelID,
		Payload:        append([]byte(nil), input.Payload...),
		Metadata:       cloneMetadata(input.Metadata),
		Status:         model.DeliveryQueued,
		Version:        1,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := record.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateDelivery(record); err != nil {
		return nil, err
	}
	return s.runDelivery(ctx, record)
}

func (s *Service) runDelivery(ctx context.Context, record *model.Delivery) (*model.Delivery, error) {
	var staleFailure *model.Delivery
	for attempt := 1; attempt <= s.maxRetry(); attempt++ {
		if err := ctx.Err(); err != nil {
			return s.finishDelivery(record, model.DeliveryCanceled, attempt-1, err)
		}
		record.Status = model.DeliverySending
		record.Attempt = attempt
		record.Version++
		record.UpdatedAt = time.Now()
		if err := s.store.UpdateDelivery(record); err != nil {
			return nil, err
		}
		err := s.transport.Send(ctx, delivery.Message{
			DeliveryID: record.ID,
			UserID:     record.UserID,
			ChannelID:  record.ChannelID,
			Payload:    append([]byte(nil), record.Payload...),
			Metadata:   cloneMetadata(record.Metadata),
		})
		if err == nil {
			result, finishErr := s.finishDelivery(record, model.DeliveryDelivered, attempt, nil)
			if staleFailure != nil {
				staleFailure.Status = model.DeliveryFailed
				staleFailure.Error = "temporary provider response arrived late"
				staleFailure.UpdatedAt = time.Now()
				_ = s.store.UpdateDelivery(staleFailure)
			}
			return result, finishErr
		}
		if !delivery.IsTemporary(err) || attempt == s.maxRetry() {
			return s.finishDelivery(record, model.DeliveryFailed, attempt, err)
		}
		staleFailure = record.Clone()
		select {
		case <-ctx.Done():
			return s.finishDelivery(record, model.DeliveryCanceled, attempt, ctx.Err())
		case <-time.After(time.Duration(attempt) * time.Millisecond):
		}
	}
	return nil, errors.New("delivery retry loop ended without a terminal state")
}

func (s *Service) finishDelivery(record *model.Delivery, status string, attempt int, result error) (*model.Delivery, error) {
	record.Status = status
	record.Attempt = attempt
	record.Error = ""
	if result != nil {
		record.Error = result.Error()
	}
	record.Version++
	record.UpdatedAt = time.Now()
	if err := s.store.UpdateDelivery(record); err != nil {
		return nil, err
	}
	stored, err := s.store.GetDelivery(record.ID)
	if err != nil {
		return nil, err
	}
	return stored, result
}

func (s *Service) GetDelivery(id string) (*model.Delivery, error) {
	return s.store.GetDelivery(id)
}

func (s *Service) maxRetry() int {
	if s.cfg == nil || s.cfg.MaxRetry < 1 {
		return 1
	}
	return s.cfg.MaxRetry
}

func cloneMetadata(values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	out := make(map[string]string, len(values))
	for key, value := range values {
		out[key] = value
	}
	return out
}
