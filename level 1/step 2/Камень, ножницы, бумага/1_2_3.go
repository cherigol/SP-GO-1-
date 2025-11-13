package main

import "fmt"

func main() {
	var str1, str2 string
	fmt.Scan(&str1, &str2)
	if (str1 == "камень" && str2 == "камень") || (str1 == "ножницы" && str2 == "ножницы") || (str1 == "бумага" && str2 == "бумага") {
		fmt.Print("Ничья")
	} else if (str1 == "камень" && str2 == "ножницы") || (str1 == "ножницы" && str2 == "бумага") || (str1 == "бумага" && str2 == "камень") {
		fmt.Print("Первый игрок победил")
	} else if (str1 == "камень" && str2 == "бумага") || (str1 == "бумага" && str2 == "ножницы") || (str1 == "ножницы" && str2 == "камень") {
		fmt.Print("Второй игрок победил")
	}

}
