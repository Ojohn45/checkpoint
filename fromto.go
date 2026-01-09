package main

import "fmt"

func FromTo(from int, to int) string {
	if from < 0 || from > 99 || to < 0 || to > 99 {
		return "Invalid\n"
	}

	result := ""

	step := 1
	if from > to {
		step = -1
	}
	for i := from; i != to; i += step {
		if i < 10 {
			result += "0" + fmt.Sprint(i)
		} else {
			result += fmt.Sprint(i)
		}
		result += ", "
	}

	if to < 10 {
		result += "0" + fmt.Sprint(to)
	} else {
		result += fmt.Sprint(to)
	}
	return result + "\n"
}

func main() {
	fmt.Print(FromTo(1, 10))
	fmt.Print(FromTo(10, 1))
	fmt.Print(FromTo(10, 10))
	fmt.Print(FromTo(100, 10))
}
