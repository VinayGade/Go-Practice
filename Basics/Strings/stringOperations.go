package main

import (
	"fmt"
	"strings"
)

func main() {
	num1 := "2"
	num2 := "3"
	fmt.Println(num1 + num2)

	var x string = "25"
	var y string = "69"
	fmt.Println(x + y)

	var language string = "Go 1.26"
	fmt.Println(language)

	fmt.Println(string(language[0]) + string(language[1]) + string(language[3]))

	txt := "NumeroTres"
	fmt.Println("The length of the word is: ", len(txt))

	// way 1
	var kilometersToMars int32

	kilometersToMars = 62100000

	// way 2
	var kilometers_To_Mars int32 = 62100000

	fmt.Println("Earths distance from mars = " + string(kilometersToMars) + " km")
	fmt.Println("Earth is " + string(kilometers_To_Mars) + "km away from mars...s")

	var numOfFlavors int
	// Assign a value for numOfFlavors below:
	numOfFlavors = 57

	fmt.Println(numOfFlavors)

	// Declare flavorScale below:
	var flavorScale float32 = 5.8
	fmt.Println(flavorScale)

	// Define a string variable
	// called favoriteSnack
	var favoriteSnack string

	// Assign a value to
	// favoriteSnack
	favoriteSnack = "Pasta"

	// Print out the message
	// "My favorite snack is "
	// followed by the value in
	// favoriteSnack
	fmt.Println("My favorite snack is " + favoriteSnack)

	/*
		var statement string = "Go Programming is very easy."
		fmt.Println(string(len(statement)))
	*/

	var classTime uint32
	var averageGrade float32
	var teacherName string
	var isPassFail bool

	fmt.Println(classTime)    // Prints 0
	fmt.Println(averageGrade) // Prints 0
	fmt.Println(teacherName)  // Doesn't print anything
	fmt.Println(isPassFail)   // Prints false

	var emptyInt int8

	var emptyFloat float32

	var emptyString string

	fmt.Println(emptyInt, emptyFloat, emptyString)

	// Inferring Types
	nuclearMeltdownOccurring := true
	radiumInGroundWater := 4.521
	daysSinceLastWorkplaceCatastrophe := 0
	externalMessage := "Everything is normal. Keep calm and carry on."

	var nuclearMeltdownOccurring2 = true
	var radiumInGroundWater2 = 4.521
	var daysSinceLastWorkplaceCatastrophe2 = 0
	var externalMessage2 = "Everything is normal. Keep calm and carry on."

	fmt.Println(nuclearMeltdownOccurring)
	fmt.Println(radiumInGroundWater)
	fmt.Println(daysSinceLastWorkplaceCatastrophe)
	fmt.Println(externalMessage)

	fmt.Println(nuclearMeltdownOccurring2)
	fmt.Println(radiumInGroundWater2)
	fmt.Println(daysSinceLastWorkplaceCatastrophe2)
	fmt.Println(externalMessage2)

	// Define daysOnVacation using := below:
	daysOnVacation := 7

	// Define hoursInDay using var and = below:
	var hoursInDay = 24

	fmt.Println("You have spent", daysOnVacation*hoursInDay, "hours on vacation.")

	var timesWeWereFooled int   // 64 bit signed
	var foolishGamesPlayed uint // 32 bit unsigned

	consolationPrizes := 2 // int

	fmt.Println(timesWeWereFooled)
	fmt.Println(foolishGamesPlayed)
	fmt.Println(consolationPrizes)

	var basketTotal float64
	carrotPrice := 0.75

	basketTotal = basketTotal + carrotPrice
	fmt.Println(basketTotal) // Prints: 0.75

	spinachPrice := 1.50
	basketTotal += spinachPrice
	fmt.Println(basketTotal) // Prints: 2.25

	coolSneakers := 65.99
	niceNecklace := 45.50

	// Define taxCalculation here
	var taxCalculation float64

	// Add coolSneakers to taxCalculation
	taxCalculation += coolSneakers

	// Add niceNecklace to taxCalculation
	taxCalculation += niceNecklace

	// Compute the NYC sales tax
	// 8.875% of the purchase here:
	// sales_Tax = 0.08875
	taxCalculation *= 0.08875

	fmt.Println("Multiple Variable Declaration")
	quote, fact := "Bears, Beets, Battlestar Galactica", true
	fmt.Println(quote) // Prints: Bears, Beets, Battlestar Galactica
	fmt.Println(fact)  // Prints: true

	fmt.Println(coolSneakers)
	fmt.Println(niceNecklace)
	fmt.Println(taxCalculation)

	// Define magicNum and powerLevel below:
	var magicNum, powerLevel int32

	magicNum, powerLevel = 2048, 9001
	fmt.Println("magicNum is:", magicNum, "powerLevel is:", powerLevel)

	// Define amount and unit below:
	amount, unit := 10, "doll hairs"

	fmt.Println(amount, unit, ", that's expensive...")

	var congrats string
	congrats = "Congratulations"
	congrats += "!!!"
	fmt.Println(congrats)

	var challenge string = "What else can you do?"
	fmt.Println(challenge)

	reminder := "Pratice is important!"
	fmt.Println(reminder)

	word := "Programming"
	fmt.Println("word=" + word)
	fmt.Println("word[2] = " + string(word[2]))
	fmt.Println("word[4] = " + string(word[4]))

	word = "codechef"
	fmt.Println("word=" + word)
	fmt.Println("word[2] = " + string(word[2])) // Output: d
	fmt.Println("word[4] = " + string(word[4])) // Output: c

	fmt.Println("Changing Characters in a String")

	mystring := "chaf"
	copy := []rune(mystring)
	fmt.Println("mystring = " + mystring)

	string1 := "tenet"
	rev := ""
	flag := true
	chars := []rune(string1)
	var n int = len(chars)

	// 2 - Pointers approach
	for i, j := 0, n-1; i < n && j >= 0; i, j = i+1, j-1 {
		rev += string(chars[j])
		if chars[i] != chars[j] {
			flag = false
		}
	}

	// stringbuilder efficient appraoch

	fmt.Println("String : ", string1)
	fmt.Println("Reverse of String : ", rev)
	fmt.Println("string is palindrome ?", flag)

	copy[2] = 'e'
	mystring = string(copy)
	fmt.Println("mystring = " + mystring)

	fmt.Println("String operations")

	var website string = "geeksforgeeks"

	counte := strings.Count(website, "e")

	fmt.Println("string: ", website)

	fmt.Println("count e in string: ", counte)

	prefix := "Pine"
	suffix := "apple"

	fmt.Println("Join: ", strings.Join([]string{prefix, suffix}, ""))

	fruit1 := "apple"
	fruit2 := "Pineapple"

	fmt.Println(fruit2, " contains ", fruit1, " ? ", strings.Contains(fruit2, fruit1))

	best_fruit := "watermelon"
	start := "musk"

	fmt.Println("The Best Fruit", best_fruit)

	best_fruit = strings.Replace(best_fruit, "water", start, 1)

	fmt.Println("The Best Fruit is replaced to ", best_fruit)

	// google => doodle

	s1 := "google"

	s2 := strings.Replace(s1, "g", "d", 1)
	s2 = strings.Replace(s1, "g", "d", -1)

	fmt.Println(s1, " ", s2)

	sport := "FiFa"

	fmt.Println("Most famous sport :", strings.ToUpper(sport))

	avenger := "Thor"
	fmt.Println(strings.Repeat(avenger, 5))

	statement := "To be or not to be"
	words := strings.Split(statement, " ")

	fmt.Println("Statement: ", statement)

	fmt.Println("words in the Statement: ")

	for _, word := range words {
		fmt.Print(word + ", ")
	}

}
