// LeetCode Problem 319: Bulb Switcher
// Difficulty: Medium
// Link: https://leetcode.com/problems/bulb-switcher/
// Approach: Only squares have an odd number of divisors.
// Time Complexity: O(1)
// Space Complexity: O(1)

package bulbswitcher

import "math"

func bulbSwitch(n int) int { return int(math.Sqrt(float64(n))) }
