// LeetCode Problem 2088: Count Fertile Pyramids in a Land
// Difficulty: Hard
// Link: https://leetcode.com/problems/count-fertile-pyramids-in-a-land/
// Approach: Count each possible height at every apex in both vertical directions.
// Time Complexity: O(rows * columns)
// Space Complexity: O(columns)

package countfertilepyramidsinaland

func countPyramids(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	count := func(start, step int) int {
		prev, curr := make([]int, cols), make([]int, cols)
		total := 0
		for i := start; i >= 0 && i < rows; i += step {
			for j, cell := range grid[i] {
				curr[j] = cell
				if cell == 1 && j > 0 && j+1 < cols {
					// All three supporting positions must sustain the next level.
					curr[j] += min(prev[j-1], prev[j], prev[j+1])
					total += curr[j] - 1
				}
			}
			prev, curr = curr, prev
		}
		return total
	}
	return count(0, 1) + count(rows-1, -1)
}
