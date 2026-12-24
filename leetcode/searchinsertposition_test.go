package test

import (
	"testing"
)

func TestSearchInsertElement(t *testing.T) {
	SearchInsertElement([]int{1,3,5,6}, 7)
}	

func SearchInsertElement(nums []int, target int) int {
	f := 0
	b := len(nums) - 1

	for b >= f {
		mid := f + ((b - f) / 2)

		if(nums[mid] == target) {
			return mid
		}

		if(nums[mid] > target) {
			b = mid - 1
		}

		if(nums[mid] < target) {
			f = mid + 1
		}
	}
	return f
}