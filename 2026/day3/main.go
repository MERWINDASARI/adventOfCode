
package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
)

var m, n int

type Point struct {
	x, y int
}

func parseInput() [][]rune {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	input := make([][]rune, 0)

	for scanner.Scan() {
		line := scanner.Text()
		input = append(input, []rune(line))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return input
}

func boundCheck(i, j int) bool {
	return i >= 0 && j >= 0 && i < n && j < m
}

func check(i, j int, input [][]rune) bool {
	return boundCheck(i, j) && input[i][j] == '#'
}

// Part 1: Axis-aligned squares
func calculateSquare(i, j int, input [][]rune) int {
	res := 0

	for l := 1; l <= min(i, j); l++ {
		if check(i-l, j, input) &&
			check(i, j-l, input) &&
			check(i-l, j-l, input) {
			res++
		}
	}

	return res
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Part 2: Tilted squares
func countTiltedSquares(input [][]rune) int {
	points := make([]Point, 0)

	// Collect all '#' positions
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if input[i][j] == '#' {
				points = append(points, Point{i, j})
			}
		}
	}

	// Store unique squares
	squares := make(map[[4]Point]bool)

	// Consider every pair as opposite vertices
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {

			p1 := points[i]
			p2 := points[j]

			dx := p2.x - p1.x
			dy := p2.y - p1.y

			// Skip axis-aligned squares
			if abs(dx) == abs(dy) {
				continue
			}

			// Calculate remaining vertices
			x3 := p1.x + p2.x - dy
			y3 := p1.y + p2.y + dx

			x4 := p1.x + p2.x + dy
			y4 := p1.y + p2.y - dx

			// All coordinates must be integers
			if x3%2 != 0 || y3%2 != 0 ||
				x4%2 != 0 || y4%2 != 0 {
				continue
			}

			p3 := Point{x3 / 2, y3 / 2}
			p4 := Point{x4 / 2, y4 / 2}

			// Check the other two vertices
			if !check(p3.x, p3.y, input) ||
				!check(p4.x, p4.y, input) {
				continue
			}

			// Canonical representation
			vertices := [4]Point{p1, p2, p3, p4}

			sort.Slice(vertices[:], func(a, b int) bool {
				if vertices[a].x != vertices[b].x {
					return vertices[a].x < vertices[b].x
				}
				return vertices[a].y < vertices[b].y
			})

			squares[vertices] = true
		}
	}

	return len(squares)
}

func main() {
	input := parseInput()

	n = len(input)
	if n == 0 {
		log.Fatal("Empty input")
	}
	m = len(input[0])

	axisAligned := 0

	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if input[i][j] == '#' {
				axisAligned += calculateSquare(i, j, input)
			}
		}
	}

	tilted := countTiltedSquares(input)

	fmt.Printf("Axis-aligned squares: %d\n", axisAligned)
	fmt.Printf("Tilted squares: %d\n", tilted)
	fmt.Printf("Total squares: %d\n", axisAligned+tilted)
}
