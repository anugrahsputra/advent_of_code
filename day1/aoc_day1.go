package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func parseFile() []string {
	file, err := os.Open("day1/file_input.txt")
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()

	var lines []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}

	return lines
}

func main() {
	dials := parseFile()
	currNum := 50
	sum := 0

	for _, dial := range dials {
		dir := string(dial[0])
		step, _ := strconv.Atoi(dial[1:])

		if dir == "R" {
			currNum += step
		} else {
			currNum -= step
		}

		currNum = (currNum + 100) % 100
		if currNum == 0 {
			sum++
		}
	}

	fmt.Println(sum)
}
