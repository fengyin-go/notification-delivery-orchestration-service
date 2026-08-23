package service

import (
	"context"

	"notification/internal/delivery"
)

type BatchDispatchInput struct {
	NotificationID string
	ChannelID      string
	Recipients     []string
	Payload        []byte
}

func (s *Service) DispatchBatch(_ context.Context, input BatchDispatchInput) (delivery.BatchSummary, error) {
	messages := make([]delivery.Message, 0, len(input.Recipients))
	for _, recipient := range input.Recipients {
		messages = append(messages, delivery.Message{
			DeliveryID: input.NotificationID,
			UserID:     recipient, ChannelID: input.ChannelID,
			Payload: input.Payload,
		})
	}
	return delivery.DispatchBatch(context.Background(), s.transport, messages, 2)
}
