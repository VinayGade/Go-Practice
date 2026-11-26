package main

import (
	"fmt"
)

func majorityElement(arr []int) int {

	var n int = len(arr)
	frequencies := make(map[int]int) // inintialized an empty map with int keys and int values

	var majority int = -1

	for _, num := range arr {
		f, present := frequencies[num]
		if present {
			f++
			frequencies[num] = f
		} else {
			frequencies[num] = 1
		}
	}
	//fmt.Println(n)
	//fmt.Println(frequencies)

	for number, frequency := range frequencies {
		if frequency > n/2 {
			majority = number
			break
		}
	}
	return majority
}

func findMajorityElement(arr []int) int {
	var n int = len(arr)
	frequencies := make(map[int]int) // inintialized an empty map with int keys and int values
	var frequent int = -1
	var limit = n / 2

	for _, x := range arr {
		f, present := frequencies[x]
		if present {
			f++
			frequencies[x] = f
			if f > limit {
				frequent = x
				break
			}
		} else {
			frequencies[x] = 1
		}
	}
	return frequent
}

// list all elements that have occurred > n/3 times
func majorityElementII(nums []int) []int {

	n := len(nums)

	counterMap := make(map[int]int, n/3)
	returnSlice := []int{}

	for _, value := range nums {
		counterMap[value]++
	}

	for keyValues, occurrances := range counterMap {
		if occurrances > n/3 {
			returnSlice = append(returnSlice, keyValues)
		}
	}

	return returnSlice
}

/*
func computeFrequency(arr []int) {
	frequencies := make(map[int]int) // inintialized an empty map with int keys and int values

	for _, num := range arr {
		f, present := frequencies[num]
		if present {
			f++
			frequencies[num] = f
		} else {
			frequencies[num] = 1
		}
	}
	return frequencies
}*/

func main() {

	array := []int{80, 10, 80, 100, 80, 100, 80, 20, 80}
	var majority int = majorityElement(array)
	fmt.Println(majority)

	nums := []int{3, 2, 3}
	majority2 := majorityElementII(nums)
	fmt.Println(majority2)

}

/*
Majority Element

Given an array arr[]. Find the majority element in the array.
If no majority element exists, return -1.

Note: A majority element in an array is an element that appears
strictly more than arr.size()/2 times in the array.

Input: arr[] = [1, 1, 2, 1, 3, 5, 1]
Output: 1
Explanation: Since, 1 is present more than 7/2 times,
so it is the majority element.

Input: arr[] = [7]
Output: 7
Explanation: Since, 7 is single element and present more than 1/2 times, so it is the majority element.

Input: arr[] = [2, 13]
Output: -1
Explanation: Since, no element is present more than 2/2 times, so there is no majority element.
*/

/*
229. Majority Element II
Given an integer array of size n, find all elements that appear more than ⌊n / 3⌋ times.

Example 1:

Input: nums = [3,2,3]
Output: [3]
Example 2:

Input: nums = [1]
Output: [1]
Example 3:

Input: nums = [1,2]
Output: [1,2]
*/
