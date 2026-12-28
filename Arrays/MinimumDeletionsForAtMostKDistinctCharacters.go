// LeetCode Problem 3545: Minimum Deletions for At Most K Distinct Characters
// Difficulty: Easy
// Link: https://leetcode.com/problems/minimum-deletions-for-at-most-k-distinct-characters/
// Approach: Keep the k largest letter counts and remove the rest.
// Time Complexity: O(n) for a fixed alphabet
// Space Complexity: O(1)

package minimumdeletionsforatmostkdistinctcharacters

import "sort"

func minDeletion(s string, k int) int {
	var freq [26]int
	for _, c := range s {
		freq[c-'a']++
	}
	sort.Ints(freq[:])
	total := 0
	for _, count := range freq[:len(freq)-k] {
		total += count
	}
	return total
}
