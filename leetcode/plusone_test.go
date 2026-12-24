package test

import (
	"fmt"
	"testing"
)

func TestPlusOne(t *testing.T) {
	plusOne([]int{1,2,3})
	case3 := plusOne([]int{9,9,9,9})
	fmt.Println(case3)
}

func plusOne(digits []int) []int {
	// temp := 0

	for i := len(digits) - 1; i >= 0; i-- {
		fmt.Println(i)
		fmt.Println(digits[i]+1)
		if digits[i]+1 != 10 {
			digits[i] = digits[i] + 1
			return digits
		}
		if i == 0 {
			digits[i] = 0
			digits = append([]int{1}, digits...)
			return digits
		}
		digits[i] = 0
	}
	return digits
}