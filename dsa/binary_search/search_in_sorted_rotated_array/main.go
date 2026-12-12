package main

func search(nums []int, target int) int {
	if len(nums) == 0 {
		return -1
	}

	leftPtr := 0
	rightPtr := len(nums) - 1

	for leftPtr <= rightPtr {
		mid := (leftPtr + rightPtr) / 2

		if nums[mid] == target { // 2 0 1 //search for 1
			return mid
		}

		if nums[mid] >= nums[leftPtr] {
			if target > nums[mid] {
				leftPtr = mid + 1
			} else if target < nums[leftPtr] {
				leftPtr = mid + 1
			} else if target < nums[mid] && target >= nums[leftPtr] {
				rightPtr = mid - 1
			}
		} else if nums[mid] < nums[leftPtr] {
			if target >= nums[leftPtr] {
				rightPtr = mid - 1
			} else if target < nums[mid] {
				rightPtr = mid - 1
			} else if target > nums[mid] && target < nums[leftPtr] {
				leftPtr = mid + 1
			} else if target > nums[mid] && target > nums[leftPtr] {
				rightPtr = mid - 1
			}
		}
	}
	return -1
}

func BetterSolution(nums []int, target int) int {
	left, right := 0, len(nums)-1

	for left <= right {
		mid := left + (right-left)/2

		if nums[mid] == target {
			return mid
		}

		// Left half is sorted.
		if nums[left] <= nums[mid] {

			if target >= nums[left] && target < nums[mid] {
				right = mid - 1
			} else {
				left = mid + 1
			}

		} else {
			// Right half is sorted.

			if target > nums[mid] && target <= nums[right] {
				left = mid + 1
			} else {
				right = mid - 1
			}
		}
	}

	return -1
}
