package main

import (
	"fmt"
	"math"
	"time"
)

func main() {
	var date string
	fmt.Scanln(&date)
	layout := "02.01.2006"
	t, _ := time.Parse(layout, date)
	newDate := t.AddDate(0, 0, 15)
	form := newDate.Format("02.01.2006")
	var name string
	fmt.Scanln(&name)
	var surname string
	fmt.Scanln(&surname)
	var patronomyc string
	fmt.Scanln(&patronomyc)
	var a float64
	fmt.Scanln(&a)
	var b float64
	fmt.Scanln(&b)
	var c float64
	fmt.Scanln(&c)
	total := a + b + c
	rub := int(total)
	kop := int(math.Round((total - float64(rub)) * 100))
	fmt.Printf("Уважаемый, %s %s %s, доводим до вашего сведения, что бухгалтерия сформировала документы по факту выполненной вами работы.\nДата подписания договора: %s. Просим вас подойти в офис в любое удобное для вас время в этот день.\nОбщая сумма выплат составит %d руб. %d коп.\n\nС уважением,\nГл. бух. Иванов А.Е.",
		surname, name, patronomyc, form, rub, kop)
}
