package main

import "fmt"

func main() {
	var input string
	fmt.Scan(&input)
	word := ""
	for _, letter := range input {
		if letter != 'а' && letter != 'о' {
			word += string(letter)
		}
	}
	fmt.Print(word)
}
