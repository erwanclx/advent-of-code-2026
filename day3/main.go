package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

type Pos struct {
	X    int
	Y    int
	Tree bool
}

func main() {

	part := flag.Int("part", 1, "part to run")
	flag.Parse()

	data, err := os.ReadFile("day3/input.txt")
	if err != nil {
		panic(err)
	}

	switch *part {
	case 1:
		var rows = strings.Split(string(data), "\n")
		forest := [][]bool{}

		for _, row := range rows {
			row = strings.TrimRight(row, "\r")

			line := []bool{}

			for _, element := range strings.Split(row, "") {
				var isTree bool

				if element == "#" {
					isTree = true
				} else {
					isTree = false
				}

				line = append(line, isTree)
			}

			forest = append(forest, line)
		}

		counter := 0

		for row := 0; row < len(forest); row++ {
			for col := 0; col < len(forest[row]); col++ {
				if !forest[row][col] {
					continue
				}

				for dist := 1; row+dist < len(forest) && col+dist < len(forest[row]); dist++ {
					if isSquare(forest, row, col, dist) {
						counter++
					}
				}
			}
		}

		fmt.Println(counter)

	}
}

func isSquare(forest [][]bool, row int, col int, dist int) bool {
	if row+dist >= len(forest) || col+dist >= len(forest[row]) {
		return false
	}

	return forest[row][col] &&
		forest[row][col+dist] &&
		forest[row+dist][col] &&
		forest[row+dist][col+dist]
}
