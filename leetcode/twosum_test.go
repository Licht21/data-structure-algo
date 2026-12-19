package test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"
)

func TestTwoSum(t *testing.T) {
	// case1 := twoSum([]int{2,7,11,15}, 9)
	// case2 := twoSum([]int{3,2,4}, 6)
	// case3 := twoSum([]int{3,3}, 6)

	case1 := anotherApproachTwoSum([]int{2,7,11,15}, 9)
	case2 := anotherApproachTwoSum([]int{3,2,4}, 6)
	case3 := anotherApproachTwoSum([]int{3,3}, 6)

	rescase1 := []int{0,1}
	rescase2 := []int{1,2}
	rescase3 := []int{0,1}

	if !slices.Equal(case1, rescase1) ||
	   !slices.Equal(case2, rescase2) ||
	   !slices.Equal(case3, rescase3) {
		t.Error("Test Case Not Fulfilled")
	   }

	fmt.Println(case1)
	fmt.Println(case2)
	fmt.Println(case3)

}

func twoSum(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := len(nums) - 1; j > i; j-- {
			fmt.Println("i:" + strconv.Itoa(i))
			fmt.Println("j:" + strconv.Itoa(j))
			if nums[i] + nums[j] == target {
				return []int{i,j}
			}
		}
	}
	return []int{}
}

func anotherApproachTwoSum(nums []int, target int) []int {
	numsMap := make(map[int]int)

	for i, num := range nums {
		complement := target - num

		if index, exists := numsMap[num]; exists {
			return []int{index, i}
		}
		numsMap[complement] = i
	}
	return []int{}
}