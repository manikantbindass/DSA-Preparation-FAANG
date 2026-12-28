// LeetCode Problem 2076: Process Restricted Friend Requests
// Difficulty: Hard
// Link: https://leetcode.com/problems/process-restricted-friend-requests/
// Approach: Check each restriction against the two components before union by size.
// Time Complexity: O((n + q*(r+1)) log n) for q requests and r restrictions
// Space Complexity: O(n) excluding output

package processrestrictedfriendrequests

func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
	parent, size := make([]int, n), make([]int, n)
	for i := range parent {
		parent[i], size[i] = i, 1
	}
	find := func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	accepted := make([]bool, len(requests))
	for i, request := range requests {
		a, b := find(request[0]), find(request[1])
		if a == b {
			accepted[i] = true
			continue
		}
		blocked := false
		for _, pair := range restrictions {
			x, y := find(pair[0]), find(pair[1])
			if (x == a && y == b) || (x == b && y == a) {
				blocked = true
				break
			}
		}
		if blocked {
			continue
		}
		if size[a] < size[b] {
			a, b = b, a
		}
		parent[b] = a
		size[a] += size[b]
		accepted[i] = true
	}
	return accepted
}
