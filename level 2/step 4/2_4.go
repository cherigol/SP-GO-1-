package main

import (
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	weekDay = time.Now().Weekday().String()
	Day     = "День"
	Night   = "Ночь"
	err     = errors.New("исправь свой ответ, а лучше ложись поспать")
)

func currentDayOfTheWeek() string {
	switch weekDay {
	case "Monday":
		weekDay = "Понедельник"
	case "Tuesday":
		weekDay = "Вторник"
	case "Wednesday":
		weekDay = "Среда"
	case "Thursday":
		weekDay = "Четверг"
	case "Friday":
		weekDay = "Пятница"
	case "Saturday":
		weekDay = "Суббота"
	case "Sunday":
		weekDay = "Воскресенье"
	}
	return weekDay

}

func dayOrNight() string {
	now := time.Now()
	hour := now.Format("15")
	intHour, err := strconv.Atoi(hour)
	if err != nil {

	}
	if intHour > 9 && intHour < 23 {
		return Day
	}
	return Night
}

func nextFriday() int {
	count := 0
	weekDay := time.Now().Weekday().String()
	switch weekDay {
	case "Monday":
		count = 4
	case "Tuesday":
		count = 3
	case "Wednesday":
		count = 2
	case "Thursday":
		count = 1
	case "Friday":
		count = 0
	case "Saturday":
		count = 7
	case "Sunday":
		count = 6
	}
	return count
}

func CheckCurrentDayOfTheWeek(answer string) bool {
	currentDayOfTheWeek()
	bools := strings.EqualFold(answer, weekDay)
	if bools == true {
		return true
	} else {
		return false
	}
}
func CheckNowDayOrNight(answer string) (bool, error) {
	len := utf8.RuneCountInString(answer)
	day := strings.EqualFold(answer, Day)
	night := strings.EqualFold(answer, Night)
	if len == 4 {
		if day == true {
			return true, nil
		} else if day == false {
			return false, nil
		} else if night == true {
			return true, nil
		} else if night == false {
			return false, nil
		}
	}
	if day == true {
		return true, err
	} else if day == false {
		return false, err
	} else if night == true {
		return true, err
	} else {
		return false, err
	}
}
