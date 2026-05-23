package main

import "fmt"

func main() {
	result := add(5, 3)
	fmt.Println(result)
}

func add(x, y int) int {
		return x + y
	}