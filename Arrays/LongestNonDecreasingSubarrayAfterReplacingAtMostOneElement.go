/*
 * LeetCode Problem 4098: Longest Non-Decreasing Subarray After Replacing at Most One Element
 * Problem Number: 4098
 * Difficulty: Medium
 * Link: https://leetcode.com/problems/longest-non-decreasing-subarray-after-replacing-at-most-one-element/
 *
 * You are given an integer array nums.
 *
 * You are allowed to replace at most one element in the array with any other
 * integer value of your choice.
 *
 * Return the length of the longest non-decreasing subarray that can be obtained
 * after performing at most one replacement.
 *
 * An array is said to be non-decreasing if each element is greater than or equal
 * to its previous one (if it exists).
 *
 *
 *
 * Example 1:
 *
 * Input: nums = [1,2,3,1,2]
 *
 * Output: 4
 *
 * Explanation:
 *
 * Replacing nums[3] = 1 with 3 gives the array [1, 2, 3, 3, 2].
 *
 * The longest non-decreasing subarray is [1, 2, 3, 3], which has a length of 4.
 *
 * Example 2:
 *
 * Input: nums = [2,2,2,2,2]
 *
 * Output: 5
 *
 * Explanation:
 *
 * All elements in nums are equal, so it is already non-decreasing and the entire
 * nums forms a subarray of length 5.
 *
 *
 *
 * Constraints:
 *
 * 	1 <= nums.length <= 105
 * 	-109 <= nums[i] <= 109​​​​​​​
 *
 * Example 1:
 * Input: nums = [1,2,3,1,2]
 * Output: 4
 *
 * Example 2:
 * Input: nums = [2,2,2,2,2]
 * Output: 5
 *
 * Constraints:
 * - 1 <= nums.length <= 105
 * - -109 <= nums[i] <= 109​​​​​​​
 *
 * Topics: Array, Dynamic Programming
 * Time Complexity: O(n²) typical DP
 * Space Complexity: O(n) or O(n²)
 * Runtime: 0 ms
 * Memory: 41.9 MB
 */

/*
 * Original Solution (java) — translate to Go:
 *
 * class Solution {
 *     public int longestSubarray(int[] nums) {
 *         int n = nums.length;
 *         int[] left = new int[n];
 *         int[] right = new int[n];
 *         Arrays.fill(left, 1);
 *         Arrays.fill(right, 1);
 *         int ans = 1;
 *         for (int i = 1; i < n; i++) {
 *             if (nums[i] >= nums[i - 1]) {
 *                 left[i] = left[i - 1] + 1;
 *                 ans = Math.max(ans, left[i]);
 *             }
 *         }
 *         for (int i = n - 2; i >= 0; i--) {
 *             if (nums[i] <= nums[i + 1]) {
 *                 right[i] = right[i + 1] + 1;
 *             }
 *         }
 *         for (int i = 0; i < n; i++) {
 *             int a = (i - 1 < 0) ? 0 : left[i - 1];
 *             int b = (i + 1 >= n) ? 0 : right[i + 1];
 *             if (i - 1 >= 0 && i + 1 < n && nums[i - 1] > nums[i + 1]) {
 *                 ans = Math.max(ans, Math.max(a + 1, b + 1));
 *             } else {
 *                 ans = Math.max(ans, a + b + 1);
 *             }
 *         }
 *         return ans;
 *     }
 * }
 */

package longestnondecreasingsubarrayafterreplacingatmostoneelement

func solve() interface{} {
	// TODO: Implement Go solution
	return nil
}
