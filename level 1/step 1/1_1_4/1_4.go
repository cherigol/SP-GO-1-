package main

import (
	"fmt"
	"math"
)

func main() {
	var input float64
	fmt.Scan(&input)
	if input >= 0 {
		res := math.Sqrt(input)
		fmt.Printf("%.3f", res)
	} else {
		fmt.Printf("-1")
	}

}
