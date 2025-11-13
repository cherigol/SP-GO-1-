package main

import "fmt"

func main() {
	var str string
	var numb int
	_, err := fmt.Scan(&str, &numb)
	if err != nil {
		numb = 0
	} else if str == "-" {
		numb = -numb
	}

	switch {
	case numb > 20:
		fmt.Println("Стоит надеть майку и шорты")
	case numb >= 10:
		fmt.Println("Стоит надеть штаны и кофту")
	case numb >= -5:
		fmt.Println("Стоит надеть куртку")
	default:
		fmt.Println("Стоит надеть зимнюю куртку")
	}
}
