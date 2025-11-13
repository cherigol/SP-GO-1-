package main

import (
	"fmt"
)

func main() {
	var input int
	fmt.Scan(&input)
	if input == 0 {
		fmt.Print("Число 0")
		return
	} else if input < 10 && input > -10 {
		fmt.Print("Число однозначное")
		return
	} else if input%2 == 0 {
		fmt.Print("Число чётное")
		return
	} else if input > 0 {
		fmt.Print("Число положительное")
		return
	}
	fmt.Print("Число красивое")
}
