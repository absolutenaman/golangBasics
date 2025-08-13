package models

type Drone struct {
	BaseVehicle BaseVehicle
}

func (d Drone) MoveTo(lat, lon float64) {
	d.BaseVehicle.Location[0] = lat
	d.BaseVehicle.Location[1] = lon
}
func (d Drone) ReportStatus() Status {
	return d.BaseVehicle.Status
}
