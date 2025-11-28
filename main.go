package main

import (
	"fmt"

	"github.com/JolloDede/go_huffman/internal"
)

func main() {
	input := "AABBBCCCC"
	inputBytes := []byte(input)

	symbolFrequencys := createFrequencyMap(inputBytes)
	fmt.Println("Map: ", symbolFrequencys)

	rootNode := internal.CreateTree(symbolFrequencys)
	fmt.Println("Frequency: ", rootNode.Frequency)

	byteEncodingLookup := createByteEncodingLookup(rootNode)
	println(byteEncodingLookup[66])

	println(EncodeInputWithLookup(inputBytes, byteEncodingLookup))
}

func createFrequencyMap(input []byte) map[byte]uint {
	byteCount := make(map[byte]uint)
	for _, r := range input {
		_, prs := byteCount[r]
		if prs {
			byteCount[r]++
		} else {
			byteCount[r] = 1
		}
	}
	return byteCount
}

func createByteEncodingLookup(node *internal.Node) map[byte]string {
	lookup := make(map[byte]string)
	currentEncoding := ""

	var recursivelyCreateLookup func(node *internal.Node)
	recursivelyCreateLookup = func(node *internal.Node) {
		if node.Symbol == 0 {
			currentEncoding += "0"
			recursivelyCreateLookup(node.LeftNode)
			currentEncoding = currentEncoding[:len(currentEncoding)-1]
			currentEncoding += "1"
			recursivelyCreateLookup(node.RightNode)
			currentEncoding = currentEncoding[:len(currentEncoding)-1]
		} else {
			lookup[node.Symbol] = currentEncoding
		}
	}

	recursivelyCreateLookup(node)
	return lookup
}

func EncodeInputWithLookup(input []byte, lookup map[byte]string) string {
	output := ""
	for _, char := range input {
		output += " " + lookup[char]
	}

	return output
}
