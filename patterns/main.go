package main

import (
	"fmt"
	"strings"
)

type Direction int

const (
	TopLeft Direction = iota
	TopRight
	BottomLeft
	BottomRight
)

func generate(limit int, direction Direction) string {

	var builder strings.Builder

	for i := 0; i < limit; i++ {
		for j := 0; j < limit; j++ {
			printHash := false

			switch direction {
			case TopLeft:
				printHash = j <= i
			case TopRight:
				printHash = j >= limit-i-1
			case BottomLeft:
				printHash = j < limit-i
			case BottomRight:
				printHash = j >= i
			}

			if printHash {
				builder.WriteString("#\t")
			} else {
				builder.WriteString("\t")
			}
		}
		builder.WriteString("\n")
	}

	return builder.String()
}

func main() {

	var limit int

	fmt.Print("Enter limit: ")
	fmt.Scanln(&limit)

	fmt.Println()
	fmt.Println("TOP LEFT:")
	fmt.Println(generate(limit, TopLeft))

	fmt.Println("TOP RIGHT:")
	fmt.Println(generate(limit, TopRight))

	fmt.Println("BOTTOM LEFT:")
	fmt.Println(generate(limit, BottomLeft))

	fmt.Println("BOTTOM RIGHT:")
	fmt.Println(generate(limit, BottomRight))
}
