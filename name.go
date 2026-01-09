package main

import "fmt"

func main() {
	var name string
	var age int

	fmt.Println("Enter your name:")
	fmt.Scan(&name)

	fmt.Println("Enter your age:")
	fmt.Scan(&age)

	fmt.Printf("Hello my name is, %s! and i am %d years old nice to meet you.", name, age)
}
