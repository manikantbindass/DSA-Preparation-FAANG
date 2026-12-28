// LeetCode Problem 3842: Toggle Light Bulbs
// Difficulty: Easy
// Link: https://leetcode.com/problems/toggle-light-bulbs/
// Approach: Toggle the state of each bulb and scan the labels in order.
// Time Complexity: O(n + 100)
// Space Complexity: O(1) for 100 bulbs

package togglelightbulbs

func toggleLightBulbs(bulbs []int) []int {
	var on [101]bool
	for _, id := range bulbs {
		on[id] = !on[id]
	}
	result := []int{}
	for id, lit := range on {
		if lit {
			result = append(result, id)
		}
	}
	return result
}
