package domain

import "errors"

var (
	ErrShipmentExists   = errors.New("shipment already exists")
	ErrShipmentNotFound = errors.New("shipment not found")
	ErrNotReserved      = errors.New("not reserved")
	ErrPaymentFailed    = errors.New("payment failed")
)
