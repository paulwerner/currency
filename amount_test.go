package currency

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"testing"
)

func TestAmount_New(t *testing.T) {
	a := NewAmount(1234, EUR)
	if a.Amount() != 1234 {
		t.Errorf("Amount() = %v, want 1234", a.Amount())
	}
	if !a.Currency().Equals(EUR) {
		t.Errorf("Currency() = %v, want EUR", a.Currency())
	}
}

func TestAmount_NewFromISO(t *testing.T) {
	a, err := NewFromISO(500, "USD")
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if a.Amount() != 500 || !a.Currency().Equals(USD) {
		t.Errorf("got %v, want USD 5.00", a)
	}

	// XXX is valid and yields the canonical undefined currency
	a, err = NewFromISO(1, "XXX")
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if !a.Currency().Equals(XXX) {
		t.Errorf("currency = %v, want XXX", a.Currency())
	}

	if _, err = NewFromISO(1, "invalid"); !errors.Is(err, ErrISOCodeMalformed) {
		t.Errorf("err = %v, want ErrISOCodeMalformed", err)
	}
	if _, err = NewFromISO(1, "BTC"); !errors.Is(err, ErrISOCodeNotRecognized) {
		t.Errorf("err = %v, want ErrISOCodeNotRecognized", err)
	}
}

func TestAmount_ZeroValue(t *testing.T) {
	var a Amount
	if !a.IsZero() {
		t.Error("zero Amount should be zero")
	}
	if got := a.Currency().Code(); got != "XXX" {
		t.Errorf("zero Amount currency = %q, want XXX", got)
	}
	if got := a.String(); got != "XXX 0.00" {
		t.Errorf("zero Amount String() = %q, want \"XXX 0.00\"", got)
	}
}

func TestAmount_Arithmetic(t *testing.T) {
	m := NewAmount(10, EUR)

	// Addition
	m2 := NewAmount(2, EUR)

	sum, err := m.Add(m2)
	if err != nil {
		t.Errorf("err not nil, got %v", err)
	}
	if sum.Amount() != 12 {
		t.Errorf("sum.value != %v", 12)
	}
	if !sum.Currency().Equals(EUR) {
		t.Errorf("sum.currency != %v", sum.Currency())
	}

	// Subtraction
	diff, err := m.Sub(m2)
	if err != nil {
		t.Errorf("err not nil, got %v", err)
	}
	if diff.Amount() != 8 {
		t.Errorf("diff.value != %v, got %v", 8, diff.Amount())
	}
	if !diff.Currency().Equals(EUR) {
		t.Errorf("diff.currency != %v", diff.Currency())
	}

	// Multiplication
	prod, err := m.Mul(2)
	if err != nil {
		t.Errorf("err not nil, got %v", err)
	}
	if prod.Amount() != 20 {
		t.Errorf("prod.value != %v, got %v", 20, prod.Amount())
	}
	if !prod.Currency().Equals(EUR) {
		t.Errorf("prod.currency != %v", prod.Currency())
	}

	// Split
	ps, r, err := m.Split(2)
	if err != nil {
		t.Errorf("err not nil, got %v", err)
	}
	if len(ps) != 2 {
		t.Errorf("ps.len != 2, got %v", len(ps))
	}
	if r.Amount() != 0 {
		t.Errorf("remainder != 0, got %v", r.Amount())
	}
	for i, p := range ps {
		if p.Amount() != 5 {
			t.Errorf("ps[%v].value != 5, got %v", i, p.Amount())
		}
		if !p.Currency().Equals(EUR) {
			t.Errorf("ps[%v].currency != EUR, got %v", i, p.Currency())
		}
	}

	// Allocation
	ms, rem, err := m.Alloc(11, 11, 11)
	if err != nil {
		t.Errorf("err not nil, got %v", err)
	}
	if rem.Amount() != 1 {
		t.Errorf("expected remainder value to be 1, got %v", rem.Amount())
	}
	if !rem.Currency().Equals(EUR) {
		t.Errorf("expected currency to be EUR, got %v", rem.Currency())
	}
	if len(ms) != 3 {
		t.Errorf("expected parties to be 3, got %v", len(ms))
	}
	for i := 0; i < 3; i++ {
		if ms[i].Amount() != 3 {
			t.Errorf("expected %v. party allocation value to be 3, got %v", i, ms[i].Amount())
		}
		if !ms[i].Currency().Equals(EUR) {
			t.Errorf("expected %v. party allocation currency to be EUR, got %v", i, ms[i].Currency())
		}
	}
}

