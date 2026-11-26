package main

import (
	"fmt"
)

func main() {

	menu := []string{"Hamburgers", "Cheeseburgers", "Fries"}

	fmt.Println("The menu:")
	// WRITE LOOP GOING THROUGH MENU BELOW THIS LINE
	for index, menu_item := range menu {
		fmt.Println(index, menu_item)
	}

	addressBook := map[string]string{
		"John":   "12 Main St",
		"Janet":  "56 Pleasant St",
		"Jordan": "88 Liberty Ln",
	}

	fmt.Println("Address Book")

	for key, value := range addressBook {
		fmt.Println("Name:", key, "Address:", value)
	}

	// Create a simple contact list.
	contacts := map[string]int{
		"Joe":    2126778723,
		"Angela": 4089978763,
		"Shawn":  3143776876,
		"Terell": 5026754531,
	}

	fmt.Println("Phone Book")

	// Print out all the contacts
	fmt.Println(contacts)

	orders := map[string]string{
		"John":   "Cheeseburgers",
		"Janet":  "Hamburgers",
		"Jordan": "Fries",
	}
	// A late order
	orders["James"] = "Chicken Sandwich"

	fmt.Println("\nThe friend's orders:")

	for name, order := range orders {
		fmt.Println(name, "wants some", order)
	}

	fmt.Println("Phone Book")

	phoneBook := map[string]string{
		"Tom Hanks":   "8706520319",
		"Peter Theil": "8746091285",
		"Alex Smith":  "7219905186",
	}

	for person, phone := range phoneBook {
		fmt.Println("Person Name:", person, "Phone:", phone)
	}

	fmt.Println("Orders:")

	ordersMap := make(map[string]float32)
	fmt.Println(ordersMap)

	donuts := map[string]int{
		"frosted":   10,
		"chocolate": 15,
		"jelly":     8,
	}

	fmt.Println(donuts)

	firstChoice := donuts["frosted"]
	fmt.Println(firstChoice)

	secondChoice, status := donuts["bavarian cream"] // key not present in map
	fmt.Println(secondChoice)
	fmt.Println(status)

	if status {
		fmt.Println(secondChoice)
	} else {
		fmt.Println("We do not sell that donut!")
	}

	donuts["glazed"] = 12
	fmt.Println(donuts["glazed"])

	var count int = len(donuts)
	fmt.Println(count)

	donuts["jelly"] = 3
	fmt.Println(donuts)

	// removing entries from the map

	delete(donuts, "chocolate")

	count = len(donuts)
	fmt.Println(count)

	fmt.Println(donuts)

	arr := [20]int{10, 20, 100, 40, 80, 50, 100, 40, 80, 10, 40, 50, 100, 10, 40, 80, 100, 80, 50}

	fmt.Println("Numbers")

	fmt.Println(arr)

	// identify frequency of each element in arr
	frequencies := make(map[int]int) // inintialized an empty map with int keys and int values

	for _, num := range arr {
		f, present := frequencies[num]
		if present {
			f++
			frequencies[num] = f
		} else {
			frequencies[num] = 1
		}
	}

	fmt.Println("Number-Frequencies :")

	for number, frequency := range frequencies {
		fmt.Println(number, ", Frequency = ", frequency)
	}
}
