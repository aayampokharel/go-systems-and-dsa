package main

func findMin(nums []int) int {
	if len(nums) == 0 {
		return -1
	}
	firstVal := nums[0]
	leastVal := firstVal
	leftPtr := 0
	rightPtr := len(nums) - 1

	for leftPtr <= rightPtr {
		mid := (leftPtr + rightPtr) / 2

		if nums[mid] >= firstVal {
			leftPtr = mid + 1
		} else if nums[mid] < firstVal {
			leastVal = min(leastVal, nums[mid])
			rightPtr = mid - 1
		}
	}
	return leastVal
}
