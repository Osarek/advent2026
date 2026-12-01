package main

import (
	"fmt"
	"osarek/advent26/day1"
)

func main() {
	fmt.Printf("multiply the 3 most %d\n", day1.Day1(true))
	fmt.Printf("multiply the 3 less %d\n", day1.Day1(false))
}
