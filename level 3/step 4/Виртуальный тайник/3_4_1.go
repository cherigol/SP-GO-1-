package main

func FindMaxKey(m map[int]int) int {
	var res int
	first := true
	for key := range m {
		if first {
			res = key
			first = false
		}
		if key > res {
			res = key
		}
	}
	return res
}
