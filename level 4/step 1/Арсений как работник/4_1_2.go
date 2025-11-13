package main

import "fmt"

type Employee struct {
	name     string
	position string
	salary   float64
	bonus    float64
}

func (s Employee) CalculateTotalSalary() {
	total := s.salary + s.bonus
	fmt.Printf("Employee: %s\nPosition: %s\nTotal Salary: %.2f", s.name, s.position, total)
}
