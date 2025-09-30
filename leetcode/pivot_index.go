package leetcode

func pivotIndex(nums []int) int {

	leftsum := make([]int, len(nums))

	totalSum := 0

	for i := 0; i < len(nums); i++ {
		leftsum[i] = totalSum
		totalSum += nums[i]
	}

	for i := 0; i < len(leftsum); i++ {
		if presum := leftsum[i]; presum == totalSum-presum-nums[i] {
			return i
		}
	}
	return -1

}
