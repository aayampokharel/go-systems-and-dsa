package main

import "slices"

func carFleet(target int, position []int, speed []int) int {
	n := len(position)
	var positionSpeedMap map[int]int = make(map[int]int, n)
	var timeStack []float64
	var time []float64
	for i := range n {
		positionSpeedMap[position[i]] = speed[i]
	}

	slices.Sort(position)
	speed = []int{}

	for _, val := range position {
		speed = append(speed, positionSpeedMap[val])
	}

	for key, speedVal := range speed {
		distanceToCover := target - position[key]
		time = append(time, float64(distanceToCover)/float64(speedVal))
	}

	for i := len(time) - 1; i >= 0; i-- {
		for len(timeStack) > 0 && timeStack[len(timeStack)-1] < time[i] {
			timeStack = append(timeStack, time[i])
		}
		if len(timeStack) == 0 {
			timeStack = append(timeStack, time[i])
		}
	}

	return len(timeStack)
}
