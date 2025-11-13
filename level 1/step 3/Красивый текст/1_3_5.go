package main

import (
	"fmt"
	"strings"
)

func main() {
	var n int
	fmt.Scan(&n)
	var str string
	fmt.Scan(&str)
	count := 0
	str = strings.ToLower(str)
	for i := 0; i < n; i++ {
		var word string
		fmt.Scan(&word)
		if strings.ToLower(word) == str {
			count++
		}

	}
	fmt.Print(count)
}
