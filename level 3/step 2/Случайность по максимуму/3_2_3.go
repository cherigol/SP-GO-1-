package main

func FindMaxMinInArray(array [10]int) (int, int) {
	max := array[0]
	min := array[0]
	for i := 0; i < len(array); i++ {
		if array[i] < min {
			min = array[i]
		}
		if array[i] > max {
			max = array[i]
		}
	}
	return max, min
}
