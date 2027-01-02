/*
 * LeetCode Problem 1904: Second Largest Digit in a String
 * Problem Number: 1904
 * Difficulty: Easy
 * Link: https://leetcode.com/problems/second-largest-digit-in-a-string/
 *
 * Given an alphanumeric string s, return the second largest numerical digit that
 * appears in s, or -1 if it does not exist.
 *
 * An alphanumeric string is a string consisting of lowercase English letters and
 * digits.
 *
 *
 *
 * Example 1:
 *
 * Input: s = "dfa12321afd"
 * Output: 2
 * Explanation: The digits that appear in s are [1, 2, 3]. The second largest digit
 * is 2.
 *
 * Example 2:
 *
 * Input: s = "abc1111"
 * Output: -1
 * Explanation: The digits that appear in s are [1]. There is no second largest
 * digit. 
 *
 *
 *
 * Constraints:
 *
 * 	1 <= s.length <= 500
 * 	s consists of only lowercase English letters and digits.
 *
 * Example 1:
 * Input: s = "dfa12321afd"
 * Output: 2
 * Explanation: The digits that appear in s are [1, 2, 3]. The second largest digit is 2.
 *
 * Example 2:
 * Input: s = "abc1111"
 * Output: -1
 * Explanation: The digits that appear in s are [1]. There is no second largest digit.
 *
 * Constraints:
 * - 1 <= s.length <= 500
 * - s consists of only lowercase English letters and digits.
 *
 * Topics: Hash Table, String
 * Time Complexity: O(n)
 * Space Complexity: O(n)
 */

/*
 * Original Solution (java) — translate to Go:
 *
 * class Solution {
 *     public int secondHighest(String s) {
 *         int a = -1, b = -1;
 *         for (int i = 0; i < s.length(); ++i) {
 *             char c = s.charAt(i);
 *             if (Character.isDigit(c)) {
 *                 int v = c - '0';
 *                 if (v > a) {
 *                     b = a;
 *                     a = v;
 *                 } else if (v > b && v < a) {
 *                     b = v;
 *                 }
 *             }
 *         }
 *         return b;
 *     }
 * }
 */

package secondlargestdigitinastring

func solve() interface{} {
	// TODO: Implement Go solution
	return nil
}
