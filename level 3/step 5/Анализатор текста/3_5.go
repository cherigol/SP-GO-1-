package main

import (
	"fmt"
	"sort"
	"strings"
)

func AnalyzeText(text string) {
	replacer := strings.NewReplacer(".", " ", "!", " ", "?", " ", ",", " ")
	replace := replacer.Replace(text)
	words := strings.Fields(replace)
	fmt.Println("Количество слов:", len(words))
	m := make(map[string]int)
	for _, word := range words {
		normWord := strings.ToLower(word)
		m[normWord]++

	}
	fmt.Println("Количество уникальных слов:", len(m))
	var count int
	var res string

	first := true
	for word := range m {
		if first {
			count = m[word]
			first = false
		}
		if m[word] > count {
			count = m[word]
			res = word
		}
	}
	fmt.Printf("Самое часто встречающееся слово: \"%s\" (встречается %d раз)\n", res, count)
	top := getTopWords(m, 5)
	fmt.Println("Топ-5 самых часто встречающихся слов:")
	for i := 0; i < len(top); i++ {
		fmt.Printf("\"%s\": %d раз\n", top[i], m[top[i]])
	}
}
func getTopWords(wordMap map[string]int, n int) []string {
	words := make([]string, 0, len(wordMap))

	for word := range wordMap {
		words = append(words, word)
	}

	sort.Slice(words, func(i, j int) bool {
		return wordMap[words[i]] > wordMap[words[j]]
	})
	return words[:n]
}

func main() {
	AnalyzeText("one two two three three three four four four four five five five five five")
	AnalyzeText("Go очень очень очень ОЧЕНЬ ОчЕнь очень оЧЕНь классный классный! go просто, ну просто классный. GO Классный!")
	AnalyzeText("Я так люблю море. Я на море. Я так люблю. Море! Я море!!! ЛЮБЛЮ МОРЕ")
}
