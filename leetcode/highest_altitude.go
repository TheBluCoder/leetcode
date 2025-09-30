package leetcode

func largestAltitude(gain []int) int {
	max, current_altitude := 0, 0

	for _, g := range gain {
		current_altitude = current_altitude + g

		if max < current_altitude {
			max = current_altitude
		}

	}

	return max
}
