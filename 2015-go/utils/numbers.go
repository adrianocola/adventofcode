package utils

import (
	"log"
	"strconv"
)

func ParseNumber(str string) int {
	num, err := strconv.Atoi(str)
	if err != nil {
		log.Fatal(err)
	}

	return num
}

func IsDigits(str string) bool {
	if len(str) == 0 {
		return false
	}
	for _, c := range str {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
