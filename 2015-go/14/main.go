package main

import (
	"aoc2015/utils"
	"fmt"
	"math"
)

func main() {
	input := utils.ReadInputLines()

	utils.RunPart(1, func() int { return part1(input) })
	utils.RunPart(2, func() int { return part2(input) })
}

const duration = 2503

func part1(input []string) int {

	var fastestDist = math.MinInt
	for _, line := range input {
		var name string
		var speed int
		var time int
		var rest int
		fmt.Sscanf(line, "%s can fly %d km/s for %d seconds, but then must rest for %d seconds.", &name, &speed, &time, &rest)

		var pace = time + rest
		var timeWhole = duration / pace
		var timePartial = duration % pace
		dist := timeWhole * speed * time

		if timePartial <= time {
			dist += timePartial * speed
		} else {
			dist += time * speed
		}

		fastestDist = max(fastestDist, dist)
	}

	return fastestDist
}

type Reindeer struct {
	speed    int
	time     int
	rest     int
	distance int
	points   int
}

func part2(input []string) int {
	reindeers := make(map[string]*Reindeer)
	for _, line := range input {
		var name string
		var speed int
		var time int
		var rest int
		fmt.Sscanf(line, "%s can fly %d km/s for %d seconds, but then must rest for %d seconds.", &name, &speed, &time, &rest)
		reindeers[name] = &Reindeer{
			speed: speed,
			time:  time,
			rest:  rest,
		}
	}

	for i := range duration {
		distance := math.MinInt
		for _, r := range reindeers {
			pace := r.time + r.rest
			if i%pace < r.time {
				r.distance += r.speed
			}
			distance = max(r.distance, distance)
		}

		for _, r := range reindeers {
			if r.distance == distance {
				r.points++
			}
		}
	}

	points := 0
	for _, r := range reindeers {
		points = max(r.points, points)
	}

	return points
}
