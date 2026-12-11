package main

import (
	f "fmt"
)

/*
LeetCode 167. Two Sum II - Input Array Is Sorted

Input: numbers = [2,7,11,15], target = 9
Output: [1,2]

Input: numbers = [2,3,4], target = 6
Output: [1,3]

Input: numbers = [-1,0], target = -1
Output: [1,2]
*/

func twoSum(numbers []int, target int) []int {
	left := 0
	right := len(numbers) - 1
	indices := []int{-1, -1}
	var current_sum int
	for left < right {
		current_sum = numbers[left] + numbers[right]
		if current_sum == target {
			indices[0] = left + 1
			indices[1] = right + 1
			break
		} else if current_sum < target {
			left += 1
		} else {
			right -= 1
		}
	}
	return indices
}

func main() {
	array := []int{2, 7, 11, 15}
	target := 9
	var res []int
	res = twoSum(array, target)
	f.Println(res)
}
