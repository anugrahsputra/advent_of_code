// solution from
// https://github.com/pin2t/aoc2025/blob/master/04.go
package main

import (
	"bufio"
	"fmt"
	"os"
)

var grid = make([][]byte, 0)

func roll(r, c int) bool {
	return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r]) && grid[r][c] == '@'
}

func adj(r, c int) int {
	cnt := 0
	if roll(r-1, c) {
		cnt++
	}
	if roll(r+1, c) {
		cnt++
	}
	if roll(r, c-1) {
		cnt++
	}
	if roll(r, c+1) {
		cnt++
	}
	if roll(r-1, c-1) {
		cnt++
	}
	if roll(r+1, c+1) {
		cnt++
	}
	if roll(r+1, c-1) {
		cnt++
	}
	if roll(r-1, c+1) {
		cnt++
	}
	return cnt
}

func part1() int {
	accesible := 0

	for r, row := range grid {
		for c := range row {
			if roll(r, c) && adj(r, c) < 4 {
				accesible++
			}
		}
	}

	return accesible
}

func part2() int {
	total := 0
	for {
		removed := make([][]byte, len(grid))
		for r, row := range grid {
			cp := make([]byte, len(row))
			copy(cp, row)
			removed[r] = cp
		}
		nrem := 0
		for r, row := range grid {
			for c := range row {
				if roll(r, c) && adj(r, c) < 4 {
					nrem++
					removed[r][c] = '.'
				}
			}
		}
		total += nrem
		if nrem == 0 {
			break
		}
		grid = removed
	}

	return total
}

func main() {
	file, _ := os.Open("day4/file_input.txt")
	defer file.Close()

	sc := bufio.NewScanner(file)
	for sc.Scan() {
		grid = append(grid, []byte(sc.Text()))
	}

	ans1 := part1()
	ans2 := part2()

	fmt.Println(ans1, ans2)
}
