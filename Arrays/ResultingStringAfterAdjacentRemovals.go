/*
 * LeetCode Problem 3860: Resulting String After Adjacent Removals
 * Problem Number: 3860
 * Difficulty: Medium
 * Link: https://leetcode.com/problems/resulting-string-after-adjacent-removals/
 *
 * You are given a string s consisting of lowercase English letters.
 *
 * You must repeatedly perform the following operation while the string s has at
 * least two consecutive characters:
 *
 * 	Remove the leftmost pair of adjacent characters in the string that are
 * consecutive in the alphabet, in either order (e.g., 'a' and 'b', or 'b' and
 * 'a').
 * 	Shift the remaining characters to the left to fill the gap.
 *
 * Return the resulting string after no more operations can be performed.
 *
 * Note: Consider the alphabet as circular, thus 'a' and 'z' are consecutive.
 *
 *
 *
 * Example 1:
 *
 * Input: s = "abc"
 *
 * Output: "c"
 *
 * Explanation:
 *
 * 	Remove "ab" from the string, leaving "c" as the remaining string.
 * 	No further operations are possible. Thus, the resulting string after all
 * possible removals is "c".
 *
 * Example 2:
 *
 * Input: s = "adcb"
 *
 * Output: ""
 *
 * Explanation:
 *
 * 	Remove "dc" from the string, leaving "ab" as the remaining string.
 * 	Remove "ab" from the string, leaving "" as the remaining string.
 * 	No further operations are possible. Thus, the resulting string after all
 * possible removals is "".
 *
 * Example 3:
 *
 * Input: s = "zadb"
 *
 * Output: "db"
 *
 * Explanation:
 *
 * 	Remove "za" from the string, leaving "db" as the remaining string.
 * 	No further operations are possible. Thus, the resulting string after all
 * possible removals is "db".
 *
 *
 *
 * Constraints:
 *
 * 	1 <= s.length <= 105
 * 	s consists only of lowercase English letters.
 *
 * Example 1:
 * Input: s = "abc"
 * Output: "c"
 *
 * Example 2:
 * Input: s = "adcb"
 * Output: ""
 *
 * Example 3:
 * Input: s = "zadb"
 * Output: "db"
 *
 * Constraints:
 * - 1 <= s.length <= 105
 * - s consists only of lowercase English letters.
 *
 * Topics: String, Stack, Simulation
 * Time Complexity: See solution
 * Space Complexity: O(1) to O(n)
 */

/*
 * Original Solution (java) — translate to Go:
 *
 * class Solution {
 *     public String resultingString(String s) {
 *         StringBuilder stk = new StringBuilder();
 *         for (char c : s.toCharArray()) {
 *             if (stk.length() > 0 && isContiguous(stk.charAt(stk.length() - 1), c)) {
 *                 stk.deleteCharAt(stk.length() - 1);
 *             } else {
 *                 stk.append(c);
 *             }
 *         }
 *         return stk.toString();
 *     }
 *     private boolean isContiguous(char a, char b) {
 *         int t = Math.abs(a - b);
 *         return t == 1 || t == 25;
 *     }
 * }
 */

package resultingstringafteradjacentremovals

func solve() interface{} {
	// TODO: Implement Go solution
	return nil
}
