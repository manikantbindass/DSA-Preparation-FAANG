// LeetCode Problem 3561: Resulting String After Adjacent Removals
// Difficulty: Medium
// Link: https://leetcode.com/problems/resulting-string-after-adjacent-removals/
// Approach: Cancel adjacent alphabet neighbors with a stack, including a and z.
// Time Complexity: O(n)
// Space Complexity: O(n)

package resultingstringafteradjacentremovals

func resultingString(s string) string {
	stack := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if n := len(stack); n > 0 {
			d := int(stack[n-1]) - int(s[i])
			if d == 1 || d == -1 || d == 25 || d == -25 {
				stack = stack[:n-1]
				continue
			}
		}
		stack = append(stack, s[i])
	}
	return string(stack)
}
