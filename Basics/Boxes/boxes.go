package main

import (
	f "fmt"
	t "time"
)

func main() {

	f.Println("Current time : ", t.Now())

	var length int = 11
	var width int = 13
	f.Println(length * width)
	f.Println(2 * (length + width))
	width = 15 // Replace the underscore (_) with the updated value of width.
	f.Println(length * width)
	f.Println(2 * (length + width))

	Number := 19
	f.Println(Number)

	a := 23
	b := 20
	f.Print(a + b)

	length2 := 45
	width2 := 76
	areaRectangle := length2 * width2
	f.Print("The Area of the given rectangle is ")
	f.Print(areaRectangle)

	// constants :

	const PI = 3.1416

	var radius float32 = 8.9
	var areaCircle = PI * radius * radius
	f.Print("The Area of the given Circle is ")
	f.Print(areaCircle)

	var c string = "Code"
	var d string = "Chef"
	f.Print(c)
	f.Print(d)

	x := 5
	y := x
	z := y + 2
	f.Println(z)
}
