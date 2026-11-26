package practice

import "fmt"

// https://www.codechef.com/practice/course/logical-problems/DIFF1000/problems/DRUNKALK?tab=statement

/*

Codechef : Drunk Alcoholic

Faizal is very sad after finding out that he is responsible for Sardar's death.
He tries to drown his sorrows in alcohol and gets very drunk.
Now he wants to return home but is unable to walk straight.
For every 3 steps forward, he ends up walking one step backward.
Formally in the 1st second he moves 3 steps forward and
in the 2nd second he moves 1 step backward
in the 3rd second he moves 3 step forward
in the 4th second he moves 1 step backward and so on ...

How far from his initial position will Faizal be after k seconds have passed?
Assume that Faizal's initial position is 0

input:

3
5
11
23

output:

7
13
25

explaination

second    forward    backward    position

1          +3                    3
2                       -1       2
3          +3                    5
4                       -1       4
5          +3                    7

*/

func findPosition(k int) int {
	position := 0

	for x := 0; x < k; x++ {
		if x%2 == 0 {
			position += 3
		} else {
			position -= 1
		}
	}
	return position
}

func main() {

	var t int
	fmt.Scan(&t)

	for i := 0; i < t; i++ {
		var k int
		fmt.Scan(&k)
		pos := findPosition(k)
		fmt.Println(pos)
	}
}
