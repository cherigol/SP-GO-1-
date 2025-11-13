package main

import (
	"unicode"
	"unicode/utf8"
)

func CheckOnlyASCII(s string) bool {
	length := utf8.RuneCountInString(s)
	count := 0
	for i := 0; i < length; i++ {
		if []rune(s)[i] <= unicode.MaxASCII {
			count++
		}
	}
	if length == count {
		return true
	}
	return false
}
