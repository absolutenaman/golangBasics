package models

type Status string

const (
	Idle        Status = "Idle"
	InTransit   Status = "InTransit"
	Maintenance Status = "Maintenance"
)

type BaseVehicle struct {
	ID       string
	Location [2]float64
	Status   Status
}
