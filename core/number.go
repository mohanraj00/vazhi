package core

import "math/big"

// validID does the ID grammar of N-4: [a-z0-9]+(-[a-z0-9]+)*, with 64 bytes maximum.
func validID(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	hyphen := true // A hyphen is not permitted at this position.
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z' || c >= '0' && c <= '9':
			hyphen = false
		case c == '-' && !hyphen:
			hyphen = true
		default:
			return false
		}
	}
	return !hyphen
}

// dec is the exact value n / 10^scale. The rule has no division, so each value of a calculation
// is a fraction with a power of ten as its denominator (P-3).
type dec struct {
	n     *big.Int
	scale int
}

var (
	zero = dec{big.NewInt(0), 0}
	one  = dec{big.NewInt(1), 0}
	ten  = big.NewInt(10)
)

func pow10(n int) *big.Int {
	return new(big.Int).Exp(ten, big.NewInt(int64(n)), nil)
}

// parseDec reads a decimal of N-2: -?(0|[1-9][0-9]*)(\.[0-9]{1,6})?, with 9 digits maximum before the point
// and no minus sign on a value of zero.
func parseDec(s string) (dec, bool) {
	digits := s
	if len(s) > 0 && s[0] == '-' {
		digits = s[1:]
	}
	whole, scale := len(digits), 0
	for i := 0; i < len(digits); i++ {
		switch c := digits[i]; {
		case c >= '0' && c <= '9':
		case c == '.' && whole == len(digits):
			whole, scale = i, len(digits)-i-1
		default:
			return dec{}, false
		}
	}
	if whole == 0 || whole > 9 || (whole > 1 && digits[0] == '0') || (whole < len(digits) && (scale < 1 || scale > 6)) {
		return dec{}, false
	}
	n, _ := new(big.Int).SetString(digits[:whole]+digits[len(digits)-scale:], 10)
	if len(digits) != len(s) {
		if n.Sign() == 0 {
			return dec{}, false
		}
		n.Neg(n)
	}
	return dec{n, scale}, true
}

func (a dec) mul(b dec) dec {
	return dec{new(big.Int).Mul(a.n, b.n), a.scale + b.scale}
}

// align gives the two numerators at the larger scale of the two values.
func align(a, b dec) (*big.Int, *big.Int, int) {
	x, y := a.n, b.n
	switch {
	case a.scale < b.scale:
		x = new(big.Int).Mul(x, pow10(b.scale-a.scale))
	case a.scale > b.scale:
		y = new(big.Int).Mul(y, pow10(a.scale-b.scale))
	}
	return x, y, max(a.scale, b.scale)
}

func (a dec) add(b dec) dec {
	x, y, scale := align(a, b)
	return dec{new(big.Int).Add(x, y), scale}
}

func (a dec) sub(b dec) dec {
	x, y, scale := align(a, b)
	return dec{new(big.Int).Sub(x, y), scale}
}

func (a dec) cmp(b dec) int {
	x, y, _ := align(a, b)
	return x.Cmp(y)
}

func (a dec) sign() int {
	return a.n.Sign()
}

// round6 gives the value with exactly 6 fraction digits, rounded half to even (R-9).
func (a dec) round6() string {
	n := new(big.Int)
	if a.scale <= 6 {
		n.Mul(a.n, pow10(6-a.scale))
	} else {
		divisor, rest := pow10(a.scale-6), new(big.Int)
		n.QuoRem(a.n, divisor, rest)
		// QuoRem rounds to zero. The rest decides if the last digit goes away from zero.
		half := rest.Abs(rest).Lsh(rest, 1).Cmp(divisor)
		if half > 0 || (half == 0 && n.Bit(0) == 1) {
			n.Add(n, big.NewInt(int64(a.n.Sign())))
		}
	}
	text := n.Text(10)
	sign := ""
	if text[0] == '-' {
		sign, text = "-", text[1:]
	}
	for len(text) < 7 {
		text = "0" + text
	}
	return sign + text[:len(text)-6] + "." + text[len(text)-6:]
}
