package main

import "fmt"

func main() {
	var rub, kop, price int
	fmt.Scan(&rub, &kop, &price)
	if res := rub + kop/100; res >= price {
		fmt.Print("Сегодня будет вкусный кофе!")
		return
	}
	fmt.Print("Стоит подкопить")
}
