package domain

import "fmt"

type ShipmentStatus string

const (
	ShipmentStatusNew       ShipmentStatus = "NEW"
	ShipmentStatusPaid      ShipmentStatus = "PAID"
	ShipmentStatusDone      ShipmentStatus = "DONE"
	ShipmentStatusCancelled ShipmentStatus = "CANCELLED"
)

func (s ShipmentStatus) Validate() error {
	switch s {
	case ShipmentStatusNew, ShipmentStatusPaid, ShipmentStatusDone, ShipmentStatusCancelled:
		return nil
	default:
		return fmt.Errorf("invalid shipment status: %s", s)
	}
}
