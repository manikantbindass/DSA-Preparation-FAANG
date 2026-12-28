// LeetCode Problem 2295: Replace Elements in an Array
// Difficulty: Medium
// Link: https://leetcode.com/problems/replace-elements-in-an-array/
// Approach: Maintain a value-to-index map as each distinct value is replaced.
// Time Complexity: O(n + m) expected for m replacements
// Space Complexity: O(n)

package replaceelementsinanarray

func arrayChange(nums []int, operations [][]int) []int {
	index := make(map[int]int, len(nums))
	for i, x := range nums {
		index[x] = i
	}
	for _, op := range operations {
		old, next := op[0], op[1]
		i := index[old]
		delete(index, old)
		nums[i], index[next] = next, i
	}
	return nums
}
