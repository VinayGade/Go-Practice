package main

import "fmt"

func main() {

	var arr1 = [3]int{1, 2, 3}
	arr2 := [5]int{4, 5, 6, 7, 8}

	fmt.Println(arr1)
	fmt.Println(arr2)

	num := [5]int{1, 2, 3, 4, 5}
	fmt.Println(num[2])

	// inferred lengths:
	var array1 = [...]int{1, 2, 3}
	array2 := [...]int{4, 5, 6, 7, 8}

	fmt.Println(array1)
	fmt.Println(array2)

	numarr1 := [5]int{}              //not initialized
	numarr2 := [5]int{1, 2}          //partially initialized
	numarr3 := [5]int{1, 2, 3, 4, 5} //fully initialized

	numarr1 = {10, 20 40, 80, 100}

	fmt.Println(numarr1)
	fmt.Println(numarr2)
	fmt.Println(numarr3)

	months := [4]string{"Jan", "Feb", " Dec", "Apr"}
	months[2] = "Mar"
	fmt.Println(months)
	fmt.Println(months[3])

	week := [4]string{"Monday", "Tuesday", "Wednesday", "Thursday"}
	fmt.Println(week[2])
	fmt.Println(week[3])

	myNumbers := [6]int{10, 20, 30, 40, 50, 60}
	fmt.Println(len(myNumbers))

	var playerScores [4]int
	fmt.Println(playerScores)
	// [0 0 0 0]

	triangleSides := [3]int{15, 26, 30}
	triangleAngles := [...]int{30, 60, 90}

	/*
		When creating an array with values, we can have the compiler determine the length automatically
	*/

	fmt.Println("Triangle Details: ")

	fmt.Println(triangleSides)
	fmt.Println(triangleAngles)

	fmt.Println("Array Slice: ")

	programmingLanguages := []string{"Go", "Java", "Python", "TypeScript", "Scala", "Rust", "C++", "Ruby", "C#"}

	mostPopular := programmingLanguages[:4]
	leastUsed := programmingLanguages[4:]
	fmt.Println("All programming languages:")
	fmt.Println(programmingLanguages)

	fmt.Println("Most Popular programming languages")
	fmt.Println(mostPopular)

	fmt.Println("Rarely Used programming languages")
	fmt.Println(leastUsed)

	fmt.Println("Array length and capacity")
	slice := []string{"Fido", "Fifi", "FruFru"}
	// The slice begins at length 3 and capacity 3
	fmt.Println(slice, len(slice), cap(slice))
	// [Fido Fifi FruFru] 3 3
	slice = append(slice, "FroFro")
	// After appending an element when the slice is at capacity
	// The slice will double in capacity, but increase its length by 1
	fmt.Println(slice, len(slice), cap(slice))
	// [Fido Fifi FruFru FroFro] 4 6

	myTutors := []string{"Kirsty", "Mishell", "Jose", "Neil"}
	fmt.Println(myTutors)
	myTutors = append(myTutors, "Alex")
	myTutors = append(myTutors, "Bob")
	fmt.Println(myTutors)
	fmt.Println(len(myTutors))
	fmt.Println(cap(myTutors))

	changeLastElement(myTutors, "Tom")
	fmt.Println(myTutors)

	changeFirstElement(myTutors, "Peter")
	fmt.Println(myTutors)

	arr := [6]int{5, 30, 40, 50, 75, 90}

	fmt.Println(arr)
	printFirstLastArray(arr)
	printFirstLastSlice(arr[:]) // Sliced the array to pass as []int

	changeFirst(arr[:], 10) // Sliced the array to pass as []int
	changeLast(arr[:], 100) // Sliced the array to pass as []int

	printFirstLastArray(arr)
	printFirstLastSlice(arr[:]) // Sliced the array to pass as []int

	fmt.Println(arr)
}

func printFirstLastArray(array [6]int) {
	fmt.Println("First", array[0])
	fmt.Println("Last", array[5])
}

func printFirstLastSlice(slice []int) {
	length := len(slice)
	if length > 0 {
		fmt.Println("First", slice[0])
		fmt.Println("Last", slice[length-1])
	}
}

// Changes to the array will only be local to the function// Changes to the slice parameter will be permanent
/*
func changeFirst(slice []int, value int) {
    if (len(slice) > 0) {
        slice[0] = value
    }
}*/

// Changes to the slice parameter will be permanent
func changeFirst(slice []int, value int) {
	if len(slice) > 0 {
		slice[0] = value
	}
}

func changeLast(slice []int, value int) {
	n := len(slice)
	if n > 0 {
		slice[n-1] = value
	}
}

func changeFirstElement(slice []string, value string) {
	if len(slice) > 0 {
		slice[0] = value
	}
}

func changeLastElement(slice []string, newName string) {
	if len(slice) > 0 {
		slice[len(slice)-1] = newName
	}
}
