package main

import "strconv"

func pop(slice []int) []int {
	return slice[:len(slice)-1]
}

func evalRPN(tokens []string) int {
	var slice []int

	if len(tokens) == 0 {
		return 0
	}
	for _, stringVal := range tokens {
		if intVal, err := strconv.Atoi(stringVal); err == nil {
			slice = append(slice, intVal)
		} else {
			firstIntVal := slice[len(slice)-2]
			secondIntVal := slice[len(slice)-1]
			slice = pop(slice)
			slice = pop(slice)
			var result int
			switch stringVal {
			case "+":
				result = firstIntVal + secondIntVal
			case "-":
				result = firstIntVal - secondIntVal
			case "*":
				result = firstIntVal * secondIntVal
			case "/":
				result = firstIntVal / secondIntVal

			}
			slice = append(slice, result)
		}
	}
	return slice[0]
}
