package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	queue := [5]string{"-", "-", "-", "-", "-"}
	count := 0
	reader := bufio.NewReader(os.Stdin)
	for {
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		if input == "очередь" {
			for i := 0; i < 5; i++ {
				fmt.Printf("%d. %s\n", i+1, queue[i])
			}
			continue
		}
		if input == "количество" {
			fmt.Printf("Осталось свободных мест: %d\n", 5-count)
			fmt.Printf("Всего человек в очереди: %d\n", count)
			continue
		}
		if input == "конец" {
			for i := 0; i < 5; i++ {
				fmt.Printf("%d. %s\n", i+1, queue[i])
			}
			break
		}
		str := strings.Fields(input)
		if len(str) != 2 {
			fmt.Printf("Запись на место номер %s невозможна: некорректный ввод\n", input)
			continue
		}
		name := str[0]
		placeStr := str[1]
		place, err := strconv.Atoi(placeStr)
		if err != nil || place < 1 || place > 5 {
			fmt.Printf("Запись на место номер %d невозможна: некорректный ввод\n", place)
			continue
		}

		if count >= 5 {
			fmt.Printf("Запись на место номер %d невозможна: очередь переполнена\n", place)
			continue
		}
		if queue[place-1] != "-" {
			fmt.Printf("Запись на место номер %d невозможна: место уже занято\n", place)
			continue
		}
		count++
		queue[place-1] = name

	}
}
