package test

import (
	"fmt"
	"slices"
	"testing"
)

func TestRemoveDuplicatesFromSortedArray(t *testing.T) {
	case1 := RemoveDuplicatesFromSortedArray([]int{0,0,1,1,1,2,2,3,3,4})
	case2 := RemoveDuplicatesFromSortedArray([]int{1,1,2})

	fmt.Println(case1)
	fmt.Println(case2)

	rescase1 := 5
	rescase2 := 2

	if case1 != rescase1 || case2 != rescase2 {
		t.Error("Still got problem with the function")
	}
}

func RemoveDuplicatesFromSortedArray(nums []int) int {
	return len(slices.Compact(nums))
}