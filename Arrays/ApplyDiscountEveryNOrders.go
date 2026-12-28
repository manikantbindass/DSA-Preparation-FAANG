// LeetCode Problem 1357: Apply Discount Every n Orders
// Difficulty: Medium
// Link: https://leetcode.com/problems/apply-discount-every-n-orders/
// Approach: Look up unit prices and count orders modulo the discount period.
// Time Complexity: O(p) to initialize, O(k) per order of k products
// Space Complexity: O(p) for p products

package applydiscounteverynorders

type Cashier struct {
	period, discount, orders int
	prices                   map[int]int
}

func Constructor(n int, discount int, products []int, prices []int) Cashier {
	c := Cashier{period: n, discount: discount, prices: make(map[int]int, len(products))}
	for i, id := range products {
		c.prices[id] = prices[i]
	}
	return c
}
func (c *Cashier) GetBill(product []int, amount []int) float64 {
	total := 0.0
	for i, id := range product {
		total += float64(c.prices[id]) * float64(amount[i])
	}
	c.orders = (c.orders + 1) % c.period
	if c.orders == 0 {
		return total * float64(100-c.discount) / 100
	}
	return total
}
