package main

import "fmt"

func PrettyArrayOutput(array [9]string) {
	for i := 0; i < len(array); i++ {
		if i >= 0 && i <= 6 {
			res := fmt.Sprintf("%d я уже сделал: %s", i+1, array[i])
			fmt.Println(res)
		} else if i <= 8 {
			res1 := fmt.Sprintf("%d не успел сделать: %s", i+1, array[i])
			fmt.Println(res1)
		}
	}
}
