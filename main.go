package main

import (
	"bufio"
	"bytes"
	"fmt"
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

	wordCount := countWordsInFile(file)

	fmt.Printf("%d\n", wordCount)

	// wordCount := CountWords(content)

	// fmt.Printf("wordCount : %v\n", wordCount)

}

func countWordsInFile(file *os.File) int {

	wordCount := 0

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)

	for scanner.Scan() {
		wordCount++

	}

	return wordCount

}

func countWords(words []byte) int {

	return len(bytes.Fields(words))

}
