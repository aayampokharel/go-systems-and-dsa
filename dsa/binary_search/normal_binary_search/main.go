package main

func normalBinarySearch(singleSlice []int, target int) bool {

	leftPtr := 0
	rightPtr := len(singleSlice) - 1

	for leftPtr <= rightPtr {
		mid := (rightPtr + leftPtr) / 2
		if singleSlice[mid] == target {
			return true
		} else if singleSlice[mid] > target {
			rightPtr = mid - 1
		} else {
			leftPtr = mid + 1
		}
	}

	return false

}
