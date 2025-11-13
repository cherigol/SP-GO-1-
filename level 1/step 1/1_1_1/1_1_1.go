package main

import "fmt"

func main() {
	var input string
	fmt.Scanln(&input)
	if input == "Go" {
		fmt.Println("GO!")
		return
	}
	fmt.Println("Я знаю только Go!")

}
