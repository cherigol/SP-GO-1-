package main

import "fmt"

func main() {
	var number1, number2 int
	fmt.Scan(&number1, &number2)
	if number1 > number2 {
		fmt.Println("Первое число больше второго")
	} else if number1 < number2 {
		fmt.Println("Второе число больше первого")
	} else {
		fmt.Println("Числа равны")
	}
}
