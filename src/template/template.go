package main

import (
	"bufio"
	"fmt"
	"os"
)

func e1(lines []string) {
	for _, line := range lines {
		fmt.Println(line)
	}
}

func e2(lines []string) {
}

func main() {
	file, err := os.Open("input/test")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	e1(lines)
	// e2(lines)
}
