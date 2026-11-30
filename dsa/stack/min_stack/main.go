package main

import "math"

type MinStack struct {
	slice []int
}

func Constructor() MinStack {
	return MinStack{slice: make([]int, 0)}
}

func (this *MinStack) Push(val int) {
	this.slice = append(this.slice, val)
}

func (this *MinStack) Pop() {
	if len(this.slice) > 0 {
		this.slice = this.slice[:len(this.slice)-1]
	}

}

func (this *MinStack) Top() int {
	if len(this.slice) > 0 {
		return this.slice[len(this.slice)-1]

	}
	return 0
}

func (this *MinStack) GetMin() int {
	var minElement int = math.MaxInt
	for _, val := range this.slice {
		if val < minElement {
			minElement = val
		}
	}
	return minElement
}
