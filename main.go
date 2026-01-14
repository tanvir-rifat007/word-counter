package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	log.SetFlags(0)
	file, err := os.Open("./big.txt")

	if err != nil {
		log.Fatalf("error reading file : %s\n", err)

	}

	defer file.Close()

	wordCount := countWords(file)

	fmt.Printf("%d\n", wordCount)

	// wordCount := CountWords(content)

	// fmt.Printf("wordCount : %v\n", wordCount)

}

func countWords(file io.Reader) int {

	wordCount := 0

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		wordCount++

	}

	return wordCount

}
