package main

func CountingSort(contacts []string) map[string]int {
	m := make(map[string]int)
	for _, contact := range contacts {
		m[contact]++
	}
	return m
}
