package main

import "fmt"

func PrintMemory(arr [10]byte) {
	for i := 0; i < 10; i++ {
		fmt.Printf("%02x", arr[i])

		if i%4 == 3 || i == 9 {
			fmt.Println()
		} else {
			fmt.Print(" ")
		}
	}

	for i := 0; i < 10; i++ {
		b := arr[i]
		if b >= 32 && b <= 126 {
			fmt.Printf("%c", b)
		} else {
			fmt.Print(".")
		}
	}
	fmt.Print()
	fmt.Print("\n")
}

func main() {
	PrintMemory([10]byte{'h', 'e', 'l', 'l', 'o', 16, 21, '*'})
}
