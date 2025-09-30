package leetcode

func UniqueOccurrences(arr []int) bool {
	m := make(map[int]int)
	s := make(map[int]struct{})

	for _, val := range arr {
		m[val]++
	}

	for _, val := range m {
		s[val] = struct{}{}
	}

	return len(s) == len(m)

}
