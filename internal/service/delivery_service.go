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
		// 投递一旦生成即与调用方数据脱钩：payload 与 metadata 各自留一份
		// 独立快照，调用方后续改动 buffer/map 不应再回流到投递记录、响应或下游消息。
		Payload:   clonePayload(input.Payload),
		Metadata:  cloneMetadata(input.Metadata),
		Status:    model.DeliveryQueued,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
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
			Payload:    record.Payload,
			Metadata:   record.Metadata,
		})
		if err == nil {
			return s.finishDelivery(record, model.DeliveryDelivered, attempt, nil)
		}
		if !delivery.IsTemporary(err) || attempt == s.maxRetry() {
			return s.finishDelivery(record, model.DeliveryFailed, attempt, err)
		}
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

// clonePayload 返回一份与原切片底层数组互不影响的字节快照。
func clonePayload(b []byte) []byte {
	if b == nil {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

// cloneMetadata 返回一份与原 map 互不影响的映射快照。
func cloneMetadata(values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	out := make(map[string]string, len(values))
	for k, v := range values {
		out[k] = v
	}
	return out
}
