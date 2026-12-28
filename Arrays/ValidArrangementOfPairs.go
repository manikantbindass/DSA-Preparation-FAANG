// LeetCode Problem 2097: Valid Arrangement of Pairs
// Difficulty: Hard
// Link: https://leetcode.com/problems/valid-arrangement-of-pairs/
// Approach: Build an Euler trail iteratively, filling edges backwards on backtracking.
// Time Complexity: O(n) expected
// Space Complexity: O(n)

package validarrangementofpairs

func validArrangement(pairs [][]int) [][]int {
	edges := make(map[int][]int)
	balance := make(map[int]int)
	for _, p := range pairs {
		a, b := p[0], p[1]
		edges[a] = append(edges[a], b)
		balance[a]++
		balance[b]--
	}
	start := pairs[0][0]
	for u, d := range balance {
		if d == 1 {
			start = u
			break
		}
	}
	stack := []int{start}
	result := make([][]int, len(pairs))
	end := len(result)
	for len(stack) > 0 {
		u := stack[len(stack)-1]
		if out := edges[u]; len(out) > 0 {
			stack = append(stack, out[len(out)-1])
			edges[u] = out[:len(out)-1]
		} else {
			stack = stack[:len(stack)-1]
			if len(stack) > 0 {
				end--
				result[end] = []int{stack[len(stack)-1], u}
			}
		}
	}
	return result
}
