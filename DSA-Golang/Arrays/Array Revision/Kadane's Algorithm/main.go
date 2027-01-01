//Kadane's Algorithm
/* Given an integer array nums, find the subarray with the largest sum and return the sum of the elements present in that subarray.
   A subarray is a contiguous non-empty sequence of elements within an array. */

package main

func maxSubArray(nums []int) int {
	currentSum := 0
	maxSum := nums[0]

	for _, num := range nums {
		currentSum += num

		if currentSum > maxSum {
			maxSum = currentSum
		}

		if currentSum < 0 {
			currentSum = 0
		}
	}

	return maxSum
}