func TestAmount_CurrencyMismatch(t *testing.T) {
	eur := NewAmount(10, EUR)
	usd := NewAmount(10, USD)

	if _, err := eur.Add(usd); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("Add: err = %v, want ErrCurrencyMismatch", err)
	}
	if _, err := eur.Sub(usd); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("Sub: err = %v, want ErrCurrencyMismatch", err)
	}
	if _, err := eur.Cmp(usd); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("Cmp: err = %v, want ErrCurrencyMismatch", err)
	}
	if _, err := eur.GreaterThan(usd); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("GreaterThan: err = %v, want ErrCurrencyMismatch", err)
	}
	if _, err := eur.LessThanOrEqual(usd); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("LessThanOrEqual: err = %v, want ErrCurrencyMismatch", err)
	}
	if eur.SameCurrency(usd) {
		t.Error("SameCurrency(EUR, USD) = true, want false")
	}
	if eur.Equals(usd) {
		t.Error("Equals(EUR 10, USD 10) = true, want false")
	}
}

func TestAmount_Overflow(t *testing.T) {
	max := NewAmount(math.MaxInt, EUR)
	min := NewAmount(math.MinInt, EUR)
	one := NewAmount(1, EUR)

	if _, err := max.Add(one); !errors.Is(err, ErrInvalidOperation) {
		t.Errorf("Add overflow: err = %v, want ErrInvalidOperation", err)
	}
	if _, err := min.Sub(one); !errors.Is(err, ErrInvalidOperation) {
		t.Errorf("Sub overflow: err = %v, want ErrInvalidOperation", err)
	}
	if _, err := max.Mul(2); !errors.Is(err, ErrInvalidOperation) {
		t.Errorf("Mul overflow: err = %v, want ErrInvalidOperation", err)
	}
	if _, err := min.Abs(); !errors.Is(err, ErrInvalidOperation) {
		t.Errorf("Abs overflow: err = %v, want ErrInvalidOperation", err)
	}
	if _, err := min.Neg(); !errors.Is(err, ErrInvalidOperation) {
		t.Errorf("Neg overflow: err = %v, want ErrInvalidOperation", err)
	}
}

func TestAmount_SplitErrors(t *testing.T) {
	a := NewAmount(10, EUR)
	for _, n := range []int{0, -1} {
		if _, _, err := a.Split(n); !errors.Is(err, ErrInvalidSplitNumber) {
			t.Errorf("Split(%v): err = %v, want ErrInvalidSplitNumber", n, err)
		}
	}
}

func TestAmount_SplitNegativeAmount(t *testing.T) {
	a := NewAmount(-10, EUR)
	ps, r, err := a.Split(3)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	sum := r.Amount()
	for _, p := range ps {
		sum += p.Amount()
	}
	if sum != -10 {
		t.Errorf("parts and remainder sum to %v, want -10", sum)
	}
}

func TestAmount_AllocErrors(t *testing.T) {
	a := NewAmount(10, EUR)

	if _, _, err := a.Alloc(); !errors.Is(err, ErrNoRatiosSpecified) {
		t.Errorf("Alloc(): err = %v, want ErrNoRatiosSpecified", err)
	}
	if _, _, err := a.Alloc(1, -1); !errors.Is(err, ErrInvalidOperation) {
		t.Errorf("Alloc(1, -1): err = %v, want ErrInvalidOperation", err)
	}
	if _, _, err := a.Alloc(0, 0); !errors.Is(err, ErrInvalidOperation) {
		t.Errorf("Alloc(0, 0): err = %v, want ErrInvalidOperation", err)
	}
}

