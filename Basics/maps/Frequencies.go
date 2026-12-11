package main

import (
	f "fmt"
	s "strings"
	u "unicode"
)

func computeFequency(sentence string) map[string]int32 {
	sentence = s.ToLower(sentence)
	sentence_runes := []rune(sentence)
	characters := s.Split(sentence, "")
	frequencies := make(map[string]int32)
	var i int16 = 0
	for _, char := range characters {
		if u.IsLetter(sentence_runes[i]) {
			frequencies[char]++
		}
		i++
	}
	return frequencies
}

func main() {
	var sentence1 string = "quick brown fox jumps over the lazy dog"
	var sentence2 string = "programming in golang is much easier than java, javascript, and Python"
	frequencies_sentence1 := computeFequency(sentence1)
	frequencies_sentence2 := computeFequency(sentence2)

	f.Println(sentence1)

	for letter, frequency := range frequencies_sentence1 {
		f.Println("letter:", letter, "frequency:", frequency)
	}

	f.Println(sentence2)

	for letter, frequency := range frequencies_sentence2 {
		f.Println("letter:", letter, "frequency:", frequency)
	}
}
