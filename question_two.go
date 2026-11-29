package main

import (
	"errors"
	"strconv"
	"strings"
)

func reverseString(s string) string {

	if len(s) < 2 {
		return s
	}

	var res strings.Builder

	for i := len(s) - 1; i >= 0; i-- {
		res.WriteByte(s[i])
	}

	return res.String()
}

func GOQuestionTwo(exclude []int, nums ...int) (int, error) {
	var wr strings.Builder

	for _, v := range nums {
		if v < 0 {
			return 0, errors.New("unsupported")
		}

		wr.WriteString(strconv.Itoa(v))
	}

	rs := reverseString(wr.String())

	seen := map[int]bool{}

	for _, v := range exclude {
		seen[v] = true
	}

	var final strings.Builder

	for _, v := range rs {
		convertInt, err := strconv.Atoi(string(v))
		if err != nil {
			return 0, err
		}

		if !seen[convertInt] {
			final.WriteByte(byte(convertInt) + '0')
		}
	}

	if final.Len() == 0 {
		return 0, errors.New("not found")
	}

	result, err := strconv.Atoi(final.String())
	if err != nil {
		return 0, err
	}

	return result, nil
}
