// Autore: Francesco Corrado

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	var input string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		input = scanner.Text()
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	p1(input)
	p2(input)
}

func p1(input string) {
	result := getDistance(input)
	fmt.Println("Result Part 1: ", result)
}

func p2(input string) {
	var ordered string
	values := make(map[string]int)
	priorityOrder := []string{"r", "v", "b", "g", "y", "o"}
	for i := range input {
		values[string(input[i])]++
	}
	for i := range priorityOrder {
		n := values[priorityOrder[i]]
		for range n {
			ordered = ordered + priorityOrder[i]
		}
	}
	result := getDistance(ordered)
	fmt.Println("Result Part 2: ", result)

}

func getDistance(path string) int {
	road := "roygbvroygbv"
	var currPos, endPos, totalPath int
	for i := range path {
		endPos = strings.Index(road[currPos:], string(path[i]))
		if endPos == 0 {
			endPos = 6
		}
		totalPath = totalPath + endPos
		currPos = currPos + endPos
		if currPos > 6 {
			currPos = currPos - 6
		}
	}
	return totalPath
}