func TestAmount_AllocSumsToOriginal(t *testing.T) {
	a := NewAmount(1001, EUR)
	ms, lo, err := a.Alloc(50, 30, 20)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	sum := lo.Amount()
	for _, m := range ms {
		sum += m.Amount()
	}
	if sum != 1001 {
		t.Errorf("parts and leftover sum to %v, want 1001", sum)
	}
	if ms[0].Amount() != 500 || ms[1].Amount() != 300 || ms[2].Amount() != 200 {
		t.Errorf("parts = %v %v %v, want 500 300 200",
			ms[0].Amount(), ms[1].Amount(), ms[2].Amount())
	}
	if lo.Amount() != 1 {
		t.Errorf("leftover = %v, want 1", lo.Amount())
	}
}

func TestAmount_Round(t *testing.T) {
	for i, tc := range []struct {
		value int
		cur   Currency
		kind  Kind
		want  int
	}{
		// standard rounding is a no-op for amounts in minor units
		{1234, EUR, Standard, 1234},
		{1234, JPY, Standard, 1234},
		{-1234, EUR, Accounting, -1234},

		// CHF cash rounds to 0.05
		{102, CHF, Cash, 100},
		{103, CHF, Cash, 105},
		{-102, CHF, Cash, -100},
		{-103, CHF, Cash, -105},

		// DKK cash rounds to 0.50
		{1224, DKK, Cash, 1200},
		{1225, DKK, Cash, 1250},

		// SEK cash rounds to whole kronor (cash scale 0)
		{149, SEK, Cash, 100},
		{150, SEK, Cash, 200},

		// USD and JPY have no special cash rounding
		{1234, USD, Cash, 1234},
		{1234, JPY, Cash, 1234},
	} {
		a := NewAmount(tc.value, tc.cur)
		r, err := a.Round(tc.kind)
		if err != nil {
			t.Errorf("[%v] %v %v: unexpected error %v", i, tc.value, &tc.cur, err)
			continue
		}
		if r.Amount() != tc.want {
			t.Errorf("[%v] %v %v: got %v, want %v", i, tc.value, &tc.cur, r.Amount(), tc.want)
		}
		if !r.Currency().Equals(tc.cur) {
			t.Errorf("[%v]: currency changed to %v", i, r.Currency())
		}
	}
}

func TestAmount_Comparisons(t *testing.T) {
	small := NewAmount(5, EUR)
	big := NewAmount(10, EUR)
	alsoBig := NewAmount(10, EUR)

	for i, tc := range []struct {
		a, b    *Amount
		wantCmp int
	}{
		{small, big, -1},
		{big, small, 1},
		{big, alsoBig, 0},
	} {
		c, err := tc.a.Cmp(tc.b)
		if err != nil {
			t.Errorf("[%v] Cmp: unexpected error %v", i, err)
		}
		if c != tc.wantCmp {
			t.Errorf("[%v] Cmp = %v, want %v", i, c, tc.wantCmp)
		}

		gt, _ := tc.a.GreaterThan(tc.b)
		if want := tc.wantCmp > 0; gt != want {
			t.Errorf("[%v] GreaterThan = %v, want %v", i, gt, want)
		}
		gte, _ := tc.a.GreaterThanOrEqual(tc.b)
		if want := tc.wantCmp >= 0; gte != want {
			t.Errorf("[%v] GreaterThanOrEqual = %v, want %v", i, gte, want)
		}
		lt, _ := tc.a.LessThan(tc.b)
		if want := tc.wantCmp < 0; lt != want {
			t.Errorf("[%v] LessThan = %v, want %v", i, lt, want)
		}
		lte, _ := tc.a.LessThanOrEqual(tc.b)
		if want := tc.wantCmp <= 0; lte != want {
			t.Errorf("[%v] LessThanOrEqual = %v, want %v", i, lte, want)
		}
	}

	if !big.Equals(alsoBig) {
		t.Error("Equals(EUR 10, EUR 10) = false, want true")
	}
}

