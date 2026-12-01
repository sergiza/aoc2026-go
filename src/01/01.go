// e1: Multiply the 3 ids that appear more often
// e2: Multiply the 3 ids that appear less often
package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func e(lines []int) {
	var count = map[int]int{}
	for _, line := range lines {
		// fmt.Println(line)
		count[line]++
	}

	ids := slices.Collect(maps.Keys(count))
	byCount := func(a, b int) int {
		if count[a] > count[b] {
			return -1
		}
		if count[a] < count[b] {
			return 1
		}
		return 0
	}
	slices.SortFunc(ids, byCount)

	result_e1 := ids[0] * ids[1] * ids[2]
	result_e2 := ids[len(ids)-1] * ids[len(ids)-2] * ids[len(ids)-3]
	fmt.Println("e1: ", result_e1)
	fmt.Println("e2: ", result_e2)
}

func main() {
	file, err := os.Open("input/01")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	var lines []int
	for scanner.Scan() {
		num, _ := strconv.Atoi(scanner.Text())
		lines = append(lines, num)
	}

	e(lines)
}
