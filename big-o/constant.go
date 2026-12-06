package main

import "fmt"

func getName(i int, nameList [3]string) string {
	if i >= len(nameList) || i <= -1 {
		return "Out of Index"
	}

	if nameList[i] != "" {
		return nameList[i]
	}
	return "None"
}

func main() {
	names := [3]string{
		"Muhammad",
		"Yusuf",
		"Aulia",
	}

	fmt.Println(getName(-1, names))
}