package main

import (
	"os"

	"github.com/rchirinos11/aoc2026/day3"
)

func main() {
	f, err := os.Open("input")
	if err != nil {
		panic("F")
	}
	day3.Solve(f)
}
