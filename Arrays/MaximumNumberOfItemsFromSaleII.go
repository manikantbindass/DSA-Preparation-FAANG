// LeetCode Problem 3947: Maximum Number of Items From Sale II
// Difficulty: Medium
// Link: https://leetcode.com/problems/maximum-number-of-items-from-sale-ii/
// Approach: Count eligible partners by factor, then buy the cheapest discounted pairs first.
// Time Complexity: O(n log n)
// Space Complexity: O(n)

package maximumnumberofitemsfromsaleii

import "sort"

func maximumSaleItems(items [][]int, budget int) int {
	n := len(items)
	counts, eligible := make([]int, n+1), make([]int, n+1)
	for _, item := range items {
		counts[item[0]]++
	}
	for f := 1; f <= n; f++ {
		for multiple := f; multiple <= n; multiple += f {
			eligible[f] += counts[multiple]
		}
	}
	offers := append([][]int(nil), items...)
	sort.Slice(offers, func(i, j int) bool { return offers[i][1] < offers[j][1] })
	cheapest := offers[0][1]
	total := 0
	for _, offer := range offers {
		price := offer[1]
		// A pair replaces two full-price copies. An item cannot give itself away.
		if price >= 2*cheapest || price > budget {
			break
		}
		pairs := min(eligible[offer[0]]-1, budget/price)
		total += 2 * pairs
		budget -= price * pairs
	}
	return total + budget/cheapest
}
