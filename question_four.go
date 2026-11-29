package main

func GOQuestionFour(num int) map[int]int {
	result := make(map[int]int)

	if num < 0 {
		num = -num
	}

	if num == 0 {
		result[0] = 1
		return result
	}

	for num > 0 {
		digit := num % 10

		result[digit]++

		num /= 10
	}

	return result
}
