package main

import "fmt"

/*
LeetCode 540. Single Element in a Sorted Array

You are given a sorted array consisting of only integers where every element appears exactly twice,
except for one element which appears exactly once.

Return the single element that appears only once.

Your solution must run in O(log n) time and O(1) space.

Example 1:

Input: nums = [1,1,2,3,3,4,4,8,8]
Output: 2

Example 2:

Input: nums = [3,3,7,7,10,11,11]
Output: 10
*/

func findSingleNonDuplicate(arr []int) int {
	single := -1
	n := len(arr)
	if n == 1 {
		return arr[0]
	} else if arr[0] != arr[1] {
		return arr[0]
	} else if arr[n-1] != arr[n-2] {
		return arr[n-1]
	} else {
		left := 0
		right := n - 1
		for left < right {
			mid := left + (right-left)/2
			if arr[mid] != arr[mid-1] && arr[mid] != arr[mid+1] {
				return arr[mid]
			} else {
				if mid%2 == 0 { // even length
					if arr[mid-1] == arr[mid] {
						right = mid - 1
					} else {
						left = mid + 1
					}
				} else { // odd length
					if arr[mid-1] == arr[mid] {
						left = mid + 1
					} else {
						right = mid - 1
					}
				}
			}
		}
		return single
	}
}

func main() {
	arr := []int{1, 1, 2, 3, 3, 4, 4, 8, 8}
	single := findSingleNonDuplicate(arr)
	fmt.Println(single)
}
