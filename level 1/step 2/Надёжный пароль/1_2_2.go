package main

import "fmt"

func main() {
	var str1, str2 string
	fmt.Scanln(&str1)
	fmt.Scanln(&str2)
	length1 := len(str1)
	length2 := len(str2)
	if length1 >= 8 && length2 >= 8 {
		fmt.Print("Оба пароля надёжные")
	} else if length1 < 8 && length2 < 8 {
		fmt.Print("Оба пароля ненадёжные")
	} else if length1 >= 8 && length2 < 8 {
		fmt.Print("Только первый пароль надёжный")
	} else if length1 < 8 && length2 >= 8 {
		fmt.Print("Только второй пароль надёжный")
	}

}
