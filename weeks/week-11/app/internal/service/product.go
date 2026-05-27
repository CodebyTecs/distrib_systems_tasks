package service

import (
	"context"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-11/app/internal/domain"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-11/app/internal/repository"
)

type ShipmentsService interface {
	GetShipments(ctx context.Context) ([]*domain.Shipment, error)
	AddShipment(ctx context.Context, shipment *domain.Shipment) (*domain.Shipment, error)
	GetShipmentByID(ctx context.Context, id string) (*domain.Shipment, error)
	UpdateShipmentByID(ctx context.Context, id string, shipment *domain.Shipment) (*domain.Shipment, error)
	DeleteShipmentByID(ctx context.Context, id string) error
}
type shipmentService struct {
	shipmentRepo repository.ShipmentRepository
}

func NewShipmentService(shipmentRepo repository.ShipmentRepository) ShipmentsService {
	return &shipmentService{
		shipmentRepo: shipmentRepo,
	}
}

func (s *shipmentService) GetShipments(ctx context.Context) ([]*domain.Shipment, error) {
	products, err := s.shipmentRepo.GetShipments(ctx)
	if err != nil {
		return nil, err
	}

	return products, nil
}

func (s *shipmentService) AddShipment(ctx context.Context, shipment *domain.Shipment) (*domain.Shipment, error) {
	_, err := s.shipmentRepo.GetByName(ctx, shipment.Name)
	if err == nil {
		return nil, domain.ErrProductExists
	}

	err = s.shipmentRepo.Create(ctx, shipment)
	if err != nil {
		return nil, err
	}

	return shipment, nil
}

func (s *shipmentService) GetShipmentByID(ctx context.Context, id string) (*domain.Shipment, error) {
	shipment, err := s.shipmentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return shipment, nil
}

func (s *shipmentService) UpdateShipmentByID(ctx context.Context, id string, shipment *domain.Shipment) (*domain.Shipment, error) {
	_, err := s.shipmentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	shipment, err = s.shipmentRepo.Update(ctx, id, shipment)
	if err != nil {
		return nil, err
	}

	return shipment, nil
}

func (s *shipmentService) DeleteShipmentByID(ctx context.Context, id string) error {
	_, err := s.shipmentRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	err = s.shipmentRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
