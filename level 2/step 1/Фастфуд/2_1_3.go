package main

import "fmt"

func BuyFries(size string) {
	var price int
	switch size {
	case "S":
		price = 49
	case "M":
		price = 89
	case "L":
		price = 99
	default:
		fmt.Print("Некорректный размер\n")
		return
	}
	printPrice(price, "Картошка фри")

}
func BuyCola(size string) {
	var price int
	switch size {
	case "S":
		price = 99
	case "M":
		price = 119
	case "L":
		price = 139
	default:
		fmt.Print("Некорректный размер\n")
		return
	}
	printPrice(price, "Кола")

}

func printPrice(price int, prod string) {
	fmt.Printf("%s будет стоить %d рублей\n", prod, price)
}
