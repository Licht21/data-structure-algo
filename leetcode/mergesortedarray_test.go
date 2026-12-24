package test

import (
	"testing"
)

func TestMergedSortedArray(t *testing.T) {
	mergedSortedArray([]int{1,2,3,0,0,0},3, []int{2,5,6}, 3)
}	

// func mergedSortedArray(nums1 []int, m int, nums2 []int, n int) {
// 	if n == 0 {
// 		return
// 	} else if m == 0 {
// 		m = n
// 		return
// 	}
// 	nums1 = nums1[:n]
// 	nums1 = append(nums1,nums2...)
// 	fmt.Println(nums1)
// 	mergeSort(&nums1)
// }

// func mergeSort(nums *[]int) {
// 	res := []int{}
// 	mid := len(*nums) / 2
// 	left := (*nums)[:mid]
// 	right := (*nums)[mid:]

// 	i := 0 
// 	j := 0
	
// 	for i < len(left) && j < len(right) {
// 		if left[i] <= right[j] {
// 			res = append(res, left[i])
// 			i++
// 		} else {
// 			res = append(res, right[j])
// 			j++
// 		}
// 	}

// 	res = append(res, left[i:]...)
// 	res = append(res, right[j:]...)

// 	*nums = res
	
// 	fmt.Println(nums)
// }

func mergedSortedArray(nums1 []int, m int, nums2 []int, n int) {
	if n == 0 {
		return
	} else if m == 0 {
		nums1[0] = nums2[0]
		return
	}
	i := n - 1
	j := m - 1
	a := m + n -1

	for i >= 0 {
		
	if j >= 0 && nums2[i] > nums1[j] {
		nums1[a] = nums2[i]
		i--
	} else if j >= 0 {
        nums1[a] = nums1[j]
        j--
    } else {
		nums1[a] = nums2[i]
		i--
	}
    a--
	}
}