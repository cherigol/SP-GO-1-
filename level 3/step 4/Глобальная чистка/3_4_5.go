package main

import "unicode/utf8"

func DeleteLongKeys(m map[string]int) map[string]int {
	res := make(map[string]int)
	for key, value := range m {
		count := utf8.RuneCountInString(key)
		if count >= 6 {
			res[key] = value
		}
	}
	return res
}
