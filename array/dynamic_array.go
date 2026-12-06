package main

import "fmt"

func main() {
	numbers := make([]int, 0, 10)
	numbers = append(numbers, 1)
	numbers = append(numbers, 2)
	numbers = append(numbers, 3)
	numbers = append(numbers, 4)
	numbers = append(numbers, 5)
	numbers = append(numbers, 6)
	numbers = append(numbers, 7)
	numbers = append(numbers, 8)
	numbers = append(numbers, 9)
	numbers = append(numbers, 10)
	another := &numbers
	numbers = append(numbers, 11)
	fmt.Println(numbers[10])
	fmt.Println(cap(numbers))
	fmt.Println(another)
	fmt.Println(cap(*another))
}