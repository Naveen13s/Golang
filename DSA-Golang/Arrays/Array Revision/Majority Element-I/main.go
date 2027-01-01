//Majority Element-I
/* Given an integer array nums of size n, return the majority element of the array.
   The majority element of an array is an element that appears more than n/2 times in the array. The array is guaranteed to have a majority element. */

package main

func majorityElement(nums []int) int {
	candidate := 0
	count := 0

	for _, num := range nums {
		if count == 0 {
			candidate = num
		}

		if num == candidate {
			count++
		} else {
			count--
		}
	}

	return candidate
}
