package main

import "fmt"

func main() {
	var n int
	fmt.Scanln(&n)
	var sale int
	fmt.Scanln(&sale)
	var total float64
	for i := 0; i < n; i++ {
		var price float64
		fmt.Scan(&price)
		total += price
	}
	res := total - (total * (float64(sale) / 100))
	if res == float64(int(res)) {
		fmt.Printf("%.0f", res)
	} else {
		fmt.Printf("%.3f", res)
	}
}
