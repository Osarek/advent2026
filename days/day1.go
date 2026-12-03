package days

import (
	"osarek/advent26/utils"
	"sort"
	"strconv"
)

func Day1(asc bool) int {

	type kv struct {
		Key   int
		Value int
	}

	input := utils.ReadFile("days/input_day1.txt")

	// slices.Sort(input)
	// fmt.Println(input)

	mapIds := map[int]int{}
	for _, idstr := range input {
		id, _ := strconv.Atoi(idstr)
		idCount, ok := mapIds[id]
		if ok {
			mapIds[id] = idCount + 1
		} else {
			mapIds[id] = 0
		}
	}

	arrayItems := []*kv{}
	for id, count := range mapIds {
		arrayItems = append(arrayItems, &kv{id, count})
	}

	sort.Slice(arrayItems,
		func(i, j int) bool {
			if asc {
				return arrayItems[i].Value > arrayItems[j].Value
			} else {
				return arrayItems[i].Value < arrayItems[j].Value
			}
		})
	// fmt.Printf("%d %d %d\n", arrayItems[0].Key, arrayItems[1].Key, arrayItems[2].Key)
	return arrayItems[0].Key * arrayItems[1].Key * arrayItems[2].Key

}
