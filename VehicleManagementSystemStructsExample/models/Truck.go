package models

type Truck struct {
	BaseVehicle BaseVehicle
}

func (t Truck) MoveTo(lat, lon float64) {
	t.BaseVehicle.Location[0] = lat
	t.BaseVehicle.Location[1] = lon
}
func (t Truck) ReportStatus() Status {
	return t.BaseVehicle.Status
}
