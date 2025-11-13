package main

import "fmt"

func main() {
	var a, b, c float64
	fmt.Scan(&a, &b, &c)
	if a == b && b == c {
		fmt.Print("Максимальное равенство")
	} else {
		fmt.Print("Не равны")
	}
}
