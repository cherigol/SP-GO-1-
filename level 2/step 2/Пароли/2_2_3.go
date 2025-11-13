package main

import "unicode"

func hasUpper(password string) bool {
	for _, s := range password {
		if unicode.IsUpper(s) {
			return true
		}
	}
	return false
}

func hasMinimumLength(password string, length int) bool {
	if len(password) >= length {
		return true
	} else {
		return false
	}

}

func checkPassword(password string) bool {
	if hasUpper(password) == true && hasMinimumLength(password, 8) == true {
		return true
	} else {
		return false
	}

}
