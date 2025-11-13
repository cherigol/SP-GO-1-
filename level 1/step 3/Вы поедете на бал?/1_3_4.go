package main

import "fmt"

func main() {
	for {
		var input string
		fmt.Scan(&input)
		if input == "да" || input == "нет" || input == "белый" || input == "чёрный" {
			fmt.Print("Поражение")
			break
		} else {
			fmt.Println("Игра продолжается")
		}

	}
}
