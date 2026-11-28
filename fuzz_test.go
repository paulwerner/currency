package currency

import (
	"encoding/json"
	"math"
	"math/big"
	"strings"
	"testing"
	"unicode/utf8"
)

// The fuzz targets below double as property tests: "go test" runs each of
// them on its seed corpus, "go test -fuzz=<name>" explores further.

var intEdges = []int{
	0, 1, -1, 2, -2, 3, 5, 7, 10, 50, 99, 100, 101, 1999,
	math.MaxInt32, math.MinInt32, math.MaxInt32 - 1, math.MinInt32 + 1,
	math.MaxInt, math.MinInt, math.MaxInt - 1, math.MinInt + 1,
	math.MaxInt / 2, math.MinInt / 2, math.MaxInt/2 + 1, math.MinInt/2 - 1,
	math.MaxInt / 3, math.MinInt / 3,
}

func bigInt(x int) *big.Int { return big.NewInt(int64(x)) }

// fitsInt reports whether z is representable as an int and returns it
func fitsInt(z *big.Int) (int, bool) {
	if z.Cmp(bigInt(math.MinInt)) < 0 || z.Cmp(bigInt(math.MaxInt)) > 0 {
		return 0, false
	}
	return int(z.Int64()), true
}

// FuzzCalc checks the overflow-checked primitives against math/big: each
// must report exactly the representable results, and those correctly
func FuzzCalc(f *testing.F) {
	for _, x := range intEdges {
		for _, y := range intEdges {
			f.Add(int64(x), int64(y))
		}
	}
	f.Fuzz(func(t *testing.T, x64, y64 int64) {
		x, y := int(x64), int(y64) // truncates on 32-bit platforms, which is fine
		bx, by := bigInt(x), bigInt(y)

		check := func(op string, got int, ok bool, want *big.Int) {
			t.Helper()
			w, fits := fitsInt(want)
			if ok != fits || (ok && got != w) {
				t.Errorf("%s(%d, %d) = %d, %v; exact result %s", op, x, y, got, ok, want)
			}
		}
		z, ok := add(x, y)
		check("add", z, ok, new(big.Int).Add(bx, by))
		z, ok = sub(x, y)
		check("sub", z, ok, new(big.Int).Sub(bx, by))
		z, ok = mul(x, y)
		check("mul", z, ok, new(big.Int).Mul(bx, by))
		z, ok = neg(x)
		check("neg", z, ok, new(big.Int).Neg(bx))
		z, ok = abs(x)
		check("abs", z, ok, new(big.Int).Abs(bx))

		if z, ok = div(x, y); y == 0 {
			if ok {
				t.Errorf("div(%d, 0) reported ok", x)
			}
		} else {
			check("div", z, ok, new(big.Int).Quo(bx, by))
		}

		// round to the nearest multiple of a positive step, ties away
		// from zero: floor((2|x| + step) / 2step) * step, sign restored
		if step := y; step > 0 {
			bs := bigInt(step)
			q := new(big.Int).Mul(big.NewInt(2), new(big.Int).Abs(bx))
			q.Add(q, bs).Quo(q, new(big.Int).Mul(big.NewInt(2), bs)).Mul(q, bs)
			if x < 0 {
				q.Neg(q)
			}
			z, ok = round(x, step)
			if w, fits := fitsInt(q); fits {
				// round works on magnitudes, so it conservatively reports
				// an overflow where x or the exact result is loBound,
				// whose magnitude does not fit; never a wrong result
				if ok && z != w || !ok && x != math.MinInt && w != math.MinInt {
					t.Errorf("round(%d, %d) = %d, %v; exact result %s", x, step, z, ok, q)
				}
			} else if ok {
				t.Errorf("round(%d, %d) = %d, ok; exact result %s does not fit", x, step, z, q)
			}
		} else if _, ok = round(x, y); ok {
			t.Errorf("round(%d, %d) reported ok for a non-positive step", x, y)
		}
	})
}

