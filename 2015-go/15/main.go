package main

import (
	"aoc2015/utils"
	"fmt"
)

func main() {
	input := utils.ReadInputLines()

	utils.RunPart(1, func() int { return part1(input) })
	// utils.RunPart(2, func() int { return part2(input) })
}

type Ingredient struct {
	capacity   int
	durability int
	flavor     int
	texture    int
	calories   int
}

func (i Ingredient) total() int {
	if i.capacity <= 0 || i.durability <= 0 || i.flavor <= 0 || i.texture <= 0 {
		return 0
	}

	return i.capacity * i.durability * i.flavor * i.texture
}

func (i *Ingredient) add(other Ingredient) {
	i.capacity += other.capacity
	i.durability += other.durability
	i.flavor += other.flavor
	i.texture += other.texture
}

func getIngredients(input []string) []Ingredient {
	var ingredients []Ingredient
	var name string
	for _, line := range input {
		var ing Ingredient
		fmt.Sscanf(line, "%s capacity %d, durability %d, flavor %d, texture %d, calories %d", &name, &ing.capacity, &ing.durability, &ing.flavor, &ing.texture, &ing.calories)
		ingredients = append(ingredients, ing)
	}

	return ingredients
}

func part1(input []string) int {
	ingredients := getIngredients(input)
	total := 0
	var ingValues Ingredient

	for i := 0; i < 100; i++ {
		if total == 0 {
			tmpIngValues := ingredients[i%len(ingredients)]
			ingValues.add(tmpIngValues)
			total = max(total, ingValues.total())
			continue
		}

		startTotal := total
		startIngValues := ingValues
		for _, ing := range ingredients {
			tmpIngValues := ingValues
			tmpIngValues.add(ing)
			tmpTotal := tmpIngValues.total()

			if tmpTotal > startTotal {
				startTotal = tmpTotal
				startIngValues = tmpIngValues
			}
		}

		total = startTotal
		ingValues = startIngValues
	}

	return total
}
