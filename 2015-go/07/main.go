package main

import (
	"aoc2015/utils"
	"strings"
)

func main() {
	input := utils.ReadInputLines()

	utils.RunPart(1, func() int { return part1(input) })
	utils.RunPart(2, func() int { return part2(input) })
}

type Wire struct {
	value    uint16
	done     bool
	op       string
	leftOp   string
	leftVal  uint16
	rightOp  string
	rightVal uint16
}

func getValue(wires map[string]uint16, value string) uint16 {
	if utils.IsDigits(value) {
		return uint16(utils.ParseNumber(value))
	}
	return wires[value]
}

func getWires(input []string) map[string]Wire {
	wires := make(map[string]Wire)

	for _, line := range input {
		split := strings.Split(line, " -> ")
		operations := strings.Split(split[0], " ")
		var value uint16 = 0
		var leftVal uint16 = 0
		var rightVal uint16 = 0
		wire := split[1]
		op := "SET"
		leftOp := ""
		rightOp := ""
		done := false

		if len(operations) == 1 {
			if utils.IsDigits(operations[0]) {
				value = uint16(utils.ParseNumber(operations[0]))
				done = true
			} else {
				rightOp = operations[0]
			}
		} else if operations[0] == "NOT" {
			op = "NOT"
			rightOp = operations[1]
		} else {
			op = operations[1]
			if utils.IsDigits(operations[0]) {
				leftVal = uint16(utils.ParseNumber(operations[0]))
			} else {
				leftOp = operations[0]
			}
			if utils.IsDigits(operations[2]) {
				rightVal = uint16(utils.ParseNumber(operations[2]))
			} else {
				rightOp = operations[2]
			}
		}

		wires[wire] = Wire{
			value:    value,
			done:     done,
			op:       op,
			leftOp:   leftOp,
			leftVal:  leftVal,
			rightOp:  rightOp,
			rightVal: rightVal,
		}
	}

	return wires
}

func runWires(wires map[string]Wire) uint16 {
	for {
		allDone := true
		for name, wire := range wires {
			if wire.done {
				continue
			}

			allDone = false
			if wire.leftOp != "" && !wires[wire.leftOp].done {
				continue
			}
			if wire.rightOp != "" && !wires[wire.rightOp].done {
				continue
			}

			var leftOp uint16 = wire.leftVal
			var rightOp uint16 = wire.rightVal
			if wire.leftOp != "" {
				leftOp = wires[wire.leftOp].value
			}
			if wire.rightOp != "" {
				rightOp = wires[wire.rightOp].value
			}

			switch wire.op {
			case "SET":
				wire.value = rightOp
			case "NOT":
				wire.value = ^rightOp
			case "AND":
				wire.value = leftOp & rightOp
			case "OR":
				wire.value = leftOp | rightOp
			case "LSHIFT":
				wire.value = leftOp << rightOp
			case "RSHIFT":
				wire.value = leftOp >> rightOp
			}
			wire.done = true
			wires[name] = wire
		}

		if allDone {
			return wires["a"].value
		}
	}
}

func part1(input []string) int {
	wires := getWires(input)

	return int(runWires(wires))
}

func part2(input []string) int {
	part1Result := part1(input)

	wires := getWires(input)
	bWire := wires["b"]
	bWire.value = uint16(part1Result)
	wires["b"] = bWire

	return int(runWires(wires))
}
