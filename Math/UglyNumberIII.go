// LeetCode Problem 1201: Ugly Number III
// Difficulty: Medium
// Link: https://leetcode.com/problems/ugly-number-iii/
// Approach: Binary search the first value whose inclusion-exclusion count reaches n.
// Time Complexity: O(log U) for upper bound U and bounded divisors
// Space Complexity: O(1)

package uglynumberiii

func nthUglyNumber(n int, a int, b int, c int) int {
	lcm := func(x, y int64) int64 {
		u, v := x, y
		for v != 0 {
			u, v = v, u%v
		}
		return x / u * y
	}
	x, y, z := int64(a), int64(b), int64(c)
	xy, xz, yz := lcm(x, y), lcm(x, z), lcm(y, z)
	xyz := lcm(xy, z)
	lo, hi := int64(1), int64(2_000_000_000)
	for lo < hi {
		mid := (lo + hi) / 2
		count := mid/x + mid/y + mid/z - mid/xy - mid/xz - mid/yz + mid/xyz
		if count >= int64(n) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return int(lo)
}
