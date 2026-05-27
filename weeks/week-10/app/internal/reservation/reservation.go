package reservation

import (
	"context"
	"sync"

	"week10/internal/domain"
)

type Manager interface {
	Reserve(ctx context.Context, shipmentID string) error
	Cancel(ctx context.Context, shipmentID string) error
	IsReserved(ctx context.Context, shipmentID string) bool
}

type manager struct {
	mu   sync.Mutex
	data map[string]bool
}

func NewManager() Manager {
	return &manager{
		data: make(map[string]bool),
	}
}

func (m *manager) Reserve(ctx context.Context, shipmentID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[shipmentID] = true
	return nil
}

func (m *manager) Cancel(ctx context.Context, shipmentID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.data[shipmentID] {
		return domain.ErrNotReserved
	}

	delete(m.data, shipmentID)
	return nil
}

func (m *manager) IsReserved(ctx context.Context, shipmentID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.data[shipmentID]
}
