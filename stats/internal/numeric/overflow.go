package numeric

import "math"

// Returns the IEEE-754 sum, saturating finite overflow at the signed limit.
// Only an infinite rounded result from finite operands reports overflow, so
// MaxFloat64+1, which rounds back to MaxFloat64, does not overflow. Non-finite
// operands retain IEEE-754 behavior. See IEEE 754-2019, clause 7.4:
// https://standards.ieee.org/ieee/519/6210/.
func AddOverflow(left, right float64) (float64, bool) {
	sum := left + right
	if math.IsInf(sum, 0) && isFinite(left) && isFinite(right) {
		return math.Copysign(math.MaxFloat64, sum), true
	}
	return sum, false
}

// Returns the IEEE-754 product, saturating finite overflow at the signed limit.
// Only an infinite rounded result from finite operands reports overflow.
// Non-finite operands retain IEEE-754 behavior. See IEEE 754-2019, clause 7.4:
// https://standards.ieee.org/ieee/519/6210/.
func MultiplyOverflow(left, right float64) (float64, bool) {
	product := left * right
	if math.IsInf(product, 0) && isFinite(left) && isFinite(right) {
		return math.Copysign(math.MaxFloat64, product), true
	}
	return product, false
}
