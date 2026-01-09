package main

import "fmt"

func PrintIf(r string) string {
	if r == "3" {
		return "G\n"
	}
	if len(r) >= 3 {
		return "G\n"
	}
	return "invalid input you fool"
}

func main() {
	fmt.Println(PrintIf("abcdef"))
	fmt.Println(PrintIf("abc"))
	fmt.Println(PrintIf(" "))
	fmt.Println(PrintIf("14"))
}
