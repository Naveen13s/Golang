//Majority Element-II
//Given an integer array nums of size n. Return all elements which appear more than n/3 times in the array. The output can be returned in any order.

package main

func majorityElementTwo(nums []int) []int {
	var cand1, cand2 int
	var cnt1, cnt2 int
	// Pass 1: find up to two candidates
	for _, x := range nums {
		if x == cand1 && cnt1 > 0 {
			cnt1++
		} else if x == cand2 && cnt2 > 0 {
			cnt2++
		} else if cnt1 == 0 {
			cand1 = x
			cnt1 = 1
		} else if cnt2 == 0 {
			cand2 = x
			cnt2 = 1
		} else {
			cnt1--
			cnt2--
		}
	}
	// Pass 2: verify actual counts (> n/3)
	freq1, freq2 := 0, 0
	for _, x := range nums {
		if cnt1 > 0 && x == cand1 {
			freq1++
		} else if cnt2 > 0 && x == cand2 {
			freq2++
		}
	}
	threshold := len(nums) / 3
	result := make([]int, 0, 2)
	if cnt1 > 0 && freq1 > threshold {
		result = append(result, cand1)
	}
	if cnt2 > 0 && freq2 > threshold {
		result = append(result, cand2)
	}
	return result
}
