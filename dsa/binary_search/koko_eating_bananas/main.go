package main

import "slices"

func ceilDiv(a, b int) int {
	return (a + b - 1) / b
}

func minEatingSpeed(piles []int, h int) int {
	slices.Sort(piles)
	minEatingSpeed := piles[len(piles)-1]

	leftPtr := 1
	rightPtr := piles[len(piles)-1]
	for leftPtr <= rightPtr {
		mid := (leftPtr + rightPtr) / 2
		totalSum := 0
		for _, val := range piles {
			totalSum += ceilDiv(val, mid)
		}
		if totalSum > h {
			leftPtr = mid + 1
		} else if totalSum <= h {
			minEatingSpeed = mid
			rightPtr = mid - 1
		}
	}
	return minEatingSpeed
}
