package main

import "fmt"

func main() {
	fmt.Print("Print on single line: ")
	fmt.Print(3 + 4)
	fmt.Print(2 + 1)
	fmt.Println("Print on multiple lines:")
	fmt.Println(3 + 4)
	fmt.Println(2 + 1)

	// Arithmetic Operators

	fmt.Println("Rectangle: area, perimeter:")
	fmt.Println(11 * 13)
	fmt.Println(2 * (11 + 13))

	fmt.Println("Hello")
	fmt.Print("World")

	fmt.Println(9 - 2)
	fmt.Println(30 / 5) // 6

	fmt.Println(42 / 4) // 10

	animal1 := "cat"
	animal2 := "dog"

	// Add your code below:
	fmt.Printf("Are you a %v or a %v person?", animal1, animal2)
}
