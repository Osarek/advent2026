package main

import (
	"fmt"
	"osarek/advent26/days"
)

func main() {
	// fmt.Printf("Day1: multiply the 3 most %d\n", day1.Day1(true))
	// fmt.Printf("Day1: multiply the 3 less %d\n", day1.Day1(false))
	// fmt.Printf("Day2: Moves %d\n", day2.Day2(day2.Program))
	fmt.Printf("Day2: Moves %d\n", days.Day2(days.Rearrang(days.Program)))
}
