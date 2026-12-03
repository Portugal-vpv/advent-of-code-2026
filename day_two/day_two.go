package daytwo

func Solution() int {
	program := puzzle
	waypoint := buildWaypoint(program)
	ref := 0
	var i int
	for _, programChar := range program {
		for i = ref + 1; i < len(waypoint); i++ {
			if string(programChar) == string(waypoint[i]) {
				ref = i
				break
			}
		}
	}
	return i
}

func SolutionPartWto() int {
	program := optmizeInput(puzzle)
	waypoint := buildWaypoint(program)
	optmizeInput(program)
	ref := 0
	var i int

	for _, val := range program {
		for i = ref + 1; i < len(waypoint); i++ {
			if string(val) == string(waypoint[i]) {
				ref = i
				break
			}
		}
	}
	return i
}

func buildWaypoint(program string) string {
	order := "roygbv"
	waypoint := ""
	for i := 0; i < len(program); i++ {
		waypoint += order
	}

	return waypoint
}

func optmizeInput(input string) string {
	var optimized string
	countMap := make(map[rune]int)

	for _, val := range input {
		v, ok := countMap[val]
		if !ok {
			countMap[val] = 1
		} else {
			countMap[val] = v + 1
		}
	}

	r := countMap['r']
	o := countMap['o']
	y := countMap['y']
	g := countMap['g']
	b := countMap['b']
	v := countMap['v']

	for i := 0; i < r; i++ {
		optimized += "r"
	}

	for i := 0; i < v; i++ {
		optimized += "v"
	}

	for i := 0; i < b; i++ {
		optimized += "b"
	}

	for i := 0; i < g; i++ {
		optimized += "g"
	}

	for i := 0; i < y; i++ {
		optimized += "y"
	}

	for i := 0; i < o; i++ {
		optimized += "o"
	}

	return optimized
}
