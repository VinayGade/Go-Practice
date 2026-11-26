package main

import (
	"fmt"
)

/*
A struct (short for structure) is used to create a collection of members of different data types, into a single variable.

While arrays are used to store multiple values of the same data type into a single variable,
structs are used to store multiple values of different data types into a single variable.

A struct can be useful for grouping data together to create records.
*/

type Person struct {
	name   string
	age    int
	job    string
	salary int
}

func main() {

	var person1 Person
	var person2 Person

	person1.name = "Vinay Gade"
	person1.age = 32
	person1.job = "Software Engineer"
	person1.salary = 75000

	person2.name = "john Doe"
	person2.age = 54
	person2.job = "CEO"
	person2.salary = 2500000

	fmt.Println("Person 1 details : ")

	/*
		fmt.Println("Name: ", person1.name)
		fmt.Println("Age: ", person1.age)
		fmt.Println("Job: ", person1.job)
		fmt.Println("Salary: ", person1.salary)
	*/

	printPersonDetails(person1)

	fmt.Println("Person 2 details : ")

	// Access and print Pers2 info
	/*
		fmt.Println("Name: ", person2.name)
		fmt.Println("Age: ", person2.age)
		fmt.Println("Job: ", person2.job)
		fmt.Println("Salary: ", person2.salary)
	*/

	printPersonDetails(person2)
}

func printPersonDetails(person Person) {
	fmt.Println("Display Person Details :")
	fmt.Println("Name: ", person.name)
	fmt.Println("Age: ", person.age)
	fmt.Println("Job: ", person.job)
	fmt.Println("Salary: ", person.salary)
}
