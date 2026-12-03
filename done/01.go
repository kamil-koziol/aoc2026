package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

type Pair struct {
	Value int
	Count int
}

func main() {
	file, err := os.Open("01.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	counter := map[int]int{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		val, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		counter[val] += 1
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	mostCommon := maxN(counter, 3)
	leastCommon := minN(counter, 3)

	mult := 1
	for _, p := range mostCommon {
		mult *= p.Value
	}
	fmt.Println(mult)

	mult = 1
	for _, p := range leastCommon {
		mult *= p.Value
	}
	fmt.Println(mult)
}

func maxN(counter map[int]int, n int) []Pair {
	mn := make([]Pair, n)

	for val, count := range counter {
		// skip if smaller than the smallest
		if count < mn[0].Count {
			continue
		}

		// if bigger then bubble it up
		mn[0] = Pair{Value: val, Count: count}

		for i := 0; i < n-1; i++ {
			if mn[i].Count > mn[i+1].Count {
				mn[i], mn[i+1] = mn[i+1], mn[i]
			} else {
				// cannot bubble higher
				break
			}
		}
	}

	return mn
}

func minN(counter map[int]int, n int) []Pair {
	mn := make([]Pair, n)
	for i := range n {
		mn[i].Count = math.MaxInt
	}

	for val, count := range counter {
		// skip if bigger than the smallest
		if count > mn[0].Count {
			continue
		}

		// if smaller then bubble it up
		mn[0] = Pair{Value: val, Count: count}

		for i := 0; i < n-1; i++ {
			if mn[i].Count < mn[i+1].Count {
				mn[i], mn[i+1] = mn[i+1], mn[i]
			} else {
				// cannot bubble higher
				break
			}
		}
	}

	return mn
}
