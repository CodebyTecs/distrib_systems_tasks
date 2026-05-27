package payment

import (
	"context"
	"sync"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/domain"
)

type Processor interface {
	Pay(ctx context.Context, shipmentID string) error
}

type processor struct {
	mu       sync.Mutex
	failNext bool
}

func NewProcessor() Processor {
	return &processor{}
}

func (p *processor) FailNext() {
	p.mu.Lock()
	p.failNext = true
	p.mu.Unlock()
}

func (p *processor) Pay(ctx context.Context, shipmentID string) error {
	p.mu.Lock()
	if p.failNext {
		p.failNext = false
		p.mu.Unlock()
		return domain.ErrPaymentFailed
	}
	p.mu.Unlock()

	return nil
}
