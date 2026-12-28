// LeetCode Problem 2060: Check if an Original String Exists Given Two Encoded Strings
// Difficulty: Hard
// Link: https://leetcode.com/problems/check-if-an-original-string-exists-given-two-encoded-strings/
// Approach: Memoize both offsets and the unmatched wildcard length while trying digit splits.
// Time Complexity: O(n*m*D) for bounded length difference D
// Space Complexity: O(n*m*D)

package checkifanoriginalstringexistsgiventwoencodedstrings

func possiblyEquals(s1 string, s2 string) bool {
	type state struct{ i, j, delta int }
	failed := make(map[state]bool)
	digit := func(c byte) bool { return c >= '0' && c <= '9' }
	var match func(int, int, int) bool
	match = func(i, j, delta int) bool {
		if i == len(s1) && j == len(s2) {
			return delta == 0
		}
		key := state{i, j, delta}
		if failed[key] {
			return false
		}
		// A positive delta means s1 has spare wildcards to consume from s2.
		if delta <= 0 {
			value := 0
			for k := i; k < len(s1) && digit(s1[k]); k++ {
				value = value*10 + int(s1[k]-'0')
				if match(k+1, j, delta+value) {
					return true
				}
			}
		}
		if delta >= 0 {
			value := 0
			for k := j; k < len(s2) && digit(s2[k]); k++ {
				value = value*10 + int(s2[k]-'0')
				if match(i, k+1, delta-value) {
					return true
				}
			}
		}
		if delta > 0 && j < len(s2) && !digit(s2[j]) && match(i, j+1, delta-1) {
			return true
		}
		if delta < 0 && i < len(s1) && !digit(s1[i]) && match(i+1, j, delta+1) {
			return true
		}
		if delta == 0 && i < len(s1) && j < len(s2) && !digit(s1[i]) && s1[i] == s2[j] && match(i+1, j+1, 0) {
			return true
		}
		failed[key] = true
		return false
	}
	return match(0, 0, 0)
}
