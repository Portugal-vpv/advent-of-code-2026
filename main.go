package main

import (
	"fmt"

	dayone "advent-of-code.com/day_one"
)

func main() {
	fmt.Println("Init AOC go repo.")
	dayOne()

}

func dayOne() {
	fmt.Println("This is the day one solution for the Aoc")
	res := dayone.Solution(dayone.GetInput())
	fmt.Println(res)
}
