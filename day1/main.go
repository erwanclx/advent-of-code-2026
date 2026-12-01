package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Crates struct {
	Id    int
	Count int
}

func main() {
	data, err := os.ReadFile("day1/input.txt")
	if err != nil {
		panic(err)
	}

	counts := map[int]int{}
	for _, line := range strings.Fields(string(data)) {
		value, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		counts[value] += 1
	}

	CratesSlice := []Crates{}

	for id, count := range counts {
		CratesSlice = append(CratesSlice, Crates{
			Id:    id,
			Count: count,
		})
	}

	sort.Slice(CratesSlice, func(i, j int) bool {
		return CratesSlice[i].Count > CratesSlice[j].Count
	})

	var result int = 1
	for _, crate := range CratesSlice[0:3] {
		result *= crate.Id
	}

	fmt.Println(result)

}
