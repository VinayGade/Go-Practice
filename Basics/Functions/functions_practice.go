package main

import (
	f "fmt"
	"math"
	"time"
)

func multiplier(x, y int32) int32 { // both x and y are of type int32
	return x * y
}

func divide(x, y int32) int32 { // both x and y are of type int32
	return x / y
}

// Add "string" as the return type of this function
func isItLateInNewYork() string {
	var lateMessage string // local variable
	t := time.Now()
	tz, _ := time.LoadLocation("America/New_York") // timezone
	nyHour := t.In(tz).Hour()
	if nyHour < 5 {
		lateMessage = "Goodness it is late"
	} else if nyHour < 16 {
		lateMessage = "It's not late at all!"
	} else if nyHour < 19 {
		lateMessage = "I guess it's getting kind of late"
	} else {
		lateMessage = "It's late"
	}
	return lateMessage
}

// Update marsYear so that it takes earthYears
// As a parameter
func computeMarsYears(earthYears int) int {
	// Remove earthYears definition within marsYear

	earthDays := earthYears * 365
	marsYears := earthDays / 687
	return marsYears
}

func specialComputation(x float64) float64 {
	return math.Log2(math.Sqrt(math.Tan(x)))
}

func calculateTaxes(revenue, deductions, credits float64) float64 {
	defer f.Println("Taxes Calculated!")
	taxRate := .06143
	f.Println("Calculating Taxes")
	if deductions == 0 || credits == 0 {
		return revenue * taxRate
	}
	taxValue := (revenue - (deductions * credits)) * taxRate
	if taxValue >= 0 {
		return taxValue
	} else {
		return 0
	}
}

func queryDatabase(query string) string {
	var result string
	connectDatabase()
	// Add deferred call to disconnectDatabase() here

	if query == "SELECT * FROM coolTable;" {
		result = "NAME|DOB\nVincent Van Gogh|March 30, 1853"
	}
	f.Println(result)
	defer disconnectDatabase()
	return result
}

func connectDatabase() {
	f.Println("Connecting to the database.")
}

func disconnectDatabase() {
	f.Println("Disconnecting from the database.")
}

func main() {
	var x int32 = 10
	var y int32 = 20
	var product int32
	product = multiplier(x, y)
	f.Println(product)

	var a, b, division int32
	a = 100
	b = 20
	division = divide(a, b)
	f.Println(division)

	var nyLate string
	nyLate = isItLateInNewYork()
	f.Println(nyLate)

	myAge := 33

	// Call `marsYear` with `myAge`
	myMartianAge := computeMarsYears(myAge)
	f.Println(myMartianAge)

	var s, t, u, v float64
	s = .0214
	t = 1.02
	u = 0.312
	v = 4.001

	// Replace the following four lines with specialComputation()
	s = specialComputation(s)
	t = specialComputation(t)
	u = specialComputation(u)
	v = specialComputation(v)

	f.Println(s, t, u, v)

	queryDatabase("SELECT * FROM coolTable;")

}
