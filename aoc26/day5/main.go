package main

import (
	"fmt"
	"os"
)

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("Task 1:", task1(string(input)))
	fmt.Println("Task 2:", task2(string(input)))
}
