package main

import (
	"fmt"
	"math"
)

// Shape defines the common behavior for geometric shapes.
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Concrete struct definitions for shapes
type Circle struct {
	radius float64
}

type Rectangle struct {
	length, width float64
}

type Square struct {
	side float64
}

type Triangle struct {
	base, height, a, b, c float64
}

// Circle implementation
func (c Circle) Area() float64 {
	return math.Pi * c.radius * c.radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.radius
}

// Square implementation
func (s Square) Area() float64 {
	return s.side * s.side
}

func (s Square) Perimeter() float64 {
	return 4 * s.side
}

// Rectangle implementation
func (r Rectangle) Area() float64 {
	return r.length * r.width
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.length + r.width)
}

// Triangle implementation
func (t Triangle) Area() float64 {
	return 0.5 * t.base * t.height
}

func (t Triangle) Perimeter() float64 {
	return t.a + t.b + t.c
}

// Media interface and types
type Media interface {
	Play()
}

type Audio struct {
	duration int
}

type Video struct {
	frameRate int
}

func (a Audio) Play() {
	fmt.Printf("Playing audio for %d seconds\n", a.duration)
}

func (v Video) Play() {
	fmt.Printf("Playing video at %d fps\n", v.frameRate)
}

// Vehicle interface and implementations
type Vehicle interface {
	CalculateRentalCost() int
}

type Car struct {
	hours int
	miles int
}

func (c Car) CalculateRentalCost() int {
	const hourlyRate = 10
	const mileageRate = 5
	return (c.hours * hourlyRate) + (c.miles * mileageRate)
}

type Scooter struct {
	hours int
}

func (s Scooter) CalculateRentalCost() int {
	const hourlyRate = 5
	return s.hours * hourlyRate
}

func PrintRentalCost(v Vehicle) {
	fmt.Printf("Rental Cost: $%d\n", v.CalculateRentalCost())
}

func main() {
	var shape Shape
	var area, perimeter float64

	// Circle
	fmt.Println("Shape = Circle")
	shape = Circle{radius: 10}
	area = shape.Area()
	perimeter = shape.Perimeter()
	fmt.Printf("area = %.2f\n", area)
	fmt.Printf("perimeter = %.2f\n\n", perimeter)

	// Square
	fmt.Println("Shape = Square")
	shape = Square{side: 4}
	area = shape.Area()
	perimeter = shape.Perimeter()
	fmt.Printf("area = %.2f\n", area)
	fmt.Printf("perimeter = %.2f\n\n", perimeter)

	// Rectangle
	fmt.Println("Shape = Rectangle")
	shape = Rectangle{length: 3, width: 2}
	area = shape.Area()
	perimeter = shape.Perimeter()
	fmt.Printf("area = %.2f\n", area)
	fmt.Printf("perimeter = %.2f\n\n", perimeter)

	// Triangle
	fmt.Println("Shape = Triangle")
	shape = Triangle{base: 12, height: 10, a: 20, b: 10, c: 10}
	area = shape.Area()
	perimeter = shape.Perimeter()
	fmt.Printf("area = %.2f\n", area)
	fmt.Printf("perimeter = %.2f\n\n", perimeter)

	// Vehicles
	fmt.Println("--- Vehicle Rentals ---")
	var vehicle Vehicle

	vehicle = Car{hours: 2, miles: 4}
	PrintRentalCost(vehicle)

	vehicle = Scooter{hours: 3}
	PrintRentalCost(vehicle)

	/*
		3 options of discount:
		NoDiscount
		PercentageDiscount
		FixedAmountDiscount
	*/

	//discount := NoDiscount{}
	discount := PercentageDiscount{percent: 10}
	//discount := FixedAmountDiscount{amount: 20}
	store := Store{discountType: discount}

	initialPrice := 100.0
	store.printDiscountedPrice(initialPrice)

	// type switches
	/*
		switch v := vehicle.(type) {
		case Car:
			fmt.Println("Handling a car of model:", v.model)
		case Bike:
			fmt.Println("Handling a bike of color:", v.color)
		default:
			fmt.Println("Unknown vehicle type")
		}
	*/

	fmt.Println("** Perform a type assertion ")

	var mediaPlayer Media = Video{frameRate: 24}

	// Perform a type assertion
	if a, ok := mediaPlayer.(Audio); ok {
		fmt.Println("This is an audio media with duration:", a.duration)
	} else {
		fmt.Println("This media is not audio.")
	}

	fmt.Println("*** Use a type switch to handle different types")

	// Use a type switch to handle different types
	switch v := mediaPlayer.(type) {
	case Audio:
		fmt.Println("Handling audio with duration:", v.duration)
	case Video:
		fmt.Println("Handling video with frame rate:", v.frameRate)
	default:
		fmt.Println("Unknown media type")
	}

	fmt.Println("*** Athletes ***")

	var athlete Athlete = Human{}

	athlete.Walk()
	athlete.Run()

	fmt.Println("*** Notifiers ***")

	var notifier Notifier

	notifier = EmailNotifier{}
	notifier.Notify("Hello via Email!")

	notifier = SMSNotifier{}
	notifier.Notify("Hello via SMS!")
}

