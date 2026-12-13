/*
 * LeetCode Problem 1954: Replace All Digits with Characters
 * Problem Number: 1954
 * Difficulty: Easy
 * Link: https://leetcode.com/problems/replace-all-digits-with-characters/
 *
 * You are given a 0-indexed string s that has lowercase English letters in its
 * even indices and digits in its odd indices.
 *
 * You must perform an operation shift(c, x), where c is a character and x is a
 * digit, that returns the xth character after c.
 *
 * 	For example, shift('a', 5) = 'f' and shift('x', 0) = 'x'.
 *
 * For every odd index i, you want to replace the digit s[i] with the result of the
 * shift(s[i-1], s[i]) operation.
 *
 * Return s after replacing all digits. It is guaranteed that shift(s[i-1], s[i])
 * will never exceed 'z'.
 *
 * Note that shift(c, x) is not a preloaded function, but an operation to be
 * implemented as part of the solution.
 *
 *
 *
 * Example 1:
 *
 * Input: s = "a1c1e1"
 * Output: "abcdef"
 * Explanation: The digits are replaced as follows:
 * - s[1] -> shift('a',1) = 'b'
 * - s[3] -> shift('c',1) = 'd'
 * - s[5] -> shift('e',1) = 'f'
 *
 * Example 2:
 *
 * Input: s = "a1b2c3d4e"
 * Output: "abbdcfdhe"
 * Explanation: The digits are replaced as follows:
 * - s[1] -> shift('a',1) = 'b'
 * - s[3] -> shift('b',2) = 'd'
 * - s[5] -> shift('c',3) = 'f'
 * - s[7] -> shift('d',4) = 'h'
 *
 *
 *
 * Constraints:
 *
 * 	1 <= s.length <= 100
 * 	s consists only of lowercase English letters and digits.
 * 	shift(s[i-1], s[i]) <= 'z' for all odd indices i.
 *
 * Example 1:
 * Input: s = "a1c1e1"
 * Output: "abcdef"
 * Explanation: The digits are replaced as follows:
 *
 * Example 2:
 * Input: s = "a1b2c3d4e"
 * Output: "abbdcfdhe"
 * Explanation: The digits are replaced as follows:
 *
 * Constraints:
 * - 1 <= s.length <= 100
 * - s consists only of lowercase English letters and digits.
 * - shift(s[i-1], s[i]) <= 'z' for all
 *
 * Topics: String
 * Time Complexity: See solution
 * Space Complexity: O(1) to O(n)
 * Runtime: 0 ms
 * Memory: 42.1 MB
 */

/*
 * Original Solution (java) — translate to Go:
 *
 * class Solution {
 *     public String replaceDigits(String s) {
 *         char[] cs = s.toCharArray();
 *         for (int i = 1; i < cs.length; i += 2) {
 *             cs[i] = (char) (cs[i - 1] + (cs[i] - '0'));
 *         }
 *         return String.valueOf(cs);
 *     }
 * }
 */

package replacealldigitswithcharacters

func solve() interface{} {
	// TODO: Implement Go solution
	return nil
}
