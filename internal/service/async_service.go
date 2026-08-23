package service

import (
	"context"

	"notification/internal/delivery"
)

func (s *Service) StartAsyncDispatch(_ context.Context, message delivery.Message) {
	s.asyncRunner.Start(context.Background(), s.transport, message)
}

func (s *Service) ShutdownAsync(ctx context.Context) error {
	return s.asyncRunner.Shutdown(ctx)
}
