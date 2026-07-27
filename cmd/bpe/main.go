package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/schollz/progressbar/v3"
)

type Pair struct {
	Left  uint32
	Right uint32
}

type Token struct {
	Value uint32
	Pair  Pair
}

func getPairs(tokensIn []Token) map[Pair]int {
	pairs := make(map[Pair]int)
	for i := 0; i < len(tokensIn)-1; i++ {
		pairs[Pair{tokensIn[i].Value, tokensIn[i+1].Value}] += 1
	}

	return pairs
}

func pairLess(a, b Pair) bool {
	if a.Left != b.Left {
		return a.Left < b.Left
	}
	return a.Right < b.Right
}

func getBestPair(pairs map[Pair]int) (Pair, int) {
	bestPair := Pair{0, 0}
	bestPairCount := 0

	for pair, count := range pairs {
		if count > bestPairCount ||
			(count == bestPairCount && pairLess(pair, bestPair)) {
			bestPair = pair
			bestPairCount = count
		}
	}

	return bestPair, bestPairCount
}

func appendVocabAndMergeTokens(vocab *[]Token, tokensIn []Token, bestPair Pair) []Token {
	tokenId := uint32(len(*vocab))
	*vocab = append(*vocab, Token{tokenId, bestPair})

	tokensOut := make([]Token, 0)
	for i := 0; i < len(tokensIn); i++ {
		if i == len(tokensIn)-1 {
			tokensOut = append(tokensOut, tokensIn[i])
		} else {
			pair := Pair{tokensIn[i].Value, tokensIn[i+1].Value}
			if pair.Left == bestPair.Left && pair.Right == bestPair.Right {
				tokensOut = append(tokensOut, Token{tokenId, pair})
				i += 1
			} else {
				tokensOut = append(tokensOut, tokensIn[i])
			}
		}
	}

	return tokensOut
}

func printTokens(tokens []Token) {
	for _, token := range tokens {
		if token.Value == token.Pair.Left {
			fmt.Printf("%c", rune(token.Value))
		} else {
			fmt.Printf("[%d]", token.Value)
		}
	}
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

	vocab := make([]Token, 0)
	for i := range 256 {
		vocab = append(vocab, Token{uint32(i), Pair{uint32(i), 0}})
	}

	// Base token, Token.Value == Token.Left
	tokens := make([]Token, 0)
	for _, char := range content {
		tokens = append(tokens, Token{uint32(char), Pair{uint32(char), 0}})
	}

	bar := progressbar.Default(int64(*numMergesArgs))
	for i := range *numMergesArgs {
		bar.Add(1)
		pairs := getPairs(tokens)
		bestPair, bestPairCount := getBestPair(pairs)
		if bestPairCount <= 1 {
			fmt.Printf("\nINFO: Can't be compressed further after %d merges\n", i+1)
			break
		}
		tokens = appendVocabAndMergeTokens(&vocab, tokens, bestPair)
	}
	printTokens(tokens)
}
