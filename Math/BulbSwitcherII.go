// LeetCode Problem 672: Bulb Switcher II
// Difficulty: Medium
// Link: https://leetcode.com/problems/bulb-switcher-ii/
// Approach: Enumerate button parities over the six-position repeating pattern.
// Time Complexity: O(1)
// Space Complexity: O(1)

package bulbswitcherii

import "math/bits"

func flipLights(n int, presses int) int {
	buttons := [4]int{0b111111, 0b101010, 0b010101, 0b001001}
	visible := (1 << min(n, 6)) - 1
	seen := make(map[int]bool)
	for mask := 0; mask < 16; mask++ {
		used := bits.OnesCount(uint(mask))
		// Extra presses must cancel in pairs.
		if used > presses || (presses-used)%2 != 0 {
			continue
		}
		state := visible
		for i, toggle := range buttons {
			if mask&(1<<i) != 0 {
				state ^= toggle
			}
		}
		seen[state&visible] = true
	}
	return len(seen)
}
