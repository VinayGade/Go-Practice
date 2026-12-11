/*
Two Sum
Given an array of integers and int target;
return indices of those 2 numbers such that they sum up to "target".

input:
arr[] = [2, 7, 11, 15]
target = 9

2+7 = 9
hence
result = [0, 1]
*/
package main

import (
	f "fmt"
)

func main() {
	array := []int{2, 7, 11, 15}
	target := 9
	var res []int
	res = twoSum(array, target)
	f.Println(res)
}

func twoSum(array []int, target int) []int {
	indices := []int{}
	n := len(array)
	numberIndex := make(map[int]int)
	for i := 0; i < n; i++ {
		difference := target - array[i]
		if index, ok := numberIndex[difference]; ok {

			// way 1

			indices = append(indices, i)
			indices = append(indices, index)

			// way 2

			// indices = append(indices, index, i)  // one-line optimised
			break
		} else {
			numberIndex[array[i]] = i
		}
	}
	return indices
}
