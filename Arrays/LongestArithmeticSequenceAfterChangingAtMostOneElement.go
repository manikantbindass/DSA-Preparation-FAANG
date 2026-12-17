/*
 * LeetCode Problem 4230: Longest Arithmetic Sequence After Changing At Most One Element
 * Problem Number: 4230
 * Difficulty: Medium
 * Link: https://leetcode.com/problems/longest-arithmetic-sequence-after-changing-at-most-one-element/
 *
 * You are given an integer array nums.
 *
 * A subarray is arithmetic if the difference between consecutive elements in the
 * subarray is constant.
 *
 * You can replace at most one element in nums with any integer. Then, you select
 * an arithmetic subarray from nums.
 *
 * Return an integer denoting the maximum length of the arithmetic subarray you can
 * select.
 *
 *
 *
 * Example 1:
 *
 * Input: nums = [9,7,5,10,1]
 *
 * Output: 5
 *
 * Explanation:
 *
 * 	Replace nums[3] = 10 with 3. The array becomes [9, 7, 5, 3, 1].
 * 	Select the subarray [9, 7, 5, 3, 1], which is arithmetic because consecutive
 * elements have a common difference of -2.
 *
 * Example 2:
 *
 * Input: nums = [1,2,6,7]
 *
 * Output: 3
 *
 * Explanation:
 *
 * 	Replace nums[0] = 1 with -2. The array becomes [-2, 2, 6, 7].
 * 	Select the subarray [-2, 2, 6, 7], which is arithmetic because consecutive
 * elements have a common difference of 4.
 *
 *
 *
 * Constraints:
 *
 * 	4 <= nums.length <= 105
 * 	1 <= nums[i] <= 105
 *
 * Example 1:
 * Input: nums = [9,7,5,10,1]
 * Output: 5
 *
 * Example 2:
 * Input: nums = [1,2,6,7]
 * Output: 3
 *
 * Constraints:
 * - 4 <= nums.length <= 105
 * - 1 <= nums[i] <= 105
 *
 * Topics: Array, Enumeration
 * Time Complexity: See solution
 * Space Complexity: O(1) to O(n)
 */

/*
 * Original Solution (java) — translate to Go:
 *
 * class Solution {
 *     public int longestArithmetic(int[] nums) {
 *         int n = nums.length;
 *         int[] d = new int[n];
 *         for (int i = 1; i < n; i++) {
 *             d[i] = nums[i] - nums[i - 1];
 *         }
 *         int[] f = new int[n];
 *         int[] g = new int[n];
 *         Arrays.fill(f, 2);
 *         Arrays.fill(g, 2);
 *         f[0] = 1;
 *         g[n - 1] = 1;
 *         for (int i = 2; i < n; i++) {
 *             if (d[i] == d[i - 1]) {
 *                 f[i] = f[i - 1] + 1;
 *             }
 *         }
 *         for (int i = n - 3; i >= 0; i--) {
 *             if (d[i + 1] == d[i + 2]) {
 *                 g[i] = g[i + 1] + 1;
 *             }
 *         }
 * 
 *         int ans = 3;
 *         for (int i = 0; i < n; i++) {
 *             ans = Math.max(ans, Math.max(f[i], g[i]));
 *             if (i > 0) {
 *                 ans = Math.max(ans, f[i - 1] + 1);
 *             }
 *             if (i + 1 < n) {
 *                 ans = Math.max(ans, g[i + 1] + 1);
 *             }
 *             if (i > 0 && i < n - 1) {
 *                 int diff = nums[i + 1] - nums[i - 1];
 *                 if (diff % 2 == 0) {
 *                     diff /= 2;
 *                     int k = 3;
 *                     if (i > 1 && diff == d[i - 1]) {
 *                         k += f[i - 1] - 1;
 *                     }
 *                     if (i < n - 2 && diff == d[i + 2]) {
 *                         k += g[i + 1] - 1;
 *                     }
 *                     ans = Math.max(ans, k);
 *                 }
 *             }
 *         }
 *         return ans;
 *     }
 * }
 */

package longestarithmeticsequenceafterchangingatmostoneelement

func solve() interface{} {
	// TODO: Implement Go solution
	return nil
}
