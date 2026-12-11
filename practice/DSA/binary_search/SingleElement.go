// LeetCode 540: Single element in sorted array

/*
You are given a sorted array consisting of only integers where every element appears exactly twice, except for one element which appears exactly once.

Return the single element that appears only once.

Expectations:

Time complexity: O(log N)
Space complexity: O(N)

Input: nums = [1,1,2,3,3,4,4,8,8]
Output: 2

Input: nums = [3,3,7,7,10,11,11]
Output: 10
*/

package main

import (
	f "fmt"
)

// linear search
func singleElement(array []int) int {
	n := len(array)
	if n == 1 {
		return array[0]
	}
	var i int = 0
	var j int = 1
	if array[0] != array[1] {
		return array[0]
	} else if array[n] != array[n-1] {
		return array[n-1]
	} else {
		for j < n {
			if array[i] != array[j] {
				break
			}
			i += 2
			j += 2
		}
		return array[i]
	}
}

// Binary Search
func singleNonDuplicate(arr []int) int {

	left := 0
	right := len(arr) - 1
	if right == left {
		return arr[0]
	}
	if arr[left] != arr[left+1] {
		return arr[left]
	}
	if arr[right] != arr[right-1] {
		return arr[right]
	}
	for left < right {
		mid := left + (right-left)/2
		if mid%2 == 1 {
			mid -= 1
		}
		if arr[mid] == arr[mid+1] {
			left = mid + 2
		} else {
			right = mid
		}
	}
	return arr[left]
}

// Binary Search

func main() {

	input_arrays := [][]int{

		/*
			Note: This code works correctly only if input array is having odd length.
			      Since only one element is single element; input array must be of odd length
				  ... (even length means no element is single (all elements appear twice) or >1 elements are single)
		*/

		{2, 2, 4, 4, 6, 6, 9, 11, 11, 13, 13, 15, 15},

		// {2, 2, 4, 4, 6, 6, 9, 11, 13, 13, 15, 15}, // error // since 2 elements 6 and 9 are single program gives index error

		/*
			panic: runtime error: index out of range [12] with length 12
			goroutine 1 [running]:
		*/

		{3, 3, 7, 7, 10, 11, 11},
		{0, 0, 1, 1, 2},
		{1, 2, 2},
		{5},
		{1, 1, 2, 3, 3, 4, 4, 8, 8},
	}

	for i, input_array := range input_arrays {
		f.Printf("Test %d: input_array=%v -> single element : %d\n", i, input_array, singleNonDuplicate(input_array))
	}

}
