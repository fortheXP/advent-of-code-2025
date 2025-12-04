package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	data, err := os.ReadFile("test_input.txt")
	if err != nil {
		fmt.Println(err)
	}
	input := string(data)
	nums := strings.Split(input, "\n")
	current := 50
	maximum := 99
	ans := 0

	for _, i := range nums {
		if len(i) == 0 {
			continue
		}
		direction := i[:1]
		num, err := strconv.Atoi(i[1:])
		if err != nil {
			panic(err)
		}
		if direction == "L" {
			current -= num
		} else {
			current += num
		}
		for current < 0 {
			current += 100
		}
		for current > maximum {
			current -= 100
		}
		if current == 0 {
			ans++
		}

	}
	fmt.Println(ans)

}
