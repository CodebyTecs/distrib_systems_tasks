package service

import (
	"context"
	"time"

	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/domain"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/repository"
	"github.com/CodebyTecs/distrib_systems_tasks/weeks/week-04/app/internal/saga"
)

type ShipmentsService interface {
	GetShipments(ctx context.Context) ([]*domain.Shipment, error)
	AddShipment(ctx context.Context, shipment *domain.Shipment) (*domain.Shipment, error)
	GetShipmentByID(ctx context.Context, id string) (*domain.Shipment, error)
	UpdateShipmentByID(ctx context.Context, id string, shipment *domain.Shipment) (*domain.Shipment, error)
	DeleteShipmentByID(ctx context.Context, id string) error
	ProcessShipment(ctx context.Context, id string) (*domain.Shipment, error)
}

type ReservationManager interface {
	Reserve(ctx context.Context, shipmentID string) error
	Cancel(ctx context.Context, shipmentID string) error
}

type PaymentProcessor interface {
	Pay(ctx context.Context, shipmentID string) error
}
type shipmentService struct {
	shipmentRepo repository.ShipmentRepository
	reservation  ReservationManager
	payment      PaymentProcessor
}

func NewShipmentService(shipmentRepo repository.ShipmentRepository, reservation ReservationManager, payment PaymentProcessor) ShipmentsService {
	return &shipmentService{
		shipmentRepo: shipmentRepo,
		reservation:  reservation,
		payment:      payment,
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
		return nil, domain.ErrShipmentExists
	}

	shipment.Status = domain.ShipmentStatusNew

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

func (s *shipmentService) ProcessShipment(ctx context.Context, id string) (*domain.Shipment, error) {
	sh, err := s.shipmentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if sh.Status != domain.ShipmentStatusNew {
		return sh, nil
	}

	run := saga.New(
		saga.Step{
			Name: "reserve",
			Action: func(ctx context.Context) error {
				return s.reservation.Reserve(ctx, id)
			},
			Compensate: func(ctx context.Context) error {
				return saga.RetryForever(ctx, 200*time.Millisecond, func(ctx context.Context) error {
					return s.reservation.Cancel(ctx, id)
				})
			},
		},
		saga.Step{
			Name: "pay",
			Action: func(ctx context.Context) error {
				if err := s.payment.Pay(ctx, id); err != nil {
					return err
				}
				_, err := s.shipmentRepo.UpdateStatus(ctx, id, domain.ShipmentStatusPaid)
				return err
			},
			Compensate: func(ctx context.Context) error {
				_, err := s.shipmentRepo.UpdateStatus(ctx, id, domain.ShipmentStatusCancelled)
				return err
			},
		},
		saga.Step{
			Name: "done",
			Action: func(ctx context.Context) error {
				_, err := s.shipmentRepo.UpdateStatus(ctx, id, domain.ShipmentStatusDone)
				return err
			},
			Compensate: nil,
		},
	)

	if err := run.Run(ctx); err != nil {
		cur, gerr := s.shipmentRepo.GetByID(ctx, id)
		if gerr != nil {
			return nil, err
		}
		return cur, err
	}

	return s.shipmentRepo.GetByID(ctx, id)
}
