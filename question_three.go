package main

import "sort"

func GOQuestionthree(numsA, numsB []int) []int {

	valid := map[int]bool{}
	for _, v := range numsA {
		valid[v] = true
	}

	result := []int{}
	added := make(map[int]bool)

	for _, num := range numsB {
		if valid[num] && !added[num] {
			result = append(result, num)
			added[num] = true
		}
	}

	sort.Sort(sort.Reverse(sort.IntSlice(result)))

	return result
}
