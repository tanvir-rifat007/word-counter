package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	log.SetFlags(0)
	content, err := os.ReadFile("./words.txt")

	if err != nil {
		log.Fatalf("error reading file : %s\n", err)

	}

	wordCount := CountWords(content)

	fmt.Printf("wordCount : %v\n", wordCount)

}

func CountWords(words []byte) int {

	if len(words) == 0 {

		return 0
	}
	wordCount := 0
	wasSpace := true

	for _, v := range words {

		isSpace := v == ' '
		if wasSpace && !isSpace {

			wordCount++
		}

		wasSpace = isSpace

	}

	return wordCount

}
