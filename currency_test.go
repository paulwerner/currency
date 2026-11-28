package currency

import (
	"encoding"
	"encoding/json"
	"errors"
	"testing"
)

var (
	_ encoding.TextMarshaler   = Currency{}
	_ encoding.TextUnmarshaler = (*Currency)(nil)
)

func TestCurrency_Equals(t *testing.T) {
	tcs := []struct {
		c1   Currency
		c2   Currency
		want bool
	}{
		{EUR, EUR, true},
		{USD, EUR, false},
		{EUR, USD, false},
		{USD, USD, true},
	}

	for _, tc := range tcs {
		if eq := tc.c1.Equals(tc.c2); eq != tc.want {
			t.Errorf("expected %v and %v to be %v, got %v", tc.c1, tc.c2, tc.want, eq)
		}
	}
}

func TestKind_Rounding(t *testing.T) {
	for i, tc := range []struct {
		kind          Kind
		cur           Currency
		wantScale     int
		wantIncrement int
	}{
		{Standard, USD, 2, 1},
		{Standard, EUR, 2, 1},
		{Standard, JPY, 0, 1},
		{Standard, GBP, 2, 1},
		{Standard, CHF, 2, 1},
		{Standard, AUD, 2, 1},
		{Standard, NZD, 2, 1},
		{Standard, CAD, 2, 1},
		{Standard, SEK, 2, 1},
		{Standard, NOK, 2, 1},

		{Standard, BRL, 2, 1},
		{Standard, CNY, 2, 1},
		{Standard, DKK, 2, 1},
		{Standard, INR, 2, 1},
		{Standard, RUB, 2, 1},
		{Standard, HKD, 2, 1},
		{Standard, IDR, 2, 1},
		{Standard, KRW, 0, 1},
		{Standard, MXN, 2, 1},
		{Standard, PLN, 2, 1},
		{Standard, SAR, 2, 1},
		{Standard, THB, 2, 1},
		{Standard, TRY, 2, 1},
		{Standard, TWD, 2, 1},
		{Standard, ZAR, 2, 1},

		// standard scale and increment for precious metals
		{Standard, XAG, 2, 1},
		{Standard, XAU, 2, 1},
		{Standard, XPT, 2, 1},
		{Standard, XPD, 2, 1},
	} {
		s, incr := tc.kind.Rounding(tc.cur)
		if s != tc.wantScale {
			t.Errorf("[%v]:[%s] want scale %v, got %v", i, tc.cur, tc.wantScale, s)
		}
		if incr != tc.wantIncrement {
			t.Errorf("[%v]:[%s] want increment %v, got %v", i, tc.cur, tc.wantIncrement, incr)
		}
	}
}

func TestCurrency_CurrencyFromISO(t *testing.T) {
	isos := []string{"XCD", "ALL", "ALK", "AMD", "RUR", "SUR", "AOA", "AOR", "AON"}

	for _, iso := range isos {
		cur, err := CurrencyFromISO(iso)
		if err != nil {
			t.Errorf("[%v]: expected error to be nil, got %v", iso, err)
		}
		if cur == nil {
			t.Errorf("[%v]: expected currency to be not nil, got %v", iso, err)
		}
		if cur.Code() != iso {
			t.Errorf("[%v]: error expected currency iso, got %v", iso, cur.Code())
		}
	}

	// not supported currency
	iso := "BTC"
	cur, err := CurrencyFromISO(iso)
	if !errors.Is(err, ErrISOCodeNotRecognized) {
		t.Errorf("[%v]: expected ErrISOCodeNotRecognized, got %v", iso, err)
	}
	if cur != nil {
		t.Errorf("[%v]: expected currency to be  nil, got %v", iso, err)
	}
}

func TestCurrency_CurrencyFromISO_CaseInsensitive(t *testing.T) {
	cur, err := CurrencyFromISO("eur")
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if !cur.Equals(EUR) {
		t.Errorf("expected EUR, got %v", cur)
	}
}

func TestCurrency_CurrencyFromISO_XXX(t *testing.T) {
	cur, err := CurrencyFromISO("XXX")
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	if cur == nil {
		t.Fatal("expected non-nil currency for XXX")
	}
	if !cur.Equals(XXX) {
		t.Errorf("expected canonical XXX, got index %v", cur)
	}
	if cur.Code() != "XXX" {
		t.Errorf("expected code XXX, got %v", cur.Code())
	}
}