// FuzzAlloc checks Amount.Alloc against math/big: it must succeed whenever
// the ratios are valid, each part must be the exact truncated share, and
// parts and leftover must sum up to the original amount
func FuzzAlloc(f *testing.F) {
	for _, x := range intEdges {
		f.Add(int64(x), int64(1), int64(1), int64(1))
		f.Add(int64(x), int64(50), int64(30), int64(20))
		f.Add(int64(x), int64(0), int64(math.MaxInt), int64(0))
		f.Add(int64(x), int64(math.MaxInt/2), int64(math.MaxInt/2), int64(1))
		f.Add(int64(x), int64(math.MaxInt), int64(1), int64(0))
		f.Add(int64(x), int64(3), int64(-1), int64(2))
		f.Add(int64(x), int64(0), int64(0), int64(0))
	}
	f.Fuzz(func(t *testing.T, x64, r1, r2, r3 int64) {
		x := int(x64)
		rs := []int{int(r1), int(r2), int(r3)}

		sum, valid := new(big.Int), true
		for _, r := range rs {
			valid = valid && r >= 0
			sum.Add(sum, bigInt(r))
		}
		_, sumFits := fitsInt(sum)
		valid = valid && sumFits && sum.Sign() > 0

		parts, rest, err := NewAmount(x, EUR).Alloc(rs...)
		if !valid {
			if err == nil {
				t.Fatalf("Alloc(%v) of %d succeeded for invalid ratios", rs, x)
			}
			return
		}
		if err != nil {
			t.Fatalf("Alloc(%v) of %d: unexpected error %v", rs, x, err)
		}
		if len(parts) != len(rs) {
			t.Fatalf("Alloc(%v) of %d returned %d parts", rs, x, len(parts))
		}
		total := bigInt(rest.Amount())
		for i, p := range parts {
			want := new(big.Int).Mul(bigInt(x), bigInt(rs[i]))
			want.Quo(want, sum) // truncates toward zero, like Go's /
			if bigInt(p.Amount()).Cmp(want) != 0 {
				t.Errorf("Alloc(%v) of %d: part %d = %d, want %s", rs, x, i, p.Amount(), want)
			}
			if !p.Currency().Equals(EUR) {
				t.Errorf("Alloc(%v) of %d: part %d has currency %v", rs, x, i, p.Currency())
			}
			total.Add(total, bigInt(p.Amount()))
		}
		if total.Cmp(bigInt(x)) != 0 {
			t.Errorf("Alloc(%v) of %d: parts and leftover sum up to %s", rs, x, total)
		}
		// the leftover is smaller than one unit per part and never
		// points away from the amount
		if r := rest.Amount(); r != 0 && (r < 0) != (x < 0) || r >= len(rs) || r <= -len(rs) {
			t.Errorf("Alloc(%v) of %d: leftover %d out of range", rs, x, r)
		}
	})
}

// FuzzSplit checks that the parts and the remainder of a split sum up to
// the original amount
func FuzzSplit(f *testing.F) {
	for _, x := range intEdges {
		for _, n := range []int{-1, 0, 1, 2, 3, 7, 100} {
			f.Add(int64(x), n)
		}
	}
	f.Fuzz(func(t *testing.T, x64 int64, n int) {
		x := int(x64)
		if n > 1000 {
			n %= 1000 // Split allocates n parts
		}
		parts, rest, err := NewAmount(x, USD).Split(n)
		if n <= 0 {
			if err == nil {
				t.Fatalf("Split(%d) of %d succeeded", n, x)
			}
			return
		}
		if err != nil {
			t.Fatalf("Split(%d) of %d: unexpected error %v", n, x, err)
		}
		if len(parts) != n {
			t.Fatalf("Split(%d) of %d returned %d parts", n, x, len(parts))
		}
		total := bigInt(rest.Amount())
		for _, p := range parts {
			if p.Amount() != parts[0].Amount() {
				t.Errorf("Split(%d) of %d: unequal parts", n, x)
			}
			total.Add(total, bigInt(p.Amount()))
		}
		if total.Cmp(bigInt(x)) != 0 {
			t.Errorf("Split(%d) of %d: parts and remainder sum up to %s", n, x, total)
		}
	})
}

