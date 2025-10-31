package main

import (
	"fmt"
	"sort"
)

func main() {
	input := "AABBBCCCC"

	runeMap := make(map[rune]uint)
	for _, r := range input {
		_, prs := runeMap[r]
		if prs {
			runeMap[r]++
		} else {
			runeMap[r] = 1
		}
	}

	fmt.Println("Map: ", runeMap)

	var nodeSlice []Node
	for k, v := range runeMap {
		nodeSlice = append(nodeSlice, Node{val: v, char: k})
	}

	sort.Slice(nodeSlice, func(i int, j int) bool {
		return nodeSlice[i].val > nodeSlice[j].val
	})

	fmt.Println("NodeArr: ", nodeSlice)

	if len(nodeSlice) == 0 {
		println("Error cant have 0 input")
		return
	}

	for len(nodeSlice) > 1 {
		smNode := nodeSlice[len(nodeSlice)-2:]
		nodeSlice = nodeSlice[:len(nodeSlice)-2]

		newRoot := &Node{val: smNode[0].val + smNode[1].val, LNode: &smNode[0], RNode: &smNode[1]}
		nodeSlice = append(nodeSlice, *newRoot)

		sort.Slice(nodeSlice, func(i int, j int) bool {
			return nodeSlice[i].val > nodeSlice[j].val
		})
	}

	fmt.Println("Tree: ", nodeSlice[0])
}

type Node struct {
	val   uint
	char  rune
	LNode *Node
	RNode *Node
}
