//Sort an array of 0's 1's and 2's
/* Given an array nums consisting of only 0, 1, or 2. Sort the array in non-decreasing order.
   The sorting must be done in-place, without making a copy of the original array. */

package main

func sortZeroOneTwo(nums []int) {
	low, mid := 0, 0
	high := len(nums) - 1

	for mid <= high {
		switch nums[mid] {
		case 0:
			nums[low], nums[mid] = nums[mid], nums[low]
			low++
			mid++

		case 1:
			mid++

		case 2:
			nums[mid], nums[high] = nums[high], nums[mid]
			high--
		}
	}
}
