// LeetCode Problem 331: Verify Preorder Serialization of a Binary Tree
// Difficulty: Medium
// Link: https://leetcode.com/problems/verify-preorder-serialization-of-a-binary-tree/
// Approach: Each token consumes one child slot. A non-null node creates two.
// Time Complexity: O(n)
// Space Complexity: O(1)

package verifypreorderserializationofabinarytree

import "strings"

func isValidSerialization(preorder string) bool {
	slots := 1
	for {
		token, rest, more := strings.Cut(preorder, ",")
		if token == "" || slots == 0 {
			return false
		}
		slots--
		if token != "#" {
			slots += 2
		}
		if !more {
			return slots == 0
		}
		preorder = rest
	}
}
