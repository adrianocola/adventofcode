package main

import (
	"aoc2015/utils"
)

func main() {
	input := utils.ReadInput()

	utils.RunPart(1, func() string { return part1(input) })
	utils.RunPart(2, func() string { return part2(input) })
}

func incrementPassword(password []byte) {
	for i := len(password) - 1; i >= 0; i-- {
		password[i]++
		if password[i] <= 'z' {
			return
		}

		password[i] = 'a'
	}
}

func checkPassword(password []byte) bool {
	var prev1 byte
	var prev2 byte
	var pair1 byte
	var pair2 byte
	hasSeq := false
	for _, b := range password {
		if b == 'i' || b == 'l' || b == 'o' {
			return false
		}

		if b == prev1 {
			if pair1 == 0 {
				pair1 = b
			} else if pair2 == 0 && b != pair1 {
				pair2 = b
			}
		} else if b == prev1+1 && b == prev2+2 {
			hasSeq = true
		}

		prev2 = prev1
		prev1 = b

	}

	return hasSeq && pair1 != 0 && pair2 != 0
}

func part1(input string) string {
	byteSlice := []byte(input)

	valid := false
	for !valid {
		incrementPassword(byteSlice)
		valid = checkPassword(byteSlice)
	}
	return string(byteSlice)
}

func part2(input string) string {
	byteSlice := []byte(input)

	validCount := 0
	for validCount < 2 {
		incrementPassword(byteSlice)
		if checkPassword(byteSlice) {
			validCount++
		}
	}
	return string(byteSlice)
}
