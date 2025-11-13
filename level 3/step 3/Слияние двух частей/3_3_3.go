package main

func Mix(nums []int) []int {
	length := len(nums) / 2
	res := make([]int, length*2)
	for i := 0; i < length; i++ {
		res[2*i] = nums[i]
		res[2*i+1] = nums[i+length]
	}
	return res
}
