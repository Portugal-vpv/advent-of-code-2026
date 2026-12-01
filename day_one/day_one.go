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
