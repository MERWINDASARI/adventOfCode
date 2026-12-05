package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"log"
	"math"
	"os"
	"time"
)

/*
For the part 1 send true and false for part 2.
Todo:
Need a concurrent alog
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

// topk using priority queue
type Item struct {
	value    int
	priority int
	index    int
}
type PriorityQueue []*Item

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	// We want Pop to give us the highest, not lowest, priority so we use greater than here.
	return pq[i].priority < pq[j].priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // don't stop the GC from reclaiming the item eventually
	item.index = -1 // for safety
	*pq = old[0 : n-1]
	return item
}

func (pq *PriorityQueue) update(item *Item, value int, priority int) {
	item.value = value
	item.priority = priority
	heap.Fix(pq, item.index)
}

func getTopk(freqMap map[int]int, k int) []int {
	pq := make(PriorityQueue, 0, k)

	for key, v := range freqMap {
		// Insert a new item and then modify its priority.
		item := &Item{
			value:    key,
			priority: v,
		}
		heap.Push(&pq, item)
		if pq.Len() > k {
			_ = heap.Pop(&pq).(*Item)
		}
	}
    keys := make([]int,0)
    for pq.Len() > 0 {
		item := heap.Pop(&pq).(*Item)
        keys = append(keys,item.value)
	}
    return keys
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
	start := time.Now()
	freqMap := make(map[int]int)

	for _, id := range ids {
		freqMap[id]++
	}

	topk := getTop3(freqMap, true)
    //topk := getTopk(freqMap,3)
	log.Printf("output: %d %d %d - %d ", topk[0], topk[1], topk[2], topk[0]*topk[1]*topk[2])
	log.Printf("Time Taken %v", time.Since(start))

}
