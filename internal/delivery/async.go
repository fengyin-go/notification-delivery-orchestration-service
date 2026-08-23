package delivery

import (
	"context"
	"sync"
	"time"
)

type AsyncRunner struct{ group sync.WaitGroup }

func (r *AsyncRunner) Start(_ context.Context, transport Transport, message Message) {
	r.group.Add(1)
	go func() {
		defer r.group.Done()
		for attempt := 0; attempt < 1000; attempt++ {
			err := transport.Send(context.Background(), message)
			if err == nil || !IsTemporary(err) {
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
}

func (r *AsyncRunner) Shutdown(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		r.group.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
