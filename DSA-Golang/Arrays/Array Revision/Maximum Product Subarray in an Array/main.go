//Maximum Product Subarray in an Array
/*Given an integer array nums. Find the subarray with the largest product, and return the product of the elements present in that subarray.
  A subarray is a contiguous non-empty sequence of elements within an array. */

package main

func maxProduct(nums []int) int {
	maxProd := nums[0]
	minProd := nums[0]
	ans := nums[0]

	for i := 1; i < len(nums); i++ {
		x := nums[i]
		if x < 0 {
			maxProd, minProd = minProd, maxProd
		}
		maxProd = max(x, maxProd*x)
		minProd = min(x, minProd*x)
		if maxProd > ans {
			ans = maxProd
		}
	}
	return ans
}
