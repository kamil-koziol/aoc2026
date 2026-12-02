package main

import (
	"fmt"
	"strings"
)

func main() {
	repeat := "roygbv"
	tests := []string{"obbvb", "roygbv", "vbgyor", "vvvvvv"}
	for _, t := range tests {
		fmt.Println(t)
		distance := calculateDistance(repeat, t)
		fmt.Println(distance)
	}

	mainProgram := "googgrgorgvogbbgvgrgbogrvrbgogrgbvgovorbggogrvgvorogroogrorggovvbrggobogogoorovorgoovoooorvgvgbbovggbgrrggorgvorrbrvogrbgbrrobvvggbogoggrbgooggbvrborgvogbbobboogooororrggoobbrooogovggbgovgooobooggobrvobgoovvgbogboovvggogoggboobggobrobgrroobovrbvborbogovvroogbggvbbbggovobgbbrrvrbvvoovbgbgbggobvbbgggbrgogoroooooovrrgbrobggvroggbggorogbrgrogooroggbvorgggbvvorggoboooboogrvggggbovogvvbggrgovgggggvrrgoovgrrrbvvrggovgggoggbobborgvvgogrgoogogroovgggrgggoorgvogrgovgoggrggrgvooggoovobbgbbvvovgvbgbrovorogvobbborgogggrborbbvgbbvvgoovggvgbrgobbrbogbobbrvgrgvrovvvbbvvgvgboooggvrrvggogbogbgrooogoobvrbovgggbgvbvvgoovrggorgggvooggoovbgoobrbovrgobgbbrvgovrgbogobgobrrvvgvrvrboroobbrvvgrovobbgoogbrrggbggbgrbrbobggvovbgggovvgvoooggvobvgbvgrgbgbgboogobogggrobgovgovgvorogggrrbroggogrgrobrggovoggorrrbrgrgggbovvgvbroggrvgogoboogoogbvbobobbgborgggvbgoogbvgbgobvroovogobovgbvrbbbbrbgogggbbvvrgbrooovbvbbrggrobvgorogvgrgobogbrvggrrbrvbggbvoggvgrrrobb"

	fmt.Println(calculateDistance(repeat, mainProgram))

	tests2 := []string{"rybryb", "vrvbvg", "groovyyoyo", "roygbvroygbvroygbv"}
	for _, t := range tests2 {
		fmt.Println(t)
		optimized := optimizeProgram(repeat, t)
		fmt.Println(optimized)
		distance := calculateDistance(repeat, optimized)
		fmt.Println(distance)
	}

	fmt.Println(calculateDistance(repeat, optimizeProgram(repeat, mainProgram)))
}

func calculateDistance(repeat string, program string) int {
	curInput := (repeat[1:] + repeat)
	distance := 0
	charIdx := 0

	for charIdx < len(program) {
		curChar := program[charIdx]
		idx := strings.IndexByte(curInput, curChar)

		if idx == -1 {
			panic("not found")
		}

		travelled := idx + 1
		distance += travelled
		curInput = curInput[travelled:]
		if len(curInput) < len(repeat)*2 {
			curInput += repeat
		}

		charIdx += 1
	}

	return distance
}

func mod(a, b int) int {
	return ((a % b) + b) % b
}

// returns best bytes that we should try in order
func bestTries(repeat string, a byte) string {
	// rotate the string by the index
	idx := strings.IndexByte(repeat, a)

	result := strings.Builder{}
	for i := range len(repeat) {
		// go backwards
		c := repeat[mod((idx-i), len(repeat))]
		result.WriteByte(c)
	}

	return result.String()
}

func optimizeProgram(repeat string, program string) string {
	counter := map[rune]int{}
	for _, b := range program {
		counter[b] += 1
	}

	result := strings.Builder{}

	// its best to start with the earliest one
	var cur byte
	for _, r := range repeat {
		if counter[r] > 0 {
			cur = byte(r)
			break
		}
	}
	result.WriteByte(cur)
	counter[rune(cur)] -= 1

	for range len(program) - 1 {
		for _, try := range bestTries(repeat, cur) {
			if counter[try] > 0 {
				counter[try] -= 1
				result.WriteRune(try)
				cur = byte(try)
				break
			}
		}
	}

	return result.String()
}
