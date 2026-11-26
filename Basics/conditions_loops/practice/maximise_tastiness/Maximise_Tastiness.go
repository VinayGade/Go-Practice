package main

import "fmt"

func max(x, y int) int {
	if x > y {
		return x
	}
	return y
}

func maximiseTastiness(a, b, c, d int) int {
	var first, second int
	first = max(a, b)
	second = max(c, d)
	tastiness := first + second
	return tastiness
}

func main() {
	var t int
	fmt.Scan(&t)

	for i := 0; i < t; i++ {
		var a, b, c, d int
		fmt.Scan(&a, &b, &c, &d)
		result := maximiseTastiness(a, b, c, d)
		fmt.Println(result)
	}
}
