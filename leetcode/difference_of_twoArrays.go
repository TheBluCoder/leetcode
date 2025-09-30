package leetcode

type intSet map[int]struct{}

var exists = struct{}{}

func findDifference(nums1 []int, nums2 []int) [][]int {
	result := make([][]int, 2)

	s1 := make(intSet)
	s2 := make(intSet)

	// Initialize empty slices properly
	result[0] = []int{}
	result[1] = []int{}

	// Build sets from both arrays
	for _, val := range nums1 {
		s1[val] = exists
	}

	for _, val := range nums2 {
		s2[val] = exists
	}

	// Find elements in s1 but not in s2
	for val := range s1 {
		if _, ok := s2[val]; !ok {
			result[0] = append(result[0], val)
		}
	}

	// Find elements in s2 but not in s1
	for val := range s2 {
		if _, ok := s1[val]; !ok {
			result[1] = append(result[1], val)
		}
	}

	return result
}
