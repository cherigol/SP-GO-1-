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

func hasLowerCase(password string) bool {
	for _, s := range password {
		if unicode.IsLower(s) {
			return true
		}
	}
	return false

}

func ratePassword(password string) string {
	if hasMinimumLength(password, 8) == true && hasUpper(password) == true && hasLowerCase(password) == true {
		return "Сложный пароль"
	} else if (hasMinimumLength(password, 8) == true && hasUpper(password) == true && hasLowerCase(password) == false) || (hasMinimumLength(password, 8) == true && hasUpper(password) == false && hasLowerCase(password) == true) || (hasMinimumLength(password, 8) == false && hasUpper(password) == true && hasLowerCase(password) == true) {
		return "Средний пароль"
	} else if (hasMinimumLength(password, 8) == true && hasUpper(password) == false && hasLowerCase(password) == false) || (hasMinimumLength(password, 8) == false && hasUpper(password) == false && hasLowerCase(password) == true) || (hasMinimumLength(password, 8) == false && hasUpper(password) == true && hasLowerCase(password) == false) {
		return "Слабый пароль"
	}
	return "Пароль недостаточно безопасен, придумайте новый"
}
