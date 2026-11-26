package main

import "fmt"

func main() {

	/*
		The Scan() function receives the user input in raw format as space-separated values and
		stores them in the variables. Newlines count as spaces.
	*/

	fmt.Println("Basic IO Operations")

	fmt.Println("Enter any number = ")
	var t int
	fmt.Scan(&t)
	fmt.Println("Your number is: ", t)

	var a, b int
	var sum, diff int

	fmt.Println("Enter values of a and b:")
	fmt.Scan(&a)
	fmt.Scan(&b)

	sum = a + b
	diff = a - b

	fmt.Println("Sum is: ", sum)
	fmt.Println("Difference is: ", diff)

	fmt.Println("Enter values of x and y:")
	var x, y int
	fmt.Scan(&x, &y)
	w := x + 2
	z := w + y
	fmt.Println(z)

	fmt.Println("Find the Area of any rectangle")

	fmt.Println("Enter values of length and width:")
	var length, width int
	fmt.Scan(&length)
	fmt.Scan(&width)
	//var area int = length * width

	area := length * width
	fmt.Println("Area of the rectangle is:", area)

	var number int
	var square int
	var cube int

	fmt.Println("Enter number:")
	fmt.Scan(&number)
	square = number * number
	cube = number * number * number
	fmt.Println("Square is:", square)
	fmt.Println("Cube is:", cube)

	fmt.Println("Mile to Kilometer Convertor:")
	fmt.Println("Enter distance in miles:")

	var mile int
	var km int
	fmt.Scan(&mile)
	km = int(1.60 * float64(mile))
	fmt.Print(km)
	fmt.Print(" Kilometers")

	var i, j int

	fmt.Print("Type two numbers i, j: ")
	fmt.Scan(&i, &j)
	fmt.Println("Your numbers are:", i, "and", j)

	/*
		The Scanln() function is similar to Scan(),
		but it stops scanning for inputs at a newline (at the press of the Enter key.).
	*/
	var u, v int

	fmt.Print("Type two numbers u, v: ")
	fmt.Scanln(&u, &v)
	fmt.Println("Your numbers are:", u, "and", v)

	var m, n int

	// Scanf() function receives the inputs and stores them based on the determined formats
	// for its arguments.
	fmt.Print("Type two numbers m, n: ")
	fmt.Scanf("%v %v", &m, &n)
	fmt.Println("Your numbers are:", m, "and", n)

}
