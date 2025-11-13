package main

import(
	"fmt"
	"time"
)

func main(){
	var future string
	fmt.Scanln(&future)
	var current string
	fmt.Scanln(&current)
	form:="2006-01-02"
	t1, _:=time.Parse(form, future)
	t2, _:=time.Parse(form,current)
	year1:=t1.Year()
	year2:=t2.Year()
	res:= year1-year2
	fmt.Println(fmt.Sprintf("%d year ago",res),)

}