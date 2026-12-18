package money

import (
	"math"
	"math/bits"
)

type calculator struct{}

func (c *calculator) add(a, b Amount) Amount {
	return a + b
}

func (c *calculator) subtract(a, b Amount) Amount {
	return a - b
}

func (c *calculator) multiply(a Amount, m int64) Amount {
	return a * m
}

func (c *calculator) divide(a Amount, d int64) Amount {
	return a / d
}

func (c *calculator) modulus(a Amount, d int64) Amount {
	return a % d
}

func (c *calculator) allocate(a Amount, r, s int64) Amount {
	if a == 0 || r == 0 || s == 0 {
		return 0
	}

	// a*r can overflow int64 for large amounts and ratios, which would
	// leave Allocate with an enormous leftover to distribute. Compute
	// the product in 128 bits instead; r <= s keeps the quotient within
	// int64 and guarantees the high word is smaller than s, as
	// bits.Div64 requires.
	neg := a < 0
	mag := uint64(a)
	if neg {
		mag = uint64(-(a + 1)) + 1
	}
	hi, lo := bits.Mul64(mag, uint64(r))
	q, _ := bits.Div64(hi, lo, uint64(s))
	if neg {
		return -Amount(q)
	}
	return Amount(q)
}

func (c *calculator) absolute(a Amount) Amount {
	if a < 0 {
		return -a
	}

	return a
}

func (c *calculator) negative(a Amount) Amount {
	if a > 0 {
		return -a
	}

	return a
}

func (c *calculator) round(a Amount, e int) Amount {
	if a == 0 {
		return 0
	}

	absam := c.absolute(a)
	exp := int64(math.Pow(10, float64(e)))
	m := absam % exp

	if m > (exp / 2) {
		absam += exp
	}

	absam = (absam / exp) * exp

	if a < 0 {
		a = -absam
	} else {
		a = absam
	}

	return a
}
