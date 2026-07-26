package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/schollz/progressbar/v3"
)

func getPairs(vocab []string) map[string]int {
	pairs := make(map[string]int)
	for i := 0; i < len(vocab)-1; i++ {
		pair := vocab[i] + vocab[i+1]
		pairs[pair] += 1
	}

	return pairs
}

func getBestPair(pairs map[string]int) string {
	maxKey := ""
	maxVal := 0

	for k, v := range pairs {
		if v > maxVal {
			maxKey = k
			maxVal = v
		}
	}

	return maxKey
}

func mergeVocab(vocab []string, bestPair string) []string {
	newVocab := make([]string, 0)
	for i := 0; i < len(vocab); i++ {
		if i == len(vocab)-1 {
			newVocab = append(newVocab, vocab[i])
		} else {
			pair := vocab[i] + vocab[i+1]
			if pair != bestPair {
				newVocab = append(newVocab, vocab[i])
			} else {
				newVocab = append(newVocab, pair)
				i += 1
			}
		}
	}

	return newVocab
}

func main() {
	inputFileArgs := flag.String("input-file", "./data/preprocessed/test.txt", "input file")
	numMergesArgs := flag.Int("merges", 10, "number of merges")

	flag.Parse()

	content, err := os.ReadFile(*inputFileArgs)
	if err != nil {
		fmt.Printf("ERROR: Failed to read file: %s\n", err)
		return
	}

	vocab := make([]string, 0)
	for _, char := range string(content) {
		vocab = append(vocab, string(char))
	}

	// fmt.Println(vocab)
	bar := progressbar.Default(int64(*numMergesArgs))
	for range *numMergesArgs {
		bar.Add(1)
		pairs := getPairs(vocab)
		bestPair := getBestPair(pairs)
		vocab = mergeVocab(vocab, bestPair)
	}
	fmt.Println(vocab)
}
