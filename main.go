package main

import (
	"os"

	"github.com/rchirinos11/aoc2026/day2"
)

func main() {
	f, err := os.Open("input")
	if err != nil {
		panic("F")
	}
	day2.Solve(f)
}
