/*
 * LeetCode Problem 1916: Find Center of Star Graph
 * Problem Number: 1916
 * Difficulty: Easy
 * Link: https://leetcode.com/problems/find-center-of-star-graph/
 *
 * There is an undirected star graph consisting of n nodes labeled from 1 to n. A
 * star graph is a graph where there is one center node and exactly n - 1 edges
 * that connect the center node with every other node.
 *
 * You are given a 2D integer array edges where each edges[i] = [ui, vi] indicates
 * that there is an edge between the nodes ui and vi. Return the center of the
 * given star graph.
 *
 *
 *
 * Example 1:
 *
 * Input: edges = [[1,2],[2,3],[4,2]]
 * Output: 2
 * Explanation: As shown in the figure above, node 2 is connected to every other
 * node, so 2 is the center.
 *
 * Example 2:
 *
 * Input: edges = [[1,2],[5,1],[1,3],[1,4]]
 * Output: 1
 *
 *
 *
 * Constraints:
 *
 * 	3 <= n <= 105
 * 	edges.length == n - 1
 * 	edges[i].length == 2
 * 	1 <= ui, vi <= n
 * 	ui != vi
 * 	The given edges represent a valid star graph.
 *
 * Example 1:
 * Input: edges = [[1,2],[2,3],[4,2]]
 * Output: 2
 * Explanation: As shown in the figure above, node 2 is connected to every other node, so 2 is the center.
 *
 * Example 2:
 * Input: edges = [[1,2],[5,1],[1,3],[1,4]]
 * Output: 1
 *
 * Constraints:
 * - 3 <= n <= 105
 * - edges.length == n - 1
 * - edges[i].length == 2
 * - 1 <= ui, vi <= n
 * - ui != vi
 * - The given edges represent a valid star graph.
 *
 * Topics: Graph Theory
 * Time Complexity: O(V + E) or O(n)
 * Space Complexity: O(1) to O(n)
 * Runtime: 0 ms
 * Memory: 42.6 MB
 */

/*
 * Original Solution (java) — translate to Go:
 *
 * class Solution {
 *     public int findCenter(int[][] edges) {
 *         int a = edges[0][0], b = edges[0][1];
 *         int c = edges[1][0], d = edges[1][1];
 *         return a == c || a == d ? a : b;
 *     }
 * }
 */

package findcenterofstargraph

func solve() interface{} {
	// TODO: Implement Go solution
	return nil
}
