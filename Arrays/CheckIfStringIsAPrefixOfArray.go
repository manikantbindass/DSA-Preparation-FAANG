/*
 * LeetCode Problem 2093: Check If String Is a Prefix of Array
 * Problem Number: 2093
 * Difficulty: Easy
 * Link: https://leetcode.com/problems/check-if-string-is-a-prefix-of-array/
 *
 * Given a string s and an array of strings words, determine whether s is a prefix
 * string of words.
 *
 * A string s is a prefix string of words if s can be made by concatenating the
 * first k strings in words for some positive k no larger than words.length.
 *
 * Return true if s is a prefix string of words, or false otherwise.
 *
 *
 *
 * Example 1:
 *
 * Input: s = "iloveleetcode", words = ["i","love","leetcode","apples"]
 * Output: true
 * Explanation:
 * s can be made by concatenating "i", "love", and "leetcode" together.
 *
 * Example 2:
 *
 * Input: s = "iloveleetcode", words = ["apples","i","love","leetcode"]
 * Output: false
 * Explanation:
 * It is impossible to make s using a prefix of arr.
 *
 *
 *
 * Constraints:
 *
 * 	1 <= words.length <= 100
 * 	1 <= words[i].length <= 20
 * 	1 <= s.length <= 1000
 * 	words[i] and s consist of only lowercase English letters.
 *
 * Example 1:
 * Input: s = "iloveleetcode", words = ["i","love","leetcode","apples"]
 * Output: true
 *
 * Example 2:
 * Input: s = "iloveleetcode", words = ["apples","i","love","leetcode"]
 * Output: false
 *
 * Constraints:
 * - 1 <= words.length <= 100
 * - 1 <= words[i].length <= 20
 * - 1 <= s.length <= 1000
 * - words[i] and s consist of only lowercase English letters.
 *
 * Topics: Array, Two Pointers, String
 * Time Complexity: See solution
 * Space Complexity: O(1) to O(n)
 * Runtime: 0 ms
 * Memory: 42 MB
 */

/*
 * Original Solution (java) — translate to Go:
 *
 * class Solution {
 *     public boolean isPrefixString(String s, String[] words) {
 *         StringBuilder t = new StringBuilder();
 *         for (var w : words) {
 *             t.append(w);
 *             if (t.length() > s.length()) {
 *                 return false;
 *             }
 *             if (t.length() == s.length()) {
 *                 return s.equals(t.toString());
 *             }
 *         }
 *         return false;
 *     }
 * }
 */

package checkifstringisaprefixofarray

func solve() interface{} {
	// TODO: Implement Go solution
	return nil
}
