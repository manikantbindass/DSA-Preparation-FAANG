/*
 * LeetCode Problem 1307: Ugly Number III
 * Problem Number: 1307
 * Difficulty: Medium
 * Link: https://leetcode.com/problems/ugly-number-iii/
 *
 * An ugly number is a positive integer that is divisible by a, b, or c.
 *
 * Given four integers n, a, b, and c, return the nth ugly number.
 *
 *
 *
 * Example 1:
 *
 * Input: n = 3, a = 2, b = 3, c = 5
 * Output: 4
 * Explanation: The ugly numbers are 2, 3, 4, 5, 6, 8, 9, 10... The 3rd is 4.
 *
 * Example 2:
 *
 * Input: n = 4, a = 2, b = 3, c = 4
 * Output: 6
 * Explanation: The ugly numbers are 2, 3, 4, 6, 8, 9, 10, 12... The 4th is 6.
 *
 * Example 3:
 *
 * Input: n = 5, a = 2, b = 11, c = 13
 * Output: 10
 * Explanation: The ugly numbers are 2, 4, 6, 8, 10, 11, 12, 13... The 5th is 10.
 *
 *
 *
 * Constraints:
 *
 * 	1 <= n, a, b, c <= 109
 * 	1 <= a * b * c <= 1018
 * 	It is guaranteed that the result will be in range [1, 2 * 109].
 *
 * Example 1:
 * Input: n = 3, a = 2, b = 3, c = 5
 * Output: 4
 * Explanation: The ugly numbers are 2, 3, 4, 5, 6, 8, 9, 10... The 3rd is 4.
 *
 * Example 2:
 * Input: n = 4, a = 2, b = 3, c = 4
 * Output: 6
 * Explanation: The ugly numbers are 2, 3, 4, 6, 8, 9, 10, 12... The 4th is 6.
 *
 * Example 3:
 * Input: n = 5, a = 2, b = 11, c = 13
 * Output: 10
 * Explanation: The ugly numbers are 2, 4, 6, 8, 10, 11, 12, 13... The 5th is 10.
 *
 * Constraints:
 * - 1 <= n, a, b, c <= 109
 * - 1 <= a * b * c <= 1018
 * - It is guaranteed that the result will be in range [1, 2 * 109].
 *
 * Topics: Math, Binary Search, Combinatorics, Number Theory, Least Common Multiple, Euclidean Algorithm, Greatest Common Divisor, Inclusion-Exclusion Principle
 * Time Complexity: O(log n)
 * Space Complexity: O(1) to O(n)
 * Runtime: 0 ms
 * Memory: 41 MB
 */

/*
 * Original Solution (java) — translate to Go:
 *
 * class Solution {
 *     public int nthUglyNumber(int n, int a, int b, int c) {
 *         long ab = lcm(a, b);
 *         long bc = lcm(b, c);
 *         long ac = lcm(a, c);
 *         long abc = lcm(ab, c);
 *         long l = 1, r = 2000000000;
 *         while (l < r) {
 *             long mid = (l + r) >> 1;
 *             if (mid / a + mid / b + mid / c - mid / ab - mid / bc - mid / ac + mid / abc >= n) {
 *                 r = mid;
 *             } else {
 *                 l = mid + 1;
 *             }
 *         }
 *         return (int) l;
 *     }
 *     private long gcd(long a, long b) {
 *         return b == 0 ? a : gcd(b, a % b);
 *     }
 *     private long lcm(long a, long b) {
 *         return a * b / gcd(a, b);
 *     }
 * }
 */

package uglynumberiii

func solve() interface{} {
	// TODO: Implement Go solution
	return nil
}