// Define the interface
type Discount interface {
	Apply(amount float64) float64
}

// Implementation 1: PercentageDiscount
type PercentageDiscount struct {
	percent float64
}

func (d PercentageDiscount) Apply(amount float64) float64 {
	return amount - (amount * d.percent / 100)
}

// Implementation 2: FixedAmountDiscount
type FixedAmountDiscount struct {
	amount float64
}

func (d FixedAmountDiscount) Apply(amount float64) float64 {
	return amount - d.amount
}

// Implementation 3: NoDiscount
type NoDiscount struct{}

func (d NoDiscount) Apply(amount float64) float64 {
	return amount
}

// Store struct that delegates to Discount
type Store struct {
	discountType Discount
}

// Function to use the Discount interface
func (s Store) printDiscountedPrice(amount float64) {
	fmt.Printf("Discounted Price: %.2f\n", s.discountType.Apply(amount))
}

func processData(data any) {
	switch v := data.(type) {
	case string:
		fmt.Println("Processing string:", v)
	case int:
		fmt.Println("Processing integer:", v*2)
	case bool:
		fmt.Println("Processing boolean:", !v)
	default:
		fmt.Println("Unknown type")
	}
}

type Athlete interface {
	Walker
	Runner
}

type Walker interface { // Interface for a walker
	Walk()
}

type Runner interface { // Interface for a runner
	Run()
}

type Human struct{} // Implement the interfaces in a concrete type

func (h Human) Walk() { // Implement the Walker interface
	fmt.Println("Human is walking.")
}

func (h Human) Run() { // Implement the Runner interface
	fmt.Println("Human is running.")
}

// Define behavior-focused and abstract interface
type Notifier interface {
	Notify(message string)
}

// Implement the interface in different ways
type EmailNotifier struct{}

func (e EmailNotifier) Notify(message string) {
	fmt.Println("Sending email with message:", message)
}

type SMSNotifier struct{}

func (s SMSNotifier) Notify(message string) {
	fmt.Println("Sending SMS with message:", message)
}

// Reminder: Interfaces are declared implicitly

/*
Go does not require an explicit declaration to implement an interface.
Go considers it implemented as long as a type has all the methods specified in the interface.
*/

// Best Practice: Programming to an Interface

/*
Programming to an interface rather than specific implementations
is a key practice in software development.
This practice encourages using generic interfaces instead of concrete types.

Some benefits of programming to an interface:

1. Adaptability: Keeps the code less dependent on specific implementations.
2. Code Reuse: Reduces complexity and duplication
3. Expansion and Flexibility: Enables easier updates and growth without major overhauls.

*/

// Type Assertions and Switching

/*
Type assertions and type switches are powerful tools in Go for handling
interfaces
Preview: Docs An interface is a set of method signatures.
 when we need to retrieve or verify the concrete type of an interface variable.

A type assertion provides a way to recover the concrete type from
an interface variable with the syntax x.(T), where x is the interface and
T is the type we assert.

There are two forms of type assertions:

Safe: value, ok := x.(T) returns a Boolean ok that checks
      if the assertion is successful, avoiding runtime panics.

Unsafe: value := x.(T) attempts to retrieve the type and will cause a panic
        if x is not of type T.

Note: Unsafe type assertions exist for situations where we are certain of the type of
    the interface at runtime, and we want to avoid the overhead of checking the type.
	However, they should be used with caution as they can lead to runtime panics
	if our assumption is incorrect.

Type switches extend this concept by allowing us to handle multiple types safely in a single action.
They are useful when our interface variable might represent more than one concrete type.

Best Practices: Keep Interfaces Small

Keeping interfaces in Go small, usually with just one or two methods,
makes them easier to handle and maintain.

Small interfaces offer several benefits:

Simplicity: They keep the system simple, letting developers add only what’s necessary.

Flexibility: They allow easy mixing and matching of features.

Composition: Larger, more complex interfaces can be built by combining smaller, simpler ones.

instead of creating a large interface for reading and writing data,
we can define smaller interfaces and then compose them

type Reader interface {
    Read()
}

type Writer interface {
    Write()
}

type ReadWriter interface {
    Reader
    Writer
}

This modular approach enables developers to combine these interfaces in various configurations.
Each type only needs to implement the methods that are relevant to its role.

Additionally, smaller interfaces improve the overall system by keeping its parts independent.

 Each part of the program only interacts with the interfaces it needs, reducing complexity.

decoupling : This separation helps when we need to change or replace parts of the program without disrupting other areas..

--------

Defining Interfaces:

Define a set of methods in an interface that different types can implement,
allowing them to be used interchangeably.

Implementing Interfaces:
Implement methods in an interface to implement an interface implicitly.

Receivers:
Value receivers allow reading data from a type. Pointer receivers also allow modifying data.

Using Interfaces: Apply interfaces to create flexible and reusable code.

Type Assertions and Switching:
Safely retrieve and verify the types of interface variables

Preview: Docs Variables are used to store values of specific data types in memory for later use.

Empty Interface: Use the empty interface to hold values of any type.

Keep Interfaces Small: Favor small, focused interfaces to keep code simple and modular.

Behavior Over Implementation:
Define interfaces based on actions rather than specific implementations.
*/
