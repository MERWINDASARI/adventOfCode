
package main

import (
	"bufio"
	"log"
	"os"
)

const N = 6

func parseInput() string {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	if scanner.Scan() {
		return scanner.Text()
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return ""
}

// Calculate circular distance between two characters.
// If both characters are same, distance is 6.
func getDistance(from, to int) int {
	d := (to - from + N) % N

	if d == 0 {
		d = N
	}

	return d
}

/*
Bitmask DP:

dp[mask][last] = Maximum distance after visiting
all groups represented by mask and ending at last.

parent[mask][last] = Previous character in optimal path.
*/

func getBestOrder(
	freqMap map[rune]int,
	charMap map[rune]int,
	start int,
) ([]rune, int) {

	maxMask := 1 << N

	var dp [1 << N][N]int
	var parent [1 << N][N]int

	var available [N]bool
	var indexToChar [N]rune

	// Initialize DP.
	for mask := 0; mask < maxMask; mask++ {
		for i := 0; i < N; i++ {
			dp[mask][i] = -1
			parent[mask][i] = -1
		}
	}

	// Identify available characters.
	fullMask := 0

	for ch, idx := range charMap {
		indexToChar[idx] = ch

		if freqMap[ch] > 0 {
			available[idx] = true
			fullMask |= 1 << idx
		}
	}

	// Initialize first group.
	for i := 0; i < N; i++ {
		if available[i] {
			mask := 1 << i
			dp[mask][i] = getDistance(start, i)
		}
	}

	// DP transitions.
	for mask := 1; mask < maxMask; mask++ {

		// Ignore masks containing unavailable characters.
		if mask & ^fullMask != 0 {
			continue
		}

		for last := 0; last < N; last++ {

			if dp[mask][last] == -1 {
				continue
			}

			for next := 0; next < N; next++ {

				// Skip unavailable characters.
				if !available[next] {
					continue
				}

				// Skip already visited characters.
				if mask&(1<<next) != 0 {
					continue
				}

				newMask := mask | (1 << next)

				newDist := dp[mask][last] +
					getDistance(last, next)

				if newDist > dp[newMask][next] {
					dp[newMask][next] = newDist
					parent[newMask][next] = last
				}
			}
		}
	}

	// Find maximum distance.
	bestDist := -1
	bestLast := -1

	for i := 0; i < N; i++ {
		if dp[fullMask][i] > bestDist {
			bestDist = dp[fullMask][i]
			bestLast = i
		}
	}

	// Reconstruct optimal ordering.
	var order []rune

	mask := fullMask
	last := bestLast

	for last != -1 {
		order = append(order, indexToChar[last])

		prev := parent[mask][last]

		mask ^= 1 << last
		last = prev
	}

	// Reverse ordering.
	for i, j := 0, len(order)-1; i < j; i, j = i+1, j-1 {
		order[i], order[j] = order[j], order[i]
	}

	return order, bestDist
}

func main() {

	charMap := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	input := parseInput()

	log.Println("Input:", input)

	isPart1 := false

	dis := 0
	pos := 0

	if isPart1 {

		// Part 1: Original input order.
		for _, cur := range input {

			temp := getDistance(pos, charMap[cur])

			dis += temp
			pos = charMap[cur]
		}

	} else {

		// Part 2: Group identical characters.
		freqMap := make(map[rune]int)

		for _, cur := range input {
			freqMap[cur]++
		}

		// Calculate internal group distance.
		for _, count := range freqMap {
			dis += (count - 1) * N
		}

		// Find optimal group ordering.
		order, transitionDist := getBestOrder(
			freqMap,
			charMap,
			pos,
		)

		dis += transitionDist

		log.Println("Character frequencies:", freqMap)
		log.Println("Optimal group order:", string(order))
		log.Println("Internal group distance:", dis-transitionDist)
		log.Println("Transition distance:", transitionDist)
	}

	log.Println("Distance travelled:", dis)
}
