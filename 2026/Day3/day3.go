// Autore: Francesco Corrado

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	var input [][]string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		text := strings.Split(scanner.Text(), "")
		input = append(input, text)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	p1(input)
	p2(input)
}

func p1(area [][]string) {
	result := findSquare(area)
	fmt.Println("Result Part 1: ", result)
}

func p2(area [][]string) {
	var result int
	maxHeight := len(area)
	maxWidth := len(area[0])
	tree := "#"
	for r := range maxHeight {
		for c := range maxWidth {
			if area[r][c] == tree {
				for r1 := r + 1; r1 < maxHeight; r1++ {
					for c1 := c + 1; c1 < maxWidth; c1++ {
						if area[r1][c1] == tree {
							x := c1 - c
							y := r1 - r
							if r+x+y < maxHeight && c-y >= 0 {
								if area[r+x][c-y] == tree && area[r+x+y][c-y+x] == tree {
									result++
								}
							}
						}
					}
				}
			}
		}
	}
	result = result + findSquare(area)
	fmt.Println("Result Part 2: ", result)
}

func findSquare(area [][]string) int {
	var squares int
	maxHeight := len(area)
	maxWidth := len(area[0])
	tree := "#"
	for r := range maxHeight {
		for c := range maxWidth {
			if area[r][c] == tree {
				for i := c + 1; i < maxHeight; i++ {
					if area[r][i] == tree {
						dist := i - c
						if r+dist < maxHeight {
							if area[r+dist][c] == tree && area[r+dist][c+dist] == tree {
								squares++
							}
						}
					}
				}
			}
		}
	}
	return squares
}
