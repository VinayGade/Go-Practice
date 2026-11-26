package main

import (
	"fmt"
	"math"
)

// approach 1:
// Merges two sorted slices into a single sorted slice
func mergeSort(a []int, b []int, m int, n int) []int {
	arr := make([]int, m+n)
	i, j, k := 0, 0, 0

	for i < m && j < n {
		if a[i] <= b[j] {
			arr[k] = a[i]
			i++
		} else {
			arr[k] = b[j]
			j++
		}
		k++
	}

	for i < m {
		arr[k] = a[i]
		i++
		k++
	}

	for j < n {
		arr[k] = b[j]
		j++
		k++
	}

	return arr
}

// Calculates and returns the median of a sorted slice
func findMedian(arr []int, n int) float64 {
	if n%2 == 1 {
		return float64(arr[n/2])
	} else {
		return float64(arr[n/2]+arr[n/2-1]) / 2.0
	}
}

// approach 2:
// binary search
func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	// Ensure nums1 is the smaller array to minimize binary search range
	if len(nums1) > len(nums2) {
		nums1, nums2 = nums2, nums1
	}

	m := len(nums1)
	n := len(nums2)
	totalLeft := (m + n + 1) / 2

	low, high := 0, m
	for low <= high {
		i := (low + high) / 2
		j := totalLeft - i

		// Boundaries for nums1
		var maxLeft1 int
		if i == 0 {
			maxLeft1 = math.MinInt32
		} else {
			maxLeft1 = nums1[i-1]
		}

		var minRight1 int
		if i == m {
			minRight1 = math.MaxInt32
		} else {
			minRight1 = nums1[i]
		}

		// Boundaries for nums2
		var maxLeft2 int
		if j == 0 {
			maxLeft2 = math.MinInt32
		} else {
			maxLeft2 = nums2[j-1]
		}

		var minRight2 int
		if j == n {
			minRight2 = math.MaxInt32
		} else {
			minRight2 = nums2[j]
		}

		// Check if we found the correct partition
		if maxLeft1 <= minRight2 && maxLeft2 <= minRight1 {
			// If total length is odd
			if (m+n)%2 == 1 {
				return float64(max(maxLeft1, maxLeft2))
			}
			// If total length is even
			return float64(max(maxLeft1, maxLeft2)+min(minRight1, minRight2)) / 2.0
		} else if maxLeft1 > minRight2 {
			high = i - 1
		} else {
			low = i + 1
		}
	}

	return 0.0
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	var t int
	if _, err := fmt.Scan(&t); err != nil {
		return
	}

	for i := 0; i < t; i++ {
		var m, n int
		fmt.Scan(&m)
		fmt.Scan(&n)

		a := make([]int, m)
		b := make([]int, n)

		for j := 0; j < m; j++ {
			fmt.Scan(&a[j])
		}

		for k := 0; k < n; k++ {
			fmt.Scan(&b[k])
		}

		size := m + n
		arr := mergeSort(a, b, m, n)
		var median float64 = findMedian(arr, size)

		// Prints float result accurately
		fmt.Println(median)
	}
}
