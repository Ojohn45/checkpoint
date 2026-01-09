package main

import "fmt"

func FifstWord(s string) string {
	i := 0
	for i < len(s) && s[i] == ' ' {
		i++
	}

	if i >= len(s) {
		return "\n"
	}
	start := i
	for i < len(s) && s[i] != ' ' {
		i++
	}
	return s[start:i] + "\n"
}

func main() {
	fmt.Print(FirstWord("hello there"))
	fmt.Print(FirstWord(""))
	fmt.Print(FirstWord("hello   .........  bye"))
}
