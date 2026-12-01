package main

import (
	"flag"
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

	part := flag.Int("part", 1, "part to run")
	flag.Parse()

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

	switch *part {
	case 1:
		for _, crate := range CratesSlice[:3] {
			result *= crate.Id
		}
	case 2:
		for _, crate := range CratesSlice[len(CratesSlice)-3:] {
			result *= crate.Id
		}
	}

	fmt.Println(result)

}
