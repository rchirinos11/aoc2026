package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	f, err := os.Open("input")
	if err != nil {
		panic("F")
	}

	hm := make(map[int]int)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if err := sc.Err(); err != nil {
			fmt.Println("Error scanning:", err)
		}
		line := sc.Text()
		val, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("Atoi err", err)
		}
		hm[val]++
	}

	pt1 := 1
	for range 3 {
		vali := 0
		topG := 0
		for k, v := range hm {
			if v > topG {
				topG = v
				vali = k
			}
		}
		pt1 *= vali
		hm[vali] = 0
	}
	fmt.Println("Pt1:", pt1)

	pt2 := 1
	for range 3 {
		vali := 0
		topG := 99999
		for k, v := range hm {
			if v < topG && v != 0 {
				topG = v
				vali = k
			}
		}
		pt2 *= vali
		hm[vali] = 999999
	}
	fmt.Println("Pt2:", pt2)
}
