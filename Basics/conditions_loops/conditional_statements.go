package main

import (
	"fmt"
	"strings"
)

func ask() int {
	var input int
	fmt.Print("I am thinking of a number between 1-100: ")
	// Get the input from the user

	fmt.Scan(&input)
	return input
}

func main() {

	fmt.Println("Eligible to Vote ?")

	Age := 25
	Vage := 18

	if Age >= Vage {
		fmt.Println("Old enough to vote!")
	} else {
		fmt.Println("Not old enough to vote.")
	}

	age := 18
	vage := 21

	if age < vage { // Insert {} before and after fmt.Println commands
		fmt.Println("Not old enough to vote.")
		fmt.Println("Wait for", (vage - age), "years")
	} else {
		fmt.Println("Old enough to vote!")
	}

	var r, b int
	r = 45
	b = 23
	if r > b {
		fmt.Println("Rob Scored higher marks than Bob.")
	} else if r == b {
		fmt.Println("Bob & Rob both scored the same")
	}

	ram := 24
	ketan := 32
	if ram > ketan {
		fmt.Println("Ram is heavier than Karan.")
	} else if ram < ketan {
		fmt.Println("Karan is heavier than Ram")
	} else {
		fmt.Println("Ram & Karan have the same weight!")
	}

	x := 15
	y := 35

	if x%7 == 0 && x%5 == 0 {
		fmt.Println("The number is divisible by both 5 & 7")
	} else {
		fmt.Println("The number is not divisible by both 5 & 7")
	}

	if y%7 == 0 && y%5 == 0 {
		fmt.Println("The number is divisible by both 5 & 7")
	} else {
		fmt.Println("The number is not divisible by both 5 & 7")
	}

	input := "Golang"

	str := "This is a Golang program"

	fmt.Println("input string :", str)

	fmt.Println("string contains :" + input + "? ")

	if strings.Contains(str, input) {
		fmt.Println("Yes")
		var idx int = strings.Index(str, input)
		fmt.Println("string "+input+" found at ", idx)
	}

	fmt.Println("Enter Values z w c")

	var z, w, c int // 5 3 2
	fmt.Scan(&z)
	fmt.Scan(&w)
	fmt.Scan(&c)
	if c > w || c > z {
		fmt.Println("PASS")
	} else {
		fmt.Println("FAIL")
	}

	fmt.Println("Enter Values z w c")

	fmt.Scan(&z) // 3 5 8
	fmt.Scan(&w)
	fmt.Scan(&c)
	if c > w || c > z {
		fmt.Print("PASS")
	} else {
		fmt.Print("FAIL")
	}

	fmt.Print("Switch Case for weekdays:")

	var day int
	fmt.Scan(&day)

	switch day {
	case 1:
		fmt.Println("Monday")
		break
	case 2:
		fmt.Println("Tuesday")
		break
	case 3:
		fmt.Println("Wednesday")
		break
	case 4:
		fmt.Println("Thursday")
		break
	case 5:
		fmt.Println("Friday")
		break
	case 6:
		fmt.Println("Saturday")
		break
	case 7:
		fmt.Println("Sunday")
		break
	}

	fmt.Println("for loop")

	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Println("Go")
	}

	fmt.Println("table of n")
	var m int
	fmt.Scan(&m)

	for i := 1; i < 11; i++ {
		//we use %d in fmt to display multiple variablesain single statement
		fmt.Printf("%d X %d = %d\n", m, i, m*i)
	}

	fmt.Println("Factorial")

	var num int
	var fact = 1

	fmt.Scan(&num)

	for a := 1; a <= num; a++ {
		fact = fact * a
	}

	fmt.Println("The factorial of the given number is:", fact)

	fmt.Println("Break")
	for i := 0; i <= 15; i = i + 1 {
		if i == 13 {
			break
		}
		fmt.Println(i)
	}

	x = 5
	for i := 0; i <= 12; i = i + 1 {
		if i == x {
			continue
		}
		fmt.Println(i)
	}

	var letters = [6]string{"C", "O", "D", "I", "N", "G"}
	for i := 0; i < 6; i++ {
		fmt.Println(i, "=", letters[i])
	}

	var nums = [8]int{10, 20, 30, 40, 50, 60, 70, 80}
	// Index is optional and hence declared by _
	for _, i := range nums {
		fmt.Println(i)
	}

	var fruits = [6]string{"banana", "apple", "cherry", "blueberry", "pear", "grapes"}

	fmt.Println("fruits containing letter a")

	//for i := 0; i < size; i = i+1 {
	for _, fruit := range fruits {
		if strings.Contains(fruit, "a") {
			fmt.Print(fruit, " ")
		}
	}

	fmt.Println("\nfruits ending with erry")

	for _, fruit := range fruits {
		if strings.HasSuffix(fruit, "erry") {
			fmt.Print(fruit + " ")
		}
	}

	fmt.Println("\n indexed vowels")

	vowels := []string{"A", "E", "I", "O", "U"}
	for index, value := range vowels {
		fmt.Println("Index:", index, "Value:", value)
	}

	candies := []string{"Jellybean", "Chocolate", "Gummies", "Licorice"}
	for index, candy := range candies {
		if candy == "Chocolate" {
			fmt.Println("I'll take candy number", index)
		}
	}

	fmt.Print("Bus Seat Numbering")

	//busSeatNumbering()

	// WRITE THE INDEFINITE LOOP CONTAINING THE ASK FUNCTION BELOW
	var guess int
	for guess != 56 { // while loop syntax
		guess = ask()
	}

	if guess == 56 {
		fmt.Println("You are correct! You may go through to the treasure!")
	}
}
