package main

import (
	"fmt"
	"osarek/advent26/day2"
)

func main() {
	// fmt.Printf("Day1: multiply the 3 most %d\n", day1.Day1(true))
	// fmt.Printf("Day1: multiply the 3 less %d\n", day1.Day1(false))
	// fmt.Printf("Day2: Moves %d\n", day2.Day2(day2.Program))
	fmt.Printf("Day2: Moves %d\n", day2.Day2(day2.Rearrang(day2.Program)))
}
