package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	inputFileArgs := flag.String("input-file", "./data/test.txt", "input file")
	outputFileArgs := flag.String("output-file", "./data/preprocessed/test.txt", "output file")

	flag.Parse()

	inputFile, err := os.Open(*inputFileArgs)
	if err != nil {
		fmt.Printf("ERROR: Failed to read file: %s\n", err)
		return
	}
	defer inputFile.Close()

	outputFile, err := os.Create(*outputFileArgs)
	if err != nil {
		fmt.Printf("ERROR: Failed to read file: %s\n", err)
		return
	}
	defer outputFile.Close()

	scanner := bufio.NewScanner(inputFile)
	writer := bufio.NewWriter(outputFile)
	for scanner.Scan() {
		trimmedText := strings.Trim(scanner.Text(), " ")
		if len(trimmedText) != 0 {
			_, err := writer.WriteString(trimmedText + " ")

			if err != nil {
				fmt.Printf("ERROR: Error writing line: %s\n", err)
				return
			}
		}
	}

	err = scanner.Err()
	if err != nil {
		fmt.Printf("ERROR: Error reading file: %s\n", err)
	}

	err = writer.Flush()
	if err != nil {
		fmt.Printf("ERROR: Error flushing buffer: %s\n", err)
	}
}
