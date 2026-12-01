// Autore: Francesco Corrado

package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	var input []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		text := strings.Split(scanner.Text(), " ")
		input = append(input, text...)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	p1(input)
	p2(input)
}

func p1(input []string) {
	var values []int
	ids := make(map[string]int)
	for i := range input {
		ids[input[i]]++
	}
	for range 3 {
		values = append(values, maxFrequency(ids))
	}
	fmt.Println("Result Part 1: ", values[0]*values[1]*values[2])
}

func p2(input []string) {
	var keys []string
	var values []int
	ids := make(map[string]int)
	for i := range input {
		ids[input[i]]++
	}
	for k, v := range ids {
		keys = append(keys, k)
		values = append(values, v)
	}
	result := 1
	for range 3 {
		pos := slices.Index(values, slices.Min(values))
		num, _ := strconv.Atoi(keys[pos])
		result = result * num
		keys = slices.Delete(keys, pos, pos+1)
		values = slices.Delete(values, pos, pos+1)
	}
	fmt.Println("Result Part 2: ", result)
}

func maxFrequency(m map[string]int) int {
	var max string
	var maxFreq int
	for k, v := range m {
		if v > maxFreq {
			maxFreq = v
			max = k
		}
	}
	delete(m, max)
	val, _ := strconv.Atoi(max)
	return val
}
