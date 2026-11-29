package main

func GOQuestionOne(arr []int) int {
	isNegatif, isPositif := false, false
	seen := map[int]bool{}

	for _, v := range arr {
		if v < 0 {
			isNegatif = true
			seen[v] = true
		}

		if v > 0 {
			isPositif = true
			seen[v] = true
		}
	}

	if isNegatif && isPositif {
		return 0
	}

	if isNegatif {
		n := -1
		for {
			if !seen[n] {
				return n
			}
			n--
		}

	}

	if isPositif {
		n := 1
		for {
			if !seen[n] {
				return n
			}
			n++
		}
	}

	return 1
}
