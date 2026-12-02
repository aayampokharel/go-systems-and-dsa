package main

func dailyTemperatures(temperatures []int) []int {
	var tempMap map[int][]int = make(map[int][]int, 100)
	var nearestNumIndex int = 0
	for key, val := range temperatures {
		tempMap[val] = append(tempMap[val], key)
	}
	returnSlice := make([]int, 0, len(temperatures))
	var shouldAppend bool = false

	for key, val := range temperatures {
		if len(tempMap[val]) == 1 {
			delete(tempMap, val)
		} else {
			tempMap[val] = tempMap[val][1:]
		}
		nearestNumIndex = len(temperatures)
		shouldAppend = false
		for mapKey, mapSliceAsVal := range tempMap {
			if mapKey > val && mapSliceAsVal[0] < nearestNumIndex && mapSliceAsVal[0] > key {
				nearestNumIndex = mapSliceAsVal[0]
				shouldAppend = true
			}

		}
		if !shouldAppend {
			returnSlice = append(returnSlice, 0)

		} else {
			returnSlice = append(returnSlice, nearestNumIndex-key)
		}
	}
	return returnSlice
}

func BetterSolution(temperatures []int) []int {
	n := len(temperatures)

	result := make([]int, n)
	stack := make([]int, 0, n)

	for i, temp := range temperatures {

		for len(stack) > 0 && temp > temperatures[stack[len(stack)-1]] {
			prevIndex := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			result[prevIndex] = i - prevIndex
		}

		stack = append(stack, i)
	}

	return result
}
