// LeetCode Problem 2301: Match Substring After Replacement
// Difficulty: Hard
// Link: https://leetcode.com/problems/match-substring-after-replacement/
// Approach: Test each alignment using a table of directed, single-step replacements.
// Time Complexity: O(n*m + k) for k mappings
// Space Complexity: O(1) for ASCII

package matchsubstringafterreplacement

func matchReplacement(s string, sub string, mappings [][]byte) bool {
	var allowed [128][128]bool
	for _, pair := range mappings {
		allowed[pair[0]][pair[1]] = true
	}
	for start := 0; start+len(sub) <= len(s); start++ {
		j := 0
		for j < len(sub) && (sub[j] == s[start+j] || allowed[sub[j]][s[start+j]]) {
			j++
		}
		if j == len(sub) {
			return true
		}
	}
	return false
}
