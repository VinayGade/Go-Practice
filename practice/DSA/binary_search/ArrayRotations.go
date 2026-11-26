/*
Find how many times the array have been rotated

You are given an array of integers arr of size n; which was originally sorted
in ascending order with unique elements.
The array has been rotated to the right by an unknown number of steps
(ranging from 0 to n - 1).

find how many times the array has been rotated.

input:

3
7
7 9 12 15 2 4 5
6
10 20 30 5 7 8
5
1 2 3 4 5

output:

4
3
0

*/

package main

import "fmt"

func countRotations(arr []int, n int) int {
	var i int = 1
	for i < n {
		if arr[i] > arr[i-1] {
			i++
		} else {
			return i
		}
	}
	return 0
}

// binary search

func countRotations_binarySearch(nums []int, n int) int {

	left := 0
	right := n - 1

	for left <= right {
		// If the subarray is already sorted, the minimum element is at 'left'
		if nums[left] <= nums[right] {
			return left
		}

		mid := left + (right-left)/2
		next := (mid + 1) % n
		prev := (mid - 1 + n) % n

		// Check if mid is the minimum element
		if nums[mid] <= nums[next] && nums[mid] <= nums[prev] {
			return mid
		}

		// Decide whether to go to the left or right half
		if nums[mid] >= nums[left] {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return 0
}

func main() {
	// your code goes here

	var t int
	fmt.Scan(&t)

	for i := 0; i < t; i++ {
		var n int
		fmt.Scan(&n)

		var arr = make([]int, n)

		for j := 0; j < n; j++ {
			fmt.Scan(&arr[j])
		}
		count := countRotations(arr, n)
		fmt.Println(count)
	}
}
