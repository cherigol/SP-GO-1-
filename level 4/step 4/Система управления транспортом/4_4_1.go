package main

import "reflect"

type Vehicle interface {
	CalculateTravelTime(distance float64) float64
}

type Car struct {
	Type     string
	Speed    float64
	FuelType string
}

func (c *Car) CalculateTravelTime(distance float64) float64 {
	time := distance / c.Speed
	return time
}

type Motorcycle struct {
	Type     string
	Speed    float64
	FuelType string
}

func (m *Motorcycle) CalculateTravelTime(distance float64) float64 {
	time := distance / m.Speed
	return time
}

func EstimateTravelTime(vehicles []Vehicle, distance float64) map[string]float64 {
	res := make(map[string]float64)
	for _, vehicle := range vehicles {
		vehicleType := reflect.TypeOf(vehicle).String()
		travelTime := vehicle.CalculateTravelTime(distance)
		res[vehicleType] = travelTime
	}
	return res
}
