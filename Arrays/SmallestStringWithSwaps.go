// LeetCode Problem 1202: Smallest String With Swaps
// Difficulty: Medium
// Link: https://leetcode.com/problems/smallest-string-with-swaps/
// Approach: Collect connected swap components and sort their letters into index order.
// Time Complexity: O(n log n + m) for m pairs
// Space Complexity: O(n + m)

package smalleststringwithswaps

import "sort"

func smallestStringWithSwaps(s string, pairs [][]int) string {
	graph := make([][]int, len(s))
	for _, p := range pairs {
		a, b := p[0], p[1]
		graph[a] = append(graph[a], b)
		graph[b] = append(graph[b], a)
	}
	seen := make([]bool, len(s))
	result := []byte(s)
	for start := range graph {
		if seen[start] || len(graph[start]) == 0 {
			continue
		}
		seen[start] = true
		indices := []int{start}
		var letters [26]int
		for head := 0; head < len(indices); head++ {
			i := indices[head]
			letters[s[i]-'a']++
			for _, j := range graph[i] {
				if !seen[j] {
					seen[j] = true
					indices = append(indices, j)
				}
			}
		}
		sort.Ints(indices)
		pos := 0
		for letter, count := range letters {
			for ; count > 0; count-- {
				result[indices[pos]] = 'a' + byte(letter)
				pos++
			}
		}
	}
	return string(result)
}
