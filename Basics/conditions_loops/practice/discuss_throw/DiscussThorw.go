// Discus Throw

/*
In discus throw, a player is given 3  throws and
the throw with the longest distance is regarded as their final score.

input:
3
10 15 8
32 32 32
82 45 54

output:
15
32
82
*/

package main

import "fmt"

// recursive approach
func max(x, y int) int {
	if x > y {
		return x
	}
	return y
}

func main() {

	var t int
	fmt.Scan(&t)

	for i := 0; i < t; i++ {
		var a, b, c int
		fmt.Scan(&a, &b, &c)
		var score int
		/*
		   if a > b {
		       if a > c {
		          score = a
		       }
		       else
		       {
		          score = c
		       }
		   }
		   else if b > c {
		       if b > a {
		          score = b
		       }
		       else
		       {
		          score = a
		       }
		   }
		   else
		   {
		       if c > a {
		           if c > b {
		               score = c
		           }
		           else{
		               score = b
		           }
		       }
		       else{
		           score = a
		       }
		   }
		*/
		score = max(a, max(b, c))
		fmt.Println(score)
	}
}
