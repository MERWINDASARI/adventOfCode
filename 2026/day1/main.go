package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
)

/*
For the part 1 send true and false for part 2.

*/

func parseInput() []int {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	input := make([]int, 0)

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			continue
		}
		var id int
		_, err := fmt.Sscanf(line, "%d", &id)
		if err != nil {
			log.Printf("Skipping malformed line %q: %v", line, err)
			continue
		}
		input = append(input, id)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return input
}

// getTop3 returns the top 3 keys if least is false, or the bottom 3 keys if least is true.
func getTop3(freqMap map[int]int, least bool) []int {
	keys := [3]int{}
	initVal := math.MinInt
	if least {
		initVal = math.MaxInt
	}
	counts := [3]int{initVal, initVal, initVal}

	// Helper to compare based on the flag
	isBetter := func(v, target int) bool {
		if least {
			return v < target
		}
		return v > target
	}

	for k, v := range freqMap {
		if isBetter(v, counts[0]) {
			counts[2], keys[2] = counts[1], keys[1]
			counts[1], keys[1] = counts[0], keys[0]
			counts[0], keys[0] = v, k
		} else if isBetter(v, counts[1]) {
			counts[2], keys[2] = counts[1], keys[1]
			counts[1], keys[1] = v, k
		} else if isBetter(v, counts[2]) {
			counts[2], keys[2] = v, k
		}
	}

	n := min(len(freqMap), 3)
	return keys[:n]
}

func main() {
	ids := parseInput()

	freqMap := make(map[int]int)

	for _, id := range ids {
		freqMap[id]++
	}

	topk := getTop3(freqMap, true)
	log.Printf("output: %d %d %d - %d ", topk[0], topk[1], topk[2], topk[0]*topk[1]*topk[2])
}
