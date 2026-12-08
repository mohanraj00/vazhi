package core

import (
	"math/big"
	"strings"
	"testing"
)

// The examples of N-3 and N-6.
func TestGrammars(t *testing.T) {
	for _, s := range []string{"10", "0.1", "-3", "0.000001", "0", "999999999.999999", "-0.5"} {
		if _, ok := parseDec(s); !ok {
			t.Errorf("parseDec(%q) failed", s)
		}
	}
	for _, s := range []string{"01", ".5", "1.", "+1", "1e3", "-0", "-0.00", "0.1234567", "1234567890", "", "-", "1..2",
		"1.2.3", " 1", "1 ", "--1", "1-"} {
		if _, ok := parseDec(s); ok {
			t.Errorf("parseDec(%q) passed", s)
		}
	}
	for _, s := range []string{"card-issued", "a1", "0", strings.Repeat("a", 64)} {
		if !validID(s) {
			t.Errorf("validID(%q) failed", s)
		}
	}
	for _, s := range []string{"Card", "card--issued", "-card", "card-", "card_issued", "", strings.Repeat("a", 65), "é"} {
		if validID(s) {
			t.Errorf("validID(%q) passed", s)
		}
	}
}

// The examples of R-9, and the scores of fixture A (section 10).
func TestExactValues(t *testing.T) {
	rounded := []struct {
		n     int64
		scale int
		want  string
	}{{5, 7, "0.000000"}, {15, 7, "0.000002"}, {25, 7, "0.000002"}, {-4, 7, "0.000000"}, {-15, 7, "-0.000002"},
		{-5, 7, "0.000000"}, {25, 1, "2.500000"}, {-14, 2, "-0.140000"}, {0, 0, "0.000000"}, {12345671234565, 7, "1234567.123456"},
		{12345671234575, 7, "1234567.123458"}, {2500001, 12, "0.000003"}, {999999, 6, "0.999999"}, {-7, 0, "-7.000000"}}
	for _, c := range rounded {
		if got := (dec{big.NewInt(c.n), c.scale}).round6(); got != c.want {
			t.Errorf("round6 of %d / 10^%d gave %s, not %s", c.n, c.scale, got, c.want)
		}
	}
	value := func(s string) dec {
		d, ok := parseDec(s)
		if !ok {
			t.Fatalf("parseDec(%q) failed", s)
		}
		return d
	}
	// The gain of address-shown is 7.2 - 3.6, and the score of ask-address is 0.6 × 3.6 - 0.2 = 1.96.
	gain := value("10").mul(value("0.9")).mul(value("0.8")).sub(value("10").mul(value("0.9")).mul(value("0.8")).mul(value("0.5")))
	score := value("0.6").mul(gain).sub(value("0.2"))
	if gain.cmp(value("3.6")) != 0 || score.cmp(value("1.96")) != 0 || score.round6() != "1.960000" {
		t.Errorf("the gain is %s and the score is %s", gain.round6(), score.round6())
	}
	if sum := value("-3").add(value("0.000001")); sum.sign() >= 0 || sum.cmp(value("-2.999999")) != 0 || zero.sign() != 0 {
		t.Errorf("the sum is %s", sum.round6())
	}
}
