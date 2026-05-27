package domain

type Shipment struct {
	Name   string         `json:"name"`
	Status ShipmentStatus `json:"status"`
}
