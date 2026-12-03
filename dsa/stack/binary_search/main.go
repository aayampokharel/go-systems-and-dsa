package main

func search(nums []int, target int) int {
	length := len(nums)
	returnIndex := -1
	leftPtr := 0
	rightPtr := length - 1

	for leftPtr <= rightPtr {
		mid := (leftPtr + rightPtr) / 2
		if nums[mid] == target {
			return mid
		} else if nums[mid] > target {
			rightPtr = mid - 1
		} else {
			leftPtr = mid + 1
		}

	}
	return returnIndex
}