func TestCurrency_CurrencyFromISO_Malformed(t *testing.T) {
	for _, iso := range []string{"", "E", "EU", "EURO", "E1R", "E~R", "EUR "} {
		cur, err := CurrencyFromISO(iso)
		if !errors.Is(err, ErrISOCodeMalformed) {
			t.Errorf("[%q]: expected ErrISOCodeMalformed, got %v", iso, err)
		}
		if cur != nil {
			t.Errorf("[%q]: expected nil currency, got %v", iso, cur)
		}
	}
}

func TestCurrency_MustCurrencyFromISO(t *testing.T) {
	if cur := MustCurrencyFromISO("EUR"); !cur.Equals(EUR) {
		t.Errorf("expected EUR, got %v", cur)
	}

	defer func() {
		if recover() == nil {
			t.Error("expected panic for invalid code")
		}
	}()
	MustCurrencyFromISO("NOPE")
}

func TestCurrency_String(t *testing.T) {
	if got := XXX.String(); got != "XXX" {
		t.Errorf("XXX.String() = %q, want XXX", got)
	}
	if got := EUR.String(); got != "EUR" {
		t.Errorf("EUR.String() = %q, want EUR", got)
	}
}

func TestKind_CashRounding(t *testing.T) {
	for i, tc := range []struct {
		cur           Currency
		wantScale     int
		wantIncrement int
	}{
		{CHF, 2, 5},  // rounds to 0.05
		{DKK, 2, 50}, // rounds to 0.50
		{CAD, 2, 5},
		{SEK, 0, 1}, // rounds to whole kronor
		{TWD, 0, 1},
		{USD, 2, 1}, // no special cash rounding
		{JPY, 0, 1},
	} {
		s, incr := Cash.Rounding(tc.cur)
		if s != tc.wantScale {
			t.Errorf("[%v]:[%s] want scale %v, got %v", i, tc.cur, tc.wantScale, s)
		}
		if incr != tc.wantIncrement {
			t.Errorf("[%v]:[%s] want increment %v, got %v", i, tc.cur, tc.wantIncrement, incr)
		}
	}
}

// TestCurrency_Text covers the text encoding of a Currency, which is what
// encoding/json uses: without it a Currency field silently encoded as "{}"
// and could not be decoded at all
func TestCurrency_Text(t *testing.T) {
	type payload struct {
		Cur  Currency         `json:"cur"`
		Ptr  *Currency        `json:"ptr"`
		None *Currency        `json:"none"`
		By   map[Currency]int `json:"by"`
	}
	eur := EUR
	in := payload{Cur: USD, Ptr: &eur, By: map[Currency]int{JPY: 1}}
	const want = `{"cur":"USD","ptr":"EUR","none":null,"by":{"JPY":1}}`

	b, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("Marshal: unexpected error %v", err)
	}
	if string(b) != want {
		t.Errorf("Marshal = %s, want %s", b, want)
	}

	var back payload
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatalf("Unmarshal: unexpected error %v", err)
	}
	if !back.Cur.Equals(USD) || back.Ptr == nil || !back.Ptr.Equals(EUR) ||
		back.None != nil || back.By[JPY] != 1 {
		t.Errorf("round trip: got %+v", back)
	}

	// the zero value round-trips as the canonical XXX
	b, err = json.Marshal(Currency{})
	if err != nil || string(b) != `"XXX"` {
		t.Errorf("Marshal(Currency{}) = %s, %v, want \"XXX\"", b, err)
	}
	var c Currency
	if err := json.Unmarshal([]byte(`"xxx"`), &c); err != nil || c != XXX {
		t.Errorf("Unmarshal(\"xxx\") = %v, %v, want XXX", c, err)
	}

	// a failed decode reports the cause and leaves the target untouched
	for _, tc := range []struct {
		in      string
		wantErr error
	}{
		{`"BTC"`, ErrISOCodeNotRecognized},
		{`"EURO"`, ErrISOCodeMalformed},
		{`""`, ErrISOCodeMalformed},
		{`"E\u00dcR"`, ErrISOCodeMalformed},
	} {
		c := CHF
		if err := json.Unmarshal([]byte(tc.in), &c); !errors.Is(err, tc.wantErr) {
			t.Errorf("Unmarshal(%s): err = %v, want %v", tc.in, err, tc.wantErr)
		}
		if c != CHF {
			t.Errorf("Unmarshal(%s): target changed to %v", tc.in, c)
		}
	}
	c = CHF
	if err := json.Unmarshal([]byte(`978`), &c); err == nil || c != CHF {
		t.Errorf("Unmarshal(978) = %v, %v, want an error and CHF", c, err)
	}
}
