package main

func SwapKeysAndValues(m map[string]string) map[string]string {
	num := make(map[string]string)
	for key, value := range m {
		num[value] = key
	}
	return num
}
