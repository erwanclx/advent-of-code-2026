package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {

	part := flag.Int("part", 1, "part to run")
	flag.Parse()

	data, err := os.ReadFile("day2/input.txt")
	if err != nil {
		panic(err)
	}

	var pattern = []string{"r", "o", "y", "g", "b", "v"}
	patternIndexes := make(map[string]int)
	var split = strings.Split(string(data), "")
	sum := 0
	pos := 0

	switch *part {
	case 1:
		for index, letter := range pattern {
			patternIndexes[letter] = index
		}
		for _, letter := range split {
			var dest = patternIndexes[letter]
			dist := (dest - pos + 6) % 6
			if dist == 0 {
				dist = 6
			}

			sum += dist
			pos = dest
		}

		fmt.Println(sum)
	case 2:
		counts := make(map[string]int)
		for _, letter := range string(data) {
			counts[string(letter)]++
		}

		patternIndexes := make(map[string]int)
		for index, letter := range pattern {
			patternIndexes[letter] = index
		}

		result := ""

		for remaining := len(data); remaining > 0; remaining-- {
			bestDist := -1
			bestColor := ""

			for _, color := range pattern {
				if counts[color] == 0 {
					continue
				}

				dest := patternIndexes[color]

				dist := (dest - pos + 6) % 6
				if dist == 0 {
					dist = 6
				}

				if dist > bestDist {
					bestDist = dist
					bestColor = color
				}
			}

			result += bestColor
			counts[bestColor]--

			sum += bestDist
			pos = patternIndexes[bestColor]
		}
		fmt.Println(sum)
	}

}
