// LeetCode Problem 3964: Minimum Lights to Illuminate a Road
// Difficulty: Medium
// Link: https://leetcode.com/problems/minimum-lights-to-illuminate-a-road/
// Approach: Sweep coverage differences and place a new bulb over each next three dark positions.
// Time Complexity: O(n)
// Space Complexity: O(n)

package minimumlightstoilluminatearoad

func minLights(lights []int) int {
	n := len(lights)
	diff := make([]int, n+1)
	for i, radius := range lights {
		if radius > 0 {
			diff[max(0, i-radius)]++
			diff[min(n, i+radius+1)]--
		}
	}
	active, through, added := 0, -1, 0
	for i := range lights {
		active += diff[i]
		if active == 0 && i > through {
			// Place as far right as possible while covering i.
			through = i + 2
			added++
		}
	}
	return added
}
