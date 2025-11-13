package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func CountLengthAndBytes(first, second string) string {
	words := []string{first, second}
	joined := strings.Join(words, "")
	length := utf8.RuneCountInString(joined)
	bytes := len(joined)
	res := fmt.Sprintf("Объединённая строка: %s. Количество байт: %d. Количество символов: %d.", joined, bytes, length)
	return res
}
