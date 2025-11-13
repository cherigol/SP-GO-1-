package main

import "errors"

func UnderLimit(nums []int, limit, n int) ([]int, error) {
	if n <= 0 {
		return nil, errors.New("error")
	}
	if nums == nil {
		return []int{}, nil
	}
	newnums := make([]int, 0)
	for _, price := range nums {
		if price < limit && len(newnums) < n {
			newnums = append(newnums, price)
		}
	}
	return newnums, nil

}
