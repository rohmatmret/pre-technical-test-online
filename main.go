package main

import "fmt"

func main() {

	// one
	fmt.Println(GOQuestionOne([]int{-1, 1}))
	fmt.Println(GOQuestionOne([]int{-1, -7, -5}))
	fmt.Println(GOQuestionOne([]int{1, 2, 1, 6}))

	// two
	fmt.Println(GOQuestionTwo([]int{0, 1, 0}, 1000, 1010))
	fmt.Println(GOQuestionTwo([]int{0, 1, 0}, 1259, 2601))

	// three

	fmt.Println(GOQuestionthree([]int{1, 2}, []int{1, 3}))
	fmt.Println(GOQuestionthree([]int{1, 2, 2}, []int{1, 2, 4}))

	// four
	fmt.Println(GOQuestionFour(1223334))

	// five

	fmt.Println(GOquestionFive(1, 2, 3, 4))
	fmt.Println(GOquestionFive(1, 2, 3, 4, 5))

}
