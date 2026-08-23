package service

import (
	"context"

	"notification/internal/delivery"
	"notification/internal/model"
)

func (s *Service) DispatchLeasedBatch(ctx context.Context, pool *delivery.LeasePool, messages []delivery.Message) (model.BatchReport, error) {
	report := model.BatchReport{}
	for _, message := range messages {
		lease, err := pool.Acquire()
		if err != nil {
			report.AddFailure()
			return report, err
		}
		defer lease.Release()
		if err := s.transport.Send(ctx, message); err != nil {
			report.AddFailure()
			return report, err
		}
		report.AddSuccess()
	}
	return report, nil
}
