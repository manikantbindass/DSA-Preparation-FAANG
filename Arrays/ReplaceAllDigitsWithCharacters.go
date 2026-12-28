// LeetCode Problem 1844: Replace All Digits with Characters
// Difficulty: Easy
// Link: https://leetcode.com/problems/replace-all-digits-with-characters/
// Approach: Shift the preceding letter by each odd-position digit.
// Time Complexity: O(n)
// Space Complexity: O(n)

package replacealldigitswithcharacters

func replaceDigits(s string) string {
	result := []byte(s)
	for i := 1; i < len(s); i += 2 {
		result[i] = s[i-1] + (s[i] - '0')
	}
	return string(result)
}
