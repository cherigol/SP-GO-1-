package main

import (
	"fmt"
	"strings"
)

func CheckLetters(text string) string {
	if strings.ContainsAny(text, "е") {
		count := strings.Count(text, "е")
		return fmt.Sprintf("Количество возможных ошибок: %d, перепроверьте текст", count)
	}
	return "Текст готов к публикации!"

}
