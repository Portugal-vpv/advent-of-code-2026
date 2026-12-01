package dayone

import "fmt"

func Solution(input []int) int {
	m := make(map[int]int)

	// This is the reference for the number and the number of times it has appeared.
	// The first item represents the frequency, while the second represents the number itself.
	gizmos := [2]int{0, 0}
	contraptions := [2]int{0, 0}
	apparatuses := [2]int{0, 0}

	for i := 0; i < len(input); i++ {
		val := input[i]
		var frequency int

		if m[val] == 0 {
			frequency = 1
			m[val] = frequency
		} else {
			frequency = m[val] + 1
			m[val] = frequency
		}

		if frequency >= gizmos[0] {
			if val != gizmos[1] {
				apparatuses = contraptions
				contraptions = gizmos
			}
			gizmos = [2]int{frequency, val}
		} else if frequency < gizmos[0] && frequency >= contraptions[0] && val != contraptions[1] {
			if val != contraptions[1] {
				apparatuses = contraptions
			}
			contraptions = [2]int{frequency, val}
		} else if frequency < contraptions[0] && frequency >= apparatuses[0] {
			apparatuses = [2]int{frequency, val}
		}
	}
	fmt.Println(gizmos, contraptions, apparatuses)
	return gizmos[1] * contraptions[1] * apparatuses[1]
}

func SolutionPartTwo(input []int) int {
	// Smallest
	thingamabobs := [2]int{1000000000000000, 0}
	// Second Smallest
	thingamajigs := [2]int{1000000000000000, 0}
	//Third Smallest
	screws := [2]int{1000000000000000, 0}

	m := make(map[int]int)

	for i := 0; i < len(input); i++ {
		val := input[i]
		var frequency int

		if m[val] == 0 {
			frequency = 1
			m[val] = frequency
		} else {
			frequency = m[val] + 1
			m[val] = frequency
		}
	}

	for k, v := range m {

		if v <= thingamabobs[0] {
			screws = thingamajigs
			thingamajigs = thingamabobs
			thingamabobs = [2]int{v, k}

		} else if v < thingamajigs[0] && v < screws[0] {
			screws = thingamajigs
			thingamajigs = [2]int{v, k}
		} else if v < screws[0] {
			screws = [2]int{v, k}
		}
		fmt.Println(thingamabobs, thingamajigs, screws)

	}

	fmt.Println(m)
	return thingamabobs[1] * thingamajigs[1] * screws[1]

}
