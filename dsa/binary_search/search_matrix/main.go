package main

func searchMatrix(matrix [][]int, target int) bool {
	if len(matrix) <= 0 {
		return false
	}
	var singleSlice []int = make([]int, 0, len(matrix)*len(matrix[0]))
	for _, valAsSlice := range matrix {
		singleSlice = append(singleSlice, valAsSlice...)

	}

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
