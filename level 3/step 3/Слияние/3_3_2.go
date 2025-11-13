package main

func Join(nums1, nums2 []int) []int {
	a := len(nums1) + len(nums2)
	newnums := make([]int, a, a)
	newnums = append(nums1, nums2...)
	return newnums
}
