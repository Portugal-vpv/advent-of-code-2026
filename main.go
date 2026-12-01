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
	fmt.Println("Part I")
	res := dayone.Solution(dayone.GetInput())
	fmt.Println(res)

	fmt.Println("Part II")
	res = dayone.SolutionPartTwo(dayone.GetInput())
	fmt.Println(res)

}