func TestAmount_Predicates(t *testing.T) {
	pos := NewAmount(1, EUR)
	zero := NewAmount(0, EUR)
	negV := NewAmount(-1, EUR)

	if !pos.IsPositive() || pos.IsZero() || pos.IsNegative() {
		t.Error("1 should be positive only")
	}
	if zero.IsPositive() || !zero.IsZero() || zero.IsNegative() {
		t.Error("0 should be zero only, neither positive nor negative")
	}
	if negV.IsPositive() || negV.IsZero() || !negV.IsNegative() {
		t.Error("-1 should be negative only")
	}
}

func TestAmount_AbsNeg(t *testing.T) {
	a := NewAmount(-5, EUR)

	abs, err := a.Abs()
	if err != nil {
		t.Fatalf("Abs: unexpected error %v", err)
	}
	if abs.Amount() != 5 {
		t.Errorf("Abs = %v, want 5", abs.Amount())
	}

	neg, err := a.Neg()
	if err != nil {
		t.Fatalf("Neg: unexpected error %v", err)
	}
	if neg.Amount() != 5 {
		t.Errorf("Neg(-5) = %v, want 5", neg.Amount())
	}
	neg2, err := neg.Neg()
	if err != nil {
		t.Fatalf("Neg: unexpected error %v", err)
	}
	if neg2.Amount() != -5 {
		t.Errorf("Neg(5) = %v, want -5", neg2.Amount())
	}

	// the original is unchanged
	if a.Amount() != -5 {
		t.Errorf("original mutated to %v", a.Amount())
	}
}

func TestAmount_String(t *testing.T) {
	for i, tc := range []struct {
		value int
		cur   Currency
		want  string
	}{
		{1234, EUR, "EUR 12.34"},
		{-1234, EUR, "EUR -12.34"},
		{5, EUR, "EUR 0.05"},
		{-5, EUR, "EUR -0.05"},
		{0, EUR, "EUR 0.00"},
		{1234, JPY, "JPY 1234"},
		{-1234, JPY, "JPY -1234"},
		{100, USD, "USD 1.00"},

		// integer bounds; MinInt in a scale-0 currency must not
		// produce a double sign (regression)
		{math.MinInt, JPY, "JPY " + strconv.Itoa(math.MinInt)},
		{math.MaxInt, JPY, "JPY " + strconv.Itoa(math.MaxInt)},
		{math.MinInt, EUR, fmt.Sprintf("EUR %d.%02d", math.MinInt/100, -(math.MinInt % 100))},
	} {
		a := NewAmount(tc.value, tc.cur)
		if got := a.String(); got != tc.want {
			t.Errorf("[%v]: String() = %q, want %q", i, got, tc.want)
		}
	}
}

func TestAmount_JSON(t *testing.T) {
	a := NewAmount(1234, EUR)

	b, err := json.Marshal(a)
	if err != nil {
		t.Fatalf("Marshal: unexpected error %v", err)
	}
	if want := `{"amount":1234,"currency":"EUR"}`; string(b) != want {
		t.Errorf("Marshal = %s, want %s", b, want)
	}

	var back Amount
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("Unmarshal: unexpected error %v", err)
	}
	if !back.Equals(a) {
		t.Errorf("round trip: got %v, want %v", &back, a)
	}
}