// FuzzAmountJSON feeds arbitrary input to UnmarshalJSON: it must not
// panic, and whatever it accepts must survive a round trip unchanged
func FuzzAmountJSON(f *testing.F) {
	for _, s := range []string{
		`{"amount":1234,"currency":"EUR"}`,
		`{"amount":-1,"currency":"jpy"}`,
		`{"amount":9223372036854775807,"currency":"XXX"}`,
		`{"amount":-9223372036854775808,"currency":"BHD"}`,
		`{"amount":9223372036854775808,"currency":"EUR"}`,
		`{"amount":1.5,"currency":"EUR"}`,
		`{"amount":1e3,"currency":"EUR"}`,
		`{"amount":"1","currency":"EUR"}`,
		`{"amount":1,"currency":"EUR","amount":2}`,
		`{"amount":1,"currency":null}`,
		`{"amount":null,"currency":"EUR"}`,
		`{"AMOUNT":1,"Currency":"EUR"}`,
		`{"amount":1,"currency":"\u0000\u0000\u0000"}`,
		`{"amount":1,"currency":"\u00ff\u00ff\u00ff"}`,
		`null`, `[]`, `1`, `"EUR 1.00"`, `{}`, ``, `{`,
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, in []byte) {
		var a Amount
		if err := json.Unmarshal(in, &a); err != nil {
			if a != (Amount{}) {
				t.Errorf("Unmarshal(%q) failed but modified the amount to %v", in, a)
			}
			return
		}
		out, err := json.Marshal(a)
		if err != nil {
			t.Fatalf("Marshal(%v): unexpected error %v", a, err)
		}
		var back Amount
		if err := json.Unmarshal(out, &back); err != nil {
			t.Fatalf("Unmarshal(%s): unexpected error %v", out, err)
		}
		if back != a {
			t.Errorf("round trip of %q: %v became %v", in, a, back)
		}
	})
}

// FuzzCurrencyFromISO feeds arbitrary strings to the ISO code parser: it
// must not panic and accept nothing but 3 ASCII letters, canonicalized
func FuzzCurrencyFromISO(f *testing.F) {
	for _, s := range []string{
		"EUR", "eur", "eUr", "XXX", "xts", "ZZZ", "AAA", "ZWR", "ADP", "BTC",
		"", "E", "EU", "EURO", "EU ", " EU", "E\x00R", "\x00\x00\x00", "\xff\xff\xff",
		"€", "ÉUR", "EU\u0130", "123", "[[[", "{{{", "@@@", "```",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		c, err := CurrencyFromISO(s)
		if err != nil {
			if c != nil {
				t.Errorf("CurrencyFromISO(%q) returned a currency along with %v", s, err)
			}
			return
		}
		if len(s) != 3 || strings.ToUpper(s) != c.Code() {
			t.Errorf("CurrencyFromISO(%q) = %v", s, c)
		}
		again, err := CurrencyFromISO(c.Code())
		if err != nil || *again != *c {
			t.Errorf("CurrencyFromISO(%q) = %v, %v, want %v", c.Code(), again, err, c)
		}
	})
}

// FuzzDisplay feeds arbitrary locale tags and amounts to the formatters:
// they must not panic, emit valid UTF-8, and render exactly the amount's
// digits — the same digits String renders, never more, fewer or others
func FuzzDisplay(f *testing.F) {
	locales := []string{
		"", "en", "de-CH", "de_at", "FR-ch", "en-IN", "ar", "sv", "zh-Hant-TW",
		"root", "klingon", "-", "--", "_", "de-", "-de", "en--US", "x-private",
		"de-CH-1996", "en-u-nu-arab", "\x00", "\xff\xfe", "ⅮE", strings.Repeat("a-", 300),
	}
	codes := []string{"EUR", "JPY", "BHD", "CLF", "CHF", "SEK", "XXX", "SAR", "INR"}
	for i, l := range locales {
		f.Add(l, int64(intEdges[i%len(intEdges)]), codes[i%len(codes)])
		f.Add(l, int64(-123456789), codes[(i+1)%len(codes)])
	}
	for _, x := range intEdges {
		for _, c := range codes {
			f.Add("en-IN", int64(x), c)
		}
	}
	digits := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, s)
	}
	f.Fuzz(func(t *testing.T, locale string, x64 int64, code string) {
		cur, err := CurrencyFromISO(code)
		if err != nil {
			return
		}
		a := NewAmount(int(x64), *cur)
		// String is "<code> <plain decimal>"; codes hold no digits
		want := digits(a.String())
		for _, k := range []Kind{Standard, Accounting} {
			got := a.DisplayKind(locale, k)
			if !utf8.ValidString(got) {
				t.Errorf("DisplayKind(%q) of %v is not valid UTF-8: %q", locale, a, got)
			}
			if digits(got) != want {
				t.Errorf("DisplayKind(%q) of %v = %q, digits differ from %q", locale, a, got, want)
			}
		}
		if got := a.Display(locale); got != a.DisplayKind(locale, Standard) {
			t.Errorf("Display(%q) of %v = %q differs from DisplayKind(Standard)", locale, a, got)
		}
		_ = a.DisplayKind(locale, Cash)
	})
}
