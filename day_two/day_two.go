package daytwo

import "fmt"

func Solution() int {
	program := puzzle
	waypoint := buildWaypoint(program)
	ref := 0
	var i int
	for _, programChar := range program {
		for i = ref + 1; i < len(waypoint); i++ {
			fmt.Println(string(programChar), string(waypoint[i]), i)
			if string(programChar) == string(waypoint[i]) {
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
