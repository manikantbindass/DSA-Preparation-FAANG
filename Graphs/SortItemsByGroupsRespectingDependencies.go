// LeetCode Problem 1203: Sort Items by Groups Respecting Dependencies
// Difficulty: Hard
// Link: https://leetcode.com/problems/sort-items-by-groups-respecting-dependencies/
// Approach: Topologically sort groups and items separately, then collect items by group.
// Time Complexity: O(n + m + e) for e prerequisites
// Space Complexity: O(n + m + e)

package sortitemsbygroupsrespectingdependencies

func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
	groups := append([]int(nil), group...)
	for i, id := range groups {
		if id < 0 {
			groups[i] = m
			m++
		}
	}
	itemEdges, groupEdges := make([][]int, n), make([][]int, m)
	for i, deps := range beforeItems {
		for _, j := range deps {
			itemEdges[j] = append(itemEdges[j], i)
			if a, b := groups[j], groups[i]; a != b {
				groupEdges[a] = append(groupEdges[a], b)
			}
		}
	}
	order := func(edges [][]int) []int {
		degree := make([]int, len(edges))
		for _, out := range edges {
			for _, v := range out {
				degree[v]++
			}
		}
		queue := make([]int, 0, len(edges))
		for i, d := range degree {
			if d == 0 {
				queue = append(queue, i)
			}
		}
		for i := 0; i < len(queue); i++ {
			for _, v := range edges[queue[i]] {
				degree[v]--
				if degree[v] == 0 {
					queue = append(queue, v)
				}
			}
		}
		return queue
	}
	items, ids := order(itemEdges), order(groupEdges)
	if len(items) != n || len(ids) != m {
		return []int{}
	}
	buckets := make([][]int, m)
	for _, i := range items {
		g := groups[i]
		buckets[g] = append(buckets[g], i)
	}
	result := make([]int, 0, n)
	for _, g := range ids {
		result = append(result, buckets[g]...)
	}
	return result
}
