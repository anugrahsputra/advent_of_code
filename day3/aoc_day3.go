// solution from
// https://www.reddit.com/r/adventofcode/comments/1pcvaj4/comment/ns70mv2/?utm_source=share&utm_medium=web3x&utm_name=web3xcss&utm_term=1&utm_content=share_button
package main

import (
	"bufio"
	"fmt"
	"os"
)

func partOne(line string) int {
	totalJolts := 0

	m1 := int(line[0] - '0')
	m1Index := 0
	m2 := 0

	for i := 0; i < len(line)-1; i++ {
		a := int(line[i] - '0')
		if a > m1 {
			m1 = a
			m1Index = i
		}
	}

	for i := m1Index + 1; i < len(line); i++ {
		a := int(line[i] - '0')
		if a > m2 {
			m2 = a
		}
	}

	totalJolts += m1*10 + m2

	return totalJolts
}

func partTwo(line string) int {

	start := 0
	totalJolts := 0
	maxIndex := 0
	for i := 0; i < 12; i++ {
		maxSeen := 0

		for j := start; j <= len(line)-(12-i); j++ {
			d := int(line[j] - '0')
			if d > maxSeen {
				maxSeen = d
				maxIndex = j
			}
		}
		totalJolts = totalJolts*10 + maxSeen
		start = maxIndex + 1
	}
	return totalJolts

}

func main() {
	file, _ := os.Open("day3/file_input.txt")
	defer file.Close()

	part1 := 0
	part2 := 0

	sc := bufio.NewScanner(file)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}

		part1 += partOne(line)
		part2 += partTwo(line)
	}

	fmt.Println(part1)
	fmt.Println(part2)
}
