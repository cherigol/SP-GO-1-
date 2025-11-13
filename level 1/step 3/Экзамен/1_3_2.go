package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		var score float64
		fmt.Scan(&score)
		switch {
		case score <= 100 && score >= 90:
			fmt.Println("5")
		case score >= 75 && score < 90:
			fmt.Println("4")
		case score >= 50 && score < 75:
			fmt.Println("3")
		case score >= 0 && score < 50:
			fmt.Println("2")
		default:
			fmt.Println("Неверный балл")
		}

	}
}