func TestAmount_JSONErrors(t *testing.T) {
	for i, tc := range []struct {
		in      string
		wantErr error
	}{
		{`{"amount":1}`, ErrInvalidJSON},                           // missing currency
		{`{"currency":"EUR"}`, ErrInvalidJSON},                     // missing amount
		{`{"amount":1,"currency":"BTC"}`, ErrISOCodeNotRecognized}, // unknown code
		{`{"amount":1,"currency":"NOPE"}`, ErrISOCodeMalformed},    // not 3 letters
		{`{"amount":1,"currency":"e"}`, ErrISOCodeMalformed},       //
		{`{"amount":1,"currency":"EUR","x":1}`, ErrInvalidJSON},    // unknown field
		{`{"amount":"1","currency":"EUR"}`, ErrInvalidJSON},        // wrong type
	} {
		var a Amount
		if err := json.Unmarshal([]byte(tc.in), &a); !errors.Is(err, tc.wantErr) {
			t.Errorf("[%v] Unmarshal(%s): err = %v, want %v", i, tc.in, err, tc.wantErr)
		}
	}

	// syntactically invalid JSON is rejected by encoding/json before
	// UnmarshalJSON is invoked; it still must surface as an error
	var a Amount
	if err := json.Unmarshal([]byte(`not json`), &a); err == nil {
		t.Error("Unmarshal(not json): expected an error")
	}
}

func TestAmount_JSONRoundTripXXX(t *testing.T) {
	var a Amount // zero value: 0 XXX
	b, err := json.Marshal(&a)
	if err != nil {
		t.Fatalf("Marshal: unexpected error %v", err)
	}
	if want := `{"amount":0,"currency":"XXX"}`; string(b) != want {
		t.Errorf("Marshal = %s, want %s", b, want)
	}
	var back Amount
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("Unmarshal: unexpected error %v", err)
	}
	if !back.Equals(&a) {
		t.Errorf("round trip: got %v, want %v", &back, &a)
	}
}

// TestAmount_ValueSemantics guards against the methods fmt and
// encoding/json look for being declared on *Amount only: an Amount held by
// value in a struct, map or interface would then silently be rendered as
// "{}" or "{1999 {94}}"
func TestAmount_ValueSemantics(t *testing.T) {
	a := *NewAmount(1999, EUR)
	const wantJSON = `{"amount":1999,"currency":"EUR"}`

	type order struct {
		Total Amount  `json:"total"`
		Ptr   *Amount `json:"ptr"`
		None  *Amount `json:"none"`
	}
	for name, v := range map[string]any{
		"value":        a,
		"pointer":      &a,
		"struct value": order{Total: a, Ptr: &a},
		"struct ptr":   &order{Total: a, Ptr: &a},
		"map":          map[string]Amount{"total": a},
		"slice":        []Amount{a},
	} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("[%v] Marshal: unexpected error %v", name, err)
		}
		var want string
		switch name {
		case "value", "pointer":
			want = wantJSON
		case "struct value", "struct ptr":
			want = `{"total":` + wantJSON + `,"ptr":` + wantJSON + `,"none":null}`
		case "map":
			want = `{"total":` + wantJSON + `}`
		case "slice":
			want = `[` + wantJSON + `]`
		}
		if string(b) != want {
			t.Errorf("[%v] Marshal = %s, want %s", name, b, want)
		}
	}

	var back order
	in := `{"total":` + wantJSON + `,"ptr":` + wantJSON + `,"none":null}`
	if err := json.Unmarshal([]byte(in), &back); err != nil {
		t.Fatalf("Unmarshal: unexpected error %v", err)
	}
	if !back.Total.Equals(&a) || back.Ptr == nil || !back.Ptr.Equals(&a) || back.None != nil {
		t.Errorf("round trip: got %+v", back)
	}

	for _, got := range []string{
		fmt.Sprint(a),
		fmt.Sprint(&a),
		fmt.Sprintf("%v", a),
		fmt.Sprintf("%s", a),
		fmt.Sprint(order{Total: a}.Total),
	} {
		if got != "EUR 19.99" {
			t.Errorf("formatted Amount = %q, want \"EUR 19.99\"", got)
		}
	}
	if got, want := fmt.Sprint([]Amount{a}), "[EUR 19.99]"; got != want {
		t.Errorf("formatted []Amount = %q, want %q", got, want)
	}

	// methods are callable on values that are not addressable
	if got := map[string]Amount{"x": a}["x"].Display("de"); got != "19,99\u00a0€" {
		t.Errorf("Display on a map element = %q", got)
	}
}

