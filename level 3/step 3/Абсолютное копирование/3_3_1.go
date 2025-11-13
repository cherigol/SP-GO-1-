package main

func SliceCopy(nums []int) []int {
	copySlice := make([]int, len(nums), len(nums))
	copy(copySlice, nums)
	return copySlice
}
