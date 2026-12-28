// LeetCode Problem 3894: Traffic Signal Color
// Difficulty: Easy
// Link: https://leetcode.com/problems/traffic-signal-color/
// Approach: Check the two exact times and the red interval.
// Time Complexity: O(1)
// Space Complexity: O(1)

package trafficsignalcolor

func trafficSignal(timer int) string {
	switch {
	case timer == 0:
		return "Green"
	case timer == 30:
		return "Orange"
	case timer > 30 && timer <= 90:
		return "Red"
	default:
		return "Invalid"
	}
}
