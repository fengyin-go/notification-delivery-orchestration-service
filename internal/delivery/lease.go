package delivery

import (
	"errors"
	"sync"
)

var ErrLeaseExhausted = errors.New("delivery lease pool exhausted")

type LeasePool struct {
	mu     sync.Mutex
	limit  int
	active int
}

func NewLeasePool(limit int) *LeasePool { return &LeasePool{limit: limit} }

func (p *LeasePool) Acquire() (*Lease, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.active++
	if p.active > p.limit {
		return nil, ErrLeaseExhausted
	}
	return &Lease{pool: p}, nil
}

func (p *LeasePool) Active() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.active
}

type Lease struct {
	pool *LeasePool
	once sync.Once
}

func (l *Lease) Release() {
	l.once.Do(func() {
		l.pool.mu.Lock()
		l.pool.active--
		l.pool.mu.Unlock()
	})
}
