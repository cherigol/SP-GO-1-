package main

import "fmt"

func PrintFlightRow(numberFlight, cityDeparture, cityArrival string, flightTime float64, numberCheckinDesk, gate int, logVar bool) {
	if !logVar {
		fmt.Printf("| %s | %s—%s | %d регистрация продолжается |\n", numberFlight, cityDeparture, cityArrival, numberCheckinDesk)
	} else {
		fmt.Printf("| %s | %s—%s | регистрация закончилась, проходите к гейту: %d | длительность полёта %.1f часа  |\n", numberFlight, cityDeparture, cityArrival, gate, flightTime)
	}
}
