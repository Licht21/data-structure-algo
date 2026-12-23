package test

import (
	"fmt"
	"testing"
)

func TestRemoveElement(t *testing.T) {
	case1 := removeElement([]int{3,2,2,3},3)
	case2 := removeElement([]int{0,1,2,2,3,0,4,2},2)

	fmt.Println(case1)
	fmt.Println(case2)

	rescase1 := 2
	rescase2 := 5

	if case1 != rescase1 || case2 != rescase2 {
		t.Error("Still got problem with the function")
	}
}

// func removeElement(nums []int, val int) int {
// 	p := 0

// 	for index, num := range nums {
// 		if num == val {
// 			nums[index] = 101
// 			p++
// 		}
// 	}
// 	sort.Ints(nums)
// 	nums = nums[p:]
// 	fmt.Println(p)
// 	fmt.Println(nums)

// 	return len(nums)
// }

func removeElement(nums []int, val int) int {
	p := 0

	for _, num := range nums {
		if num != val {
			nums[p] = num
			p++
		}
	}
	fmt.Println(nums)

	return p
}