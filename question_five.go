package main

func GOquestionFive(nums ...int) int {

	maxLoop := (len(nums) + 1) / 2

	results := make(chan int, maxLoop)

	for i := 0; i < len(nums); i += 2 {
		go func(idx int) {
			first := nums[i]
			selfDefault := nums[i]

			if idx+1 < len(nums) {
				selfDefault = nums[idx+1]
			}

			results <- first * selfDefault
		}(i)
	}

	totalSum := 0
	for i := 0; i < maxLoop; i++ {
		totalSum += <-results
	}

	return totalSum
}
