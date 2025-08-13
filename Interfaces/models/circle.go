package models

type Circle struct {
	Radius float64 `json:"radius"`
}

func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}
