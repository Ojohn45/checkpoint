package main

func CheckNumbers(str string) bool {
	for _, r := range str {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}
