package object

import "math/big"

func NumericFloat(v Value) (float64, bool) {
	switch n := v.(type) {
	case Angka:
		return float64(n), true
	case Bulat:
		return float64(n), true
	default:
		return 0, false
	}
}

func IsNumeric(v Value) bool {
	switch v.(type) {
	case Angka, Bulat:
		return true
	default:
		return false
	}
}

func CompareNumeric(left, right Value) (int, bool) {
	switch l := left.(type) {
	case Bulat:
		if r, ok := right.(Bulat); ok {
			if l < r {
				return -1, true
			}
			if l > r {
				return 1, true
			}
			return 0, true
		}
	case Angka:
		if r, ok := right.(Angka); ok {
			lf, rf := float64(l), float64(r)
			if lf < rf {
				return -1, true
			}
			if lf > rf {
				return 1, true
			}
			if lf == rf {
				return 0, true
			}
			return 0, false
		}
	}
	leftRat, leftOK := numericRat(left)
	rightRat, rightOK := numericRat(right)
	if !leftOK || !rightOK {
		return 0, false
	}
	return leftRat.Cmp(rightRat), true
}

func numericRat(v Value) (*big.Rat, bool) {
	switch n := v.(type) {
	case Bulat:
		return new(big.Rat).SetInt64(int64(n)), true
	case Angka:
		rat := new(big.Rat).SetFloat64(float64(n))
		if rat == nil {
			return nil, false
		}
		return rat, true
	default:
		return nil, false
	}
}

func AddInt64(a, b int64) (int64, bool) {
	if b > 0 && a > (1<<63-1)-b {
		return 0, false
	}
	if b < 0 && a < (-1<<63)-b {
		return 0, false
	}
	return a + b, true
}

func SubInt64(a, b int64) (int64, bool) {
	if b > 0 && a < (-1<<63)+b {
		return 0, false
	}
	if b < 0 && a > (1<<63-1)+b {
		return 0, false
	}
	return a - b, true
}

func MulInt64(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	if (a == -1<<63 && b == -1) || (b == -1<<63 && a == -1) {
		return 0, false
	}
	result := a * b
	if result/b != a {
		return 0, false
	}
	return result, true
}

func NegInt64(a int64) (int64, bool) {
	if a == -1<<63 {
		return 0, false
	}
	return -a, true
}
