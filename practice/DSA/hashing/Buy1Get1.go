package main

/*
Buy1-Get1

One day Alice visited Byteland to purchase jewels for her upcoming wedding anniversary.

In Byteland, every Jewelry shop has their own discount methods to attract the customers.
One discount method called Buy1-Get1 caught Alice's attention.
That is, Alice buys one jewel, then she can get one additional jewel with the same color without charge by Buy1-Get1.

Alice lists the needed jewels as a string S, each letter denotes one jewel, and
the same letters denote the same colors of jewels, and the different letters denote the different colors of jewels.
The cost of each jewel is 1.
Your task is to calculate the minimum cost for getting all the jewels Alice listed.

Input
The first line of input contains a single line T, which represents the number of test cases.
Then T lines will follow, and each contains a string S, which represents the jewels Alice needed.

Output
Output the minimum cost for each test case.

input:
4
ssss
ssas
sa
s

output:
2
3
2
1
*/

import (
	f "fmt"
	s "strings"
)

func computeFrequency(str string) map[string]int32 {
	str = s.ToLower(str)
	//sentence_runes := []rune(sentence)
	characters := s.Split(str, "")
	frequencies := make(map[string]int32)
	n := len(characters)
	for i := 0; i < n; i++ {
		frequencies[characters[i]]++
	}
	return frequencies
}

func calculateCost(frequencies map[string]int32) int32 {
	var total_cost int32
	for _, frequency := range frequencies {
		if frequency%2 == 0 {
			total_cost = total_cost + frequency/2
		} else {
			total_cost += 1
			frequency -= 1
			if frequency > 1 {
				total_cost = total_cost + frequency/2
			}
		}
	}
	return total_cost
}

func main() {
	var t int
	f.Scan(&t)
	for i := 0; i < t; i++ {
		var s string
		f.Scan(&s)
		var frequencies map[string]int32
		frequencies = computeFrequency(s)
		total_cost := calculateCost(frequencies)
		f.Println(total_cost)
	}
}
