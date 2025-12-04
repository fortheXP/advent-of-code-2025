package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println(err)
	}
	input := string(data)
	nums := strings.Split(input, "\n")
	current := 50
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
			for i := 0; i < num; i++ {
				current -= 1
				if current == 0 {
					ans++
				}
				if current < 0 {
					current += 100
				}
			}
		} else {
			for i := 0; i < num; i++ {
				current += 1
				if current >= 100 {
					current -= 100
				}
				if current == 0 {
					ans++
				}
			}
		}

	}
	fmt.Println(ans)

}
