//Bus Seat Numbering

/*
There is a bus with 30 seats. The seats are numbered from 1 to 30, and the numbering is
as depicted below:

Lower Deck : 1 to 15 seats
Upper Deck : 16 to 30 seats

Lower Deck : Single Seats : 11 to 15
Upper Deck : Single Seats : 26 to 30

classify if a seat is one of these 4 types
Lower Single, Lower Double, Upper Single, Upper Double

input:
5
6
28
16
13
10

output:
Lower Double
Upper Single
Upper Double
Lower Single
Lower Double
*/

package main

import "fmt"

// clean code : modular approach
func classifySeat(n int) string {
	deck := "Lower"
	if n > 15 {
		deck = "Upper"
	}

	// Lower Single: 11-15, Upper Single: 26-30
	seatType := "Double"
	if (n >= 11 && n <= 15) || (n >= 26 && n <= 30) {
		seatType = "Single"
	}

	return fmt.Sprintf("%s %s", deck, seatType)
}

func main() {
	var t int
	fmt.Scan(&t)

	for i := 0; i < t; i++ {
		var n int
		fmt.Scan(&n)

		// incorrect

		/*
				    lower := false  // true: lower, false: upper
				    single := true // true: single, false: double

				    if n < 16 {
				        lower = true
				        if n < 10 {
				            single = false
				        }
				        else{
				            single = true
				        }
				    }
				    else
				    {
				        lower = false
				        if n > 25 {
				            single = true
				        }
				        else{
				            single = false
				        }
				    }

			        var result string = ""

			        if lower {
			            result += "Lower"
			            if single {
			                result += "Single"
			            }
			            else {
			                result += "Double"
			            }
			        }
			        else {
			            result += "Upper"
			            if single {
			                result += "Single"
			            }
			            else {
			                result += "Double"
			            }
			        }

			        fmt.Println(result)
		*/

		// Directly check the ranges based on the problem editorial
		/*
			if n >= 1 && n <= 10 {
				fmt.Println("Lower Double")
			} else if n >= 11 && n <= 15 {
				fmt.Println("Lower Single")
			} else if n >= 16 && n <= 25 {
				fmt.Println("Upper Double")
			} else if n >= 26 && n <= 30 {
				fmt.Println("Upper Single")
			}
		*/

		result := classifySeat(n)
		fmt.Println(result)
	}
}
