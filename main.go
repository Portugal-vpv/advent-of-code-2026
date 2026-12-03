package main

import (
	"fmt"

	dayone "advent-of-code.com/day_one"
	daytwo "advent-of-code.com/day_two"
)

func main() {
	fmt.Println("Init AOC go repo.")
	// dayOne()
	dayTwo()

}

func dayOne() {
	fmt.Println("Part I")
	res := dayone.Solution(dayone.GetInput())
	fmt.Println(res)

	fmt.Println("Part II")
	res = dayone.SolutionPartTwo(dayone.GetInput())
	fmt.Println(res)

}

func dayTwo() {
	fmt.Println("Part I")
	res := daytwo.Solution()
	fmt.Println(res)

	fmt.Println("Part II")
	res = daytwo.SolutionPartWto()
	fmt.Println(res)
}
