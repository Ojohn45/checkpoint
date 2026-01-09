package main

import "fmt"

func WeAreUnique(str1, str2 string) int {
	if str1 == "" && str2 == "" {
		return -1
	}

	set1 := make(map[rune]bool)
	set2 := make(map[rune]bool)

	for _, r := range str1 {
		set1[r] = true
	}
	for _, r := range str2 {
		set2[r] = true
	}

	count := 0
	for r := range set1 {
		if !set2[r] {
			count++
		}
	}
	return count
}

func main() {
	fmt.Println(WeAreUnique("foo", "boo")) // 2
	fmt.Println(WeAreUnique("", ""))       // -1
	fmt.Println(WeAreUnique("abc", "def")) // 6
}
