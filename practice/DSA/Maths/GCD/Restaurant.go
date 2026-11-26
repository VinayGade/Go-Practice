package main

import "fmt"

// HackerRank > Prepare > Mathematics > Restaurant

// factorize returns prime factors with multiplicity, e.g. 12 -> [2, 2, 3].
func factorize(num int) []int {
	primeFactors := []int{}
	x := 2
	for x*x <= num {
		for num%x == 0 {
			primeFactors = append(primeFactors, x)
			num /= x
		}
		x++
	}
	if num > 1 {
		primeFactors = append(primeFactors, num)
	}
	return primeFactors
}

// computeFactorFrequencies counts how many times each factor occurs.
func computeFactorFrequencies(factors []int) map[int]int {
	frequencies := make(map[int]int)
	for _, x := range factors {
		frequencies[x]++
	}
	return frequencies
}

// powInt computes base^exp for non-negative integer exponents.
func powInt(base, exp int) int {
	result := 1
	for i := 0; i < exp; i++ {
		result *= base
	}
	return result
}

// restaurant returns the number of largest equal square pieces
// that can fit into an l by b rectangle.
func restaurant(l, b int) int {
	lFreq := computeFactorFrequencies(factorize(l))
	bFreq := computeFactorFrequencies(factorize(b))

	// Largest square side = product of common prime powers
	// (this is gcd(l, b)).
	side := 1
	for prime, freq := range lFreq {
		if bFreqFreq, ok := bFreq[prime]; ok {
			minFreq := freq
			if bFreqFreq < minFreq {
				minFreq = bFreqFreq
			}
			side *= powInt(prime, minFreq)
		}
	}

	return (l / side) * (b / side)
}

// Approach 2: Compute GCD — easiest and most efficient.

func gcd_recursive(a, b int) int {
	if b == 0 {
		return a
	}
	return gcd_recursive(b, a%b)
}

func count_squares(l, b int) int {
	gcd := gcd_recursive(l, b)
	return (l / gcd) * (b / gcd)
}

func main() {

	// Approach 1: Factorization
	l := 80
	b := 20

	count := restaurant(l, b)
	fmt.Println(count)

	// Approach 2: GCD
	length := 6
	breadth := 9
	count = count_squares(length, breadth)
	fmt.Println(count)
}
