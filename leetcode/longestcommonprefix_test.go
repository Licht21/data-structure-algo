package test

import (
	"fmt"
	"sort"
	"testing"
)

func TestLongestCommonPrefix(t *testing.T) {
	case1 := longestCommonPrefix([]string{"flower", "flow", "flight"})
	case2 := longestCommonPrefix([]string{"dog", "racecar", "car"})
	case3 := longestCommonPrefix([]string{"cir", "car"})

	fmt.Println(case1)
	fmt.Println(case2)
	fmt.Println(case3)

	rescase1 := "fl"
	rescase2 := ""
	rescase3 := "c"

	if case1 != rescase1 || case2 != rescase2 || case3 != rescase3 {
		t.Error("Still got problem with the function")
	}
}

func longestCommonPrefix(strs []string) string {
	sort.Strings(strs)
	first := strs[0]
	last := strs[len(strs) - 1]
	i := 0
	for i < len(first) && first[i] == last[i] {
		i++
	}
	return first[:i]
}