package main

func ThirdElementInArray(array [6]int) int {
	var res int
	for i := 0; i < len(array); i++ {
		if i == 2 {
			res = array[i]
		}
	}
	return res
}
