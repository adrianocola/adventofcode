package main

import (
	"aoc2015/utils"
	"fmt"
)

func main() {
	input := utils.ReadInputLines()

	utils.RunPart(1, func() int { return part1(input) })
	utils.RunPart(2, func() int { return part2(input) })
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

func (i *Ingredient) addAmount(other Ingredient, amount int) {
	i.capacity += other.capacity * amount
	i.durability += other.durability * amount
	i.flavor += other.flavor * amount
	i.texture += other.texture * amount
	i.calories += other.calories * amount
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

func findBestScore(ingredients []Ingredient, amounts []int, remaining int, targetCalories int) int {
	if len(ingredients) == len(amounts) {
		var tmpIng Ingredient
		for i, ing := range ingredients {
			amount := amounts[i]
			tmpIng.addAmount(ing, amount)
		}

		if targetCalories > 0 && tmpIng.calories != targetCalories {
			return 0
		}
		return tmpIng.total()
	}

	score := 0
	for n := 0; n <= remaining; n++ {
		score = max(score, findBestScore(ingredients, append(amounts, n), remaining-n, targetCalories))
	}

	return score
}

func part1(input []string) int {
	ingredients := getIngredients(input)

	return findBestScore(ingredients, nil, 100, 0)
}

func part2(input []string) int {
	ingredients := getIngredients(input)

	return findBestScore(ingredients, nil, 100, 500)
}
