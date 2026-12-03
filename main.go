package main

import (
	"fmt"
	"osarek/advent26/days"
)

func main() {
	fmt.Printf("Day1.1: %d\n", days.Day1(true))
	fmt.Printf("Day1.2: %d\n", days.Day1(false))
	fmt.Printf("Day2.1: Moves %d\n", days.Day2(days.Program))
	fmt.Printf("Day2.2: Moves %d\n", days.Day2(days.Rearrang(days.Program)))
}
