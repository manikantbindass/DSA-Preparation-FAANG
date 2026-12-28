// LeetCode Problem 1992: Find All Groups of Farmland
// Difficulty: Medium
// Link: https://leetcode.com/problems/find-all-groups-of-farmland/
// Approach: Identify each rectangle by its top-left field and scan its two edges.
// Time Complexity: O(rows * columns)
// Space Complexity: O(1) excluding output

package findallgroupsoffarmland

func findFarmland(land [][]int) [][]int {
	groups := [][]int{}
	for i, row := range land {
		for j, x := range row {
			if x == 0 || (i > 0 && land[i-1][j] == 1) || (j > 0 && row[j-1] == 1) {
				continue
			}
			bottom, right := i, j
			for bottom+1 < len(land) && land[bottom+1][j] == 1 {
				bottom++
			}
			for right+1 < len(row) && row[right+1] == 1 {
				right++
			}
			groups = append(groups, []int{i, j, bottom, right})
		}
	}
	return groups
}
