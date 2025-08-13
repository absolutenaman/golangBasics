package models

type Vehicle interface {
	MoveTo(lat, lon float64)
	ReportStatus() Status
}
type FleetManager struct {
	vehicle []Vehicle
}

func (fm *FleetManager) DispatchAll(lat, lon float64) {
	for _, v := range fm.vehicle {
		v.MoveTo(lat, lon)
	}
}
