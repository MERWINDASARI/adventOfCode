
package main

import (
	"bufio"
	"log"
	"os"
	"strings"
)

func parseInput() []string {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	input := make([]string, 0)

	for scanner.Scan() {
		input = append(input, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return input
}

func getShortSeqInst(input string) int {
	n := len(input)

	for k := 1; k <= n; k++ {
		valid := true

		// Check whether all characters at the same
		// repeating instruction position are compatible.
		for i := 0; i < n && valid; i++ {
			for j := i + k; j < n; j += k {
				if input[i] != '?' &&
					input[j] != '?' &&
					input[i] != input[j] {
					valid = false
					break
				}
			}
		}

		if valid {
			return k
		}
	}

	return n
}

func main() {
	input := parseInput()

	count := 0
	var sb strings.Builder

	for _, barcode := range input {
		sb.WriteString(barcode)
		inst := getShortSeqInst(barcode)
		count += inst
	}

	log.Printf("Part 1 total number of required instructions %d\n", count)
	log.Println(sb.String())
	log.Printf("Part 2 total number of required instructions %d\n", getShortSeqInst(sb.String()))
}
