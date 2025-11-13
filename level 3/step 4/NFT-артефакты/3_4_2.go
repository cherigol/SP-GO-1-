package main

func SumOfValuesInMap(m map[int]int) int {
	var sum int
	for _, num := range m {
		sum += num
	}
	return sum
}
