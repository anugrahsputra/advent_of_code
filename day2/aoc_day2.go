package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type IDRange struct {
	FirstID int
	LastID  int
}

func partOne() {
	ids := parseFile()
	total := 0

	for _, id := range ids {
		for n := id.FirstID; n <= id.LastID; n++ {
			s := fmt.Sprintf("%d", n)

			s = strings.TrimLeft(s, "0")
			if s == "" {
				continue
			}

			if len(s)%2 != 0 {
				continue
			}

			half := len(s) / 2
			if s[:half] == s[half:] {
				total += n
			}
		}
	}

	fmt.Println(total)

}

func partTwo() {
	ids := parseFile()
	total := 0

	for _, id := range ids {
		for n := id.FirstID; n <= id.LastID; n++ {
			s := strings.TrimLeft(fmt.Sprintf("%d", n), "0")
			if len(s) <= 1 {
				continue
			}

			L := len(s)
			for size := 1; size <= L/2; size++ {
				if L%size != 0 {
					continue
				}

				pattern := s[:size]
				repeats := L / size
				if strings.Repeat(pattern, repeats) == s {
					total += n
					break
				}
			}
		}
	}

	fmt.Println(total)
}

func parseFile() []IDRange {
	file, err := os.Open("day2/file_input.txt")
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()

	var idRanges []IDRange

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		parts := strings.SplitSeq(line, ",")
		for part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}

			both := strings.Split(part, "-")
			if len(both) != 2 {
				continue
			}

			first, _ := strconv.Atoi(strings.TrimSpace(both[0]))
			last, _ := strconv.Atoi(strings.TrimSpace(both[1]))

			idRanges = append(idRanges, IDRange{first, last})
		}
	}

	return idRanges
}

func main() {
	partOne()
	partTwo()
}
