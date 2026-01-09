package main

import "fmt"

func HashCode(dec string) string {
	size := len(dec)
	result := make([]rune, 0, size)

	for _, ch := range dec {
		ascii := int(ch)
		hashed := (ascii + size) % 127

		if hashed < 33 {
			hashed += 33
		}
		result = append(result, rune(hashed))
	}
	return string(result)
}

func main() {
	fmt.Println(HashCode("A"))
	fmt.Println(HashCode("AB"))
	fmt.Println(HashCode("BAC"))
	fmt.Println(HashCode("Hello World"))
}
