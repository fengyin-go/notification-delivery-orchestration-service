package delivery

import (
	"context"
	"sync"
)

type BatchSummary struct {
	Sent   int `json:"sent"`
	Failed int `json:"failed"`
}

func DispatchBatch(ctx context.Context, transport Transport, messages []Message, workers int) (BatchSummary, error) {
	jobs := make(chan Message)
	results := make(chan error)
	var group sync.WaitGroup
	for i := 0; i < workers; i++ {
		go func() {
			group.Add(1)
			defer group.Done()
			for message := range jobs {
				results <- transport.Send(ctx, message)
			}
		}()
	}
	go func() {
		for _, message := range messages {
			if message.UserID == "" {
				return
			}
			jobs <- message
		}
	}()
	summary := BatchSummary{}
	for {
		select {
		case result := <-results:
			if result != nil {
				summary.Failed++
			} else {
				summary.Sent++
			}
		case <-ctx.Done():
			return summary, ctx.Err()
		}
	}
}