// TestAmount_AllocLarge checks that allocation is exact where the product
// of amount and ratio exceeds the int range, which used to be reported as
// an overflow although every part fits
func TestAmount_AllocLarge(t *testing.T) {
	for i, tc := range []struct {
		value  int
		ratios []int
		parts  []int
		rest   int
	}{
		{math.MaxInt, []int{1, 1}, []int{math.MaxInt / 2, math.MaxInt / 2}, 1},
		{math.MaxInt - 1, []int{50, 50}, []int{math.MaxInt / 2, math.MaxInt / 2}, 0},
		{math.MaxInt, []int{math.MaxInt}, []int{math.MaxInt}, 0},
		{math.MinInt, []int{1}, []int{math.MinInt}, 0},
		{math.MinInt, []int{1, 1}, []int{math.MinInt / 2, math.MinInt / 2}, 0},
		{math.MinInt + 1, []int{3, 0, 1}, []int{-(math.MaxInt/4*3 + 2), 0, -(math.MaxInt / 4)}, -1},
		{2_000_000_000, []int{700_000, 300_000}, []int{1_400_000_000, 600_000_000}, 0},
	} {
		parts, rest, err := NewAmount(tc.value, EUR).Alloc(tc.ratios...)
		if err != nil {
			t.Errorf("[%v] Alloc: unexpected error %v", i, err)
			continue
		}
		for j, p := range parts {
			if p.Amount() != tc.parts[j] {
				t.Errorf("[%v] part %v = %v, want %v", i, j, p.Amount(), tc.parts[j])
			}
		}
		if rest.Amount() != tc.rest {
			t.Errorf("[%v] rest = %v, want %v", i, rest.Amount(), tc.rest)
		}
	}

	// the sum of the ratios still has to fit
	if _, _, err := NewAmount(1, EUR).Alloc(math.MaxInt, 1); !errors.Is(err, ErrInvalidOperation) {
		t.Errorf("Alloc(MaxInt, 1): err = %v, want ErrInvalidOperation", err)
	}
}

// TestAmount_ExportedKindsReassigned checks that reassigning the exported
// Kind variables, which any importing package can do, does not change how
// amounts are rendered or rounded
func TestAmount_ExportedKindsReassigned(t *testing.T) {
	std, csh, acc := Standard, Cash, Accounting
	defer func() { Standard, Cash, Accounting = std, csh, acc }()

	a := NewAmount(1234, SEK) // standard scale 2, cash scale 0
	Standard, Accounting = csh, csh

	if got, want := a.String(), "SEK 12.34"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got, want := a.Display("sv"), "12,34\u00a0kr"; got != want {
		t.Errorf("Display() = %q, want %q", got, want)
	}
	if got, want := a.DisplayKind("sv", std), "12,34\u00a0kr"; got != want {
		t.Errorf("DisplayKind(Standard) = %q, want %q", got, want)
	}
	if got, want := a.DisplayKind("sv", csh), "12\u00a0kr"; got != want {
		t.Errorf("DisplayKind(Cash) = %q, want %q", got, want)
	}
	r, err := a.Round(csh)
	if err != nil || r.Amount() != 1200 {
		t.Errorf("Round(Cash) = %v, %v, want 1200", r, err)
	}
	r, err = a.Round(std)
	if err != nil || r.Amount() != 1234 {
		t.Errorf("Round(Standard) = %v, %v, want 1234", r, err)
	}
}
