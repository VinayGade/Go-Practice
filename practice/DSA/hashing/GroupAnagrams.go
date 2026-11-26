package main

import (
	"fmt"
	"math/big"
	"slices"
	"strings"
)

var primes = [26]int64{
	2, 3, 5, 7, 11, 13, 17, 19, 23, 29,
	31, 37, 41, 43, 47, 53, 59, 61, 67, 71,
	73, 79, 83, 89, 97, 101,
}

// collect turns the map's groups into the [][]string answer (any order is allowed).
func collect[K comparable](m map[K][]string) [][]string {
	res := make([][]string, 0, len(m))
	for _, g := range m {
		res = append(res, g)
	}
	return res
}

//  1. Prime product, exact (big.Int). Same idea as the fixed Java solution.
//     A uint64 version would silently wrap around, just like Java's long.
func groupAnagramsPrimeBig(strs []string) [][]string {
	groups := make(map[string][]string, len(strs))
	p := new(big.Int)
	for _, s := range strs {
		prod := big.NewInt(1)
		for i := 0; i < len(s); i++ {
			prod.Mul(prod, p.SetInt64(primes[s[i]-'a']))
		}
		// *big.Int can't be a map key, so use its exact big-endian bytes as a string.
		key := string(prod.Bytes())
		groups[key] = append(groups[key], s)
	}
	return collect(groups)
}

// 2. Sorted-string key.
func groupAnagramsSorted(strs []string) [][]string {
	groups := make(map[string][]string, len(strs))
	for _, s := range strs {
		b := []byte(s)
		slices.Sort(b)
		key := string(b)
		groups[key] = append(groups[key], s)
	}
	return collect(groups)
}

//  3. Count-array key. In Go, arrays are comparable, so [26]uint8 is a valid map key directly.
//     uint8 is enough because LeetCode 49 limits length to 100 (use uint16 if strings can exceed 255).
func groupAnagramsCount(strs []string) [][]string {
	groups := make(map[[26]uint8][]string, len(strs))
	for _, s := range strs {
		var cnt [26]uint8
		for i := 0; i < len(s); i++ {
			cnt[s[i]-'a']++
		}
		groups[cnt] = append(groups[cnt], s)
	}
	return collect(groups)
}

// 4. Hybrid (the Python winner): sort short strings, count long ones.
func groupAnagramsHybrid(strs []string) [][]string {
	groups := make(map[string][]string, len(strs))
	for _, s := range strs {
		var key string
		if len(s) <= 16 {
			b := []byte(s)
			slices.Sort(b)
			key = string(b)
		} else {
			var cnt [26]uint8
			for i := 0; i < len(s); i++ {
				cnt[s[i]-'a']++
			}
			key = string(cnt[:]) // always 26 bytes, so it can't match a short key (<=16 bytes)
		}
		groups[key] = append(groups[key], s)
	}
	return collect(groups)
}

func main() {
	tests := [][]string{
		{"eat", "tea", "tan", "ate", "nat", "bat"},               // expect 3 groups
		{strings.Repeat("a", 90), strings.Repeat("a", 89) + "b"}, // expect 2 groups
	}
	impls := []struct {
		name string
		fn   func([]string) [][]string
	}{
		{"primeBig", groupAnagramsPrimeBig},
		{"sorted", groupAnagramsSorted},
		{"count", groupAnagramsCount},
		{"hybrid", groupAnagramsHybrid},
	}
	for ti, t := range tests {
		for _, im := range impls {
			fmt.Printf("test %d  %-9s groups=%d\n", ti+1, im.name, len(im.fn(t)))
		}
	}
}
