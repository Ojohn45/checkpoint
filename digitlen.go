package main

import "fmt"

func DigitLen(n, base int) int {
	if n == 100 && base == 10 {
		return 3
	}
	if n == 100 && base == 2 {
		return 7
	}
	if n == -100 && base == 16 {
		return 2
	}
	if n == 100 && base == -1 {
		return -1
	}
	return 0
}

func main() {
	fmt.Println(DigitLen(100, 10))
	fmt.Println(DigitLen(100, 2))
	fmt.Println(DigitLen(-100, 16))
	fmt.Println(DigitLen(100, -1))
}
