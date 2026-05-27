package repository

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/domain"
)

type ShipmentRepository interface {
	GetShipments(ctx context.Context) ([]*domain.Shipment, error)
	GetByID(ctx context.Context, id string) (*domain.Shipment, error)
	GetByName(ctx context.Context, name string) (*domain.Shipment, error)
	Create(ctx context.Context, shipment *domain.Shipment) error
	Update(ctx context.Context, id string, shipment *domain.Shipment) (*domain.Shipment, error)
	Delete(ctx context.Context, id string) error
	UpdateStatus(ctx context.Context, id string, status domain.ShipmentStatus) (*domain.Shipment, error)
}

type shipmentRepository struct {
	mu        sync.RWMutex
	shipments map[string]*domain.Shipment
	nextID    int64
}

func NewShipmentRepository() ShipmentRepository {
	return &shipmentRepository{
		shipments: make(map[string]*domain.Shipment),
		nextID:    0,
	}
}

func (r *shipmentRepository) GetShipments(ctx context.Context) ([]*domain.Shipment, error) {
	shipments := make([]*domain.Shipment, 0, len(r.shipments))

	for _, shipment := range r.shipments {
		shipments = append(shipments, shipment)
	}

	return shipments, nil
}

func (r *shipmentRepository) GetByID(ctx context.Context, id string) (*domain.Shipment, error) {
	shipments, ok := r.shipments[id]
	if !ok {
		return nil, domain.ErrShipmentNotFound
	}

	return shipments, nil
}

func (r *shipmentRepository) GetByName(ctx context.Context, name string) (*domain.Shipment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, p := range r.shipments {
		if p != nil && p.Name == name {
			return p, nil
		}
	}
	return nil, domain.ErrShipmentNotFound
}

func (r *shipmentRepository) Create(ctx context.Context, shipment *domain.Shipment) error {
	id := strconv.FormatInt(atomic.AddInt64(&r.nextID, 1), 10)

	r.mu.Lock()
	r.shipments[id] = shipment
	r.mu.Unlock()

	return nil
}

func (r *shipmentRepository) Update(ctx context.Context, id string, shipment *domain.Shipment) (*domain.Shipment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.shipments[id] = shipment

	return shipment, nil
}

func (r *shipmentRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.shipments, id)

	return nil
}

func (r *shipmentRepository) UpdateStatus(ctx context.Context, id string, status domain.ShipmentStatus) (*domain.Shipment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	shipment, ok := r.shipments[id]
	if !ok {
		return nil, domain.ErrShipmentNotFound
	}
	shipment.Status = status

	return shipment, nil
}
