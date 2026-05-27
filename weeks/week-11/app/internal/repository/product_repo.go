package repository

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-11/app/internal/domain"
	"github.com/redis/go-redis/v9"
)

type ShipmentRepository interface {
	GetShipments(ctx context.Context) ([]*domain.Shipment, error)
	GetByID(ctx context.Context, id string) (*domain.Shipment, error)
	GetByName(ctx context.Context, name string) (*domain.Shipment, error)
	Create(ctx context.Context, shipment *domain.Shipment) error
	Update(ctx context.Context, id string, shipment *domain.Shipment) (*domain.Shipment, error)
	Delete(ctx context.Context, id string) error
}

type shipmentRepository struct {
	rdb       *redis.Client
	dataKey   string
	nextIDKey string
}

func NewShipmentRepository(rdb *redis.Client) ShipmentRepository {
	return &shipmentRepository{
		rdb:       rdb,
		dataKey:   "shipments",
		nextIDKey: "shipments:next_id",
	}
}

func (r *shipmentRepository) GetShipments(ctx context.Context) ([]*domain.Shipment, error) {
	raw, err := r.rdb.HGetAll(ctx, r.dataKey).Result()
	if err != nil {
		return nil, err
	}

	shipments := make([]*domain.Shipment, 0, len(raw))
	for _, payload := range raw {
		var shipment domain.Shipment
		if err := json.Unmarshal([]byte(payload), &shipment); err != nil {
			return nil, err
		}
		shipments = append(shipments, &shipment)
	}

	return shipments, nil
}

func (r *shipmentRepository) GetByID(ctx context.Context, id string) (*domain.Shipment, error) {
	payload, err := r.rdb.HGet(ctx, r.dataKey, id).Result()
	if err == redis.Nil {
		return nil, domain.ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}

	var shipment domain.Shipment
	if err := json.Unmarshal([]byte(payload), &shipment); err != nil {
		return nil, err
	}

	return &shipment, nil
}

func (r *shipmentRepository) GetByName(ctx context.Context, name string) (*domain.Shipment, error) {
	shipments, err := r.GetShipments(ctx)
	if err != nil {
		return nil, err
	}

	for _, p := range shipments {
		if p != nil && p.Name == name {
			return p, nil
		}
	}

	return nil, domain.ErrProductNotFound
}

func (r *shipmentRepository) Create(ctx context.Context, shipment *domain.Shipment) error {
	idSeq, err := r.rdb.Incr(ctx, r.nextIDKey).Result()
	if err != nil {
		return err
	}
	id := strconv.FormatInt(idSeq, 10)

	payload, err := json.Marshal(shipment)
	if err != nil {
		return err
	}

	return r.rdb.HSet(ctx, r.dataKey, id, payload).Err()
}

func (r *shipmentRepository) Update(ctx context.Context, id string, shipment *domain.Shipment) (*domain.Shipment, error) {
	payload, err := json.Marshal(shipment)
	if err != nil {
		return nil, err
	}

	if err := r.rdb.HSet(ctx, r.dataKey, id, payload).Err(); err != nil {
		return nil, err
	}

	return shipment, nil
}

func (r *shipmentRepository) Delete(ctx context.Context, id string) error {
	return r.rdb.HDel(ctx, r.dataKey, id).Err()
}
