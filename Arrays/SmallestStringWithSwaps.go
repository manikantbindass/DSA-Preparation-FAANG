/*
 * LeetCode Problem 1308: Smallest String With Swaps
 * Problem Number: 1308
 * Difficulty: Medium
 * Link: https://leetcode.com/problems/smallest-string-with-swaps/
 *
 * You are given a string s, and an array of pairs of indices in the string pairs
 * where pairs[i] = [a, b] indicates 2 indices(0-indexed) of the string.
 *
 * You can swap the characters at any pair of indices in the given pairs any number
 * of times.
 *
 * Return the lexicographically smallest string that s can be changed to after
 * using the swaps.
 *
 *
 *
 * Example 1:
 *
 * Input: s = "dcab", pairs = [[0,3],[1,2]]
 * Output: "bacd"
 * Explaination: 
 * Swap s[0] and s[3], s = "bcad"
 * Swap s[1] and s[2], s = "bacd"
 *
 * Example 2:
 *
 * Input: s = "dcab", pairs = [[0,3],[1,2],[0,2]]
 * Output: "abcd"
 * Explaination: 
 * Swap s[0] and s[3], s = "bcad"
 * Swap s[0] and s[2], s = "acbd"
 * Swap s[1] and s[2], s = "abcd"
 *
 * Example 3:
 *
 * Input: s = "cba", pairs = [[0,1],[1,2]]
 * Output: "abc"
 * Explaination: 
 * Swap s[0] and s[1], s = "bca"
 * Swap s[1] and s[2], s = "bac"
 * Swap s[0] and s[1], s = "abc"
 *
 *
 *
 * Constraints:
 *
 * 	1 <= s.length <= 10^5
 * 	0 <= pairs.length <= 10^5
 * 	0 <= pairs[i][0], pairs[i][1] < s.length
 * 	s only contains lower case English letters.
 *
 * Example 1:
 * Input: s = "dcab", pairs = [[0,3],[1,2]]
 * Output: "bacd"
 *
 * Example 2:
 * Input: s = "dcab", pairs = [[0,3],[1,2],[0,2]]
 * Output: "abcd"
 *
 * Example 3:
 * Input: s = "cba", pairs = [[0,1],[1,2]]
 * Output: "abc"
 *
 * Constraints:
 * - 1 <= s.length <= 10^5
 * - 0 <= pairs.length <= 10^5
 * - 0 <= pairs[i][0], pairs[i][1] < s.length
 * - s only contains lower case English letters.
 *
 * Topics: Array, Hash Table, String, Depth-First Search, Breadth-First Search, Union-Find, Sorting
 * Time Complexity: O(n log n)
 * Space Complexity: O(n)
 * Runtime: 0 ms
 * Memory: 42.3 MB
 */

/*
 * Original Solution (java) — translate to Go:
 *
 * class Solution {
 *     private int[] p;
 *     public String smallestStringWithSwaps(String s, List<List<Integer>> pairs) {
 *         int n = s.length();
 *         p = new int[n];
 *         List<Character>[] d = new List[n];
 *         for (int i = 0; i < n; ++i) {
 *             p[i] = i;
 *             d[i] = new ArrayList<>();
 *         }
 *         for (var pair : pairs) {
 *             int a = pair.get(0), b = pair.get(1);
 *             p[find(a)] = find(b);
 *         }
 *         char[] cs = s.toCharArray();
 *         for (int i = 0; i < n; ++i) {
 *             d[find(i)].add(cs[i]);
 *         }
 *         for (var e : d) {
 *             e.sort((a, b) -> b - a);
 *         }
 *         for (int i = 0; i < n; ++i) {
 *             var e = d[find(i)];
 *             cs[i] = e.remove(e.size() - 1);
 *         }
 *         return String.valueOf(cs);
 *     }
 *     private int find(int x) {
 *         if (p[x] != x) {
 *             p[x] = find(p[x]);
 *         }
 *         return p[x];
 *     }
 * }
 */

package smalleststringwithswaps

func solve() interface{} {
	// TODO: Implement Go solution
	return nil
}
