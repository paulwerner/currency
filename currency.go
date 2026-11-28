package currency

import (
	"errors"

	"github.com/paulwerner/currency/internal/data"
)

// Kind determines the rounding and rendering properties of a currency value
type Kind struct {
	rounding rounding
	format   formatStyle
}

type rounding byte

const (
	standard rounding = iota
	cash
)

// formatStyle selects the CLDR currency format pattern used for rendering
type formatStyle byte

const (
	formatStandard formatStyle = iota
	formatAccounting
)

var (
	// Standard defines standard rounding and formatting for currencies
	Standard Kind = Kind{rounding: standard, format: formatStandard}
	// Cash defines rounding and formatting for cash transactions, which
	// for some currencies rounds to coarser increments (e.g. 0.05 CHF)
	Cash Kind = Kind{rounding: cash, format: formatStandard}
	// Accounting defines rounding and formatting for accounting, which
	// typically renders negative amounts in parentheses
	Accounting Kind = Kind{rounding: standard, format: formatAccounting}
)

// Rounding reports the rounding characteristics for the given currency, where
// scale is the number of fractional decimals and increment is the number of
// units in terms of 10^(-scale) to which to round to
func (k Kind) Rounding(cur Currency) (scale, increment int) {
	return cur.roundingFor(k.rounding)
}

// roundingFor reports the currency's scale and rounding increment for the
// given rounding type. The package itself resolves scales through this
// method rather than through the exported Standard and Cash variables:
// those can be reassigned by any importing package, which must not be
// able to change how amounts are rounded or rendered
func (c Currency) roundingFor(r rounding) (scale, increment int) {
	info := currency.Elem(int(c.index))[3]
	switch r {
	case standard:
		info &= roundMask
	case cash:
		info >>= cashShift
	}
	return int(roundings[info].scale), int(roundings[info].increment)
}

// Currency contains the index with which the currency information can be retrieved from tables.currency
type Currency struct {
	index uint16
}

// Code reports the currency's ISO code
// See: Currency.String()
func (c Currency) Code() string {
	return c.String()
}

// String returns the currency's ISO code
func (c Currency) String() string {
	if c.index == 0 {
		return "XXX"
	}
	return currency.Elem(int(c.index))[:3]
}

// Equals returns true, if both currencies have the same index,
// false otherwise
func (c Currency) Equals(oc Currency) bool {
	return c.index == oc.index
}

// MarshalText implements encoding.TextMarshaler. It encodes the currency
// as its 3-letter ISO 4217 code, which is also how encoding/json renders a
// Currency: as the JSON string "EUR"
func (c Currency) MarshalText() ([]byte, error) {
	return []byte(c.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. It decodes a 3-letter
// ISO 4217 code as accepted by CurrencyFromISO and leaves the currency
// untouched if the code cannot be parsed
func (c *Currency) UnmarshalText(b []byte) error {
	cur, err := CurrencyFromISO(string(b))
	if err != nil {
		return err
	}
	*c = *cur
	return nil
}

var (
	ErrISOCodeMalformed     = errors.New("currency: iso code is not well-formed")
	ErrISOCodeNotRecognized = errors.New("currency: iso code is not a recognized currency")
)

// CurrencyFromISO parses a 3-letter ISO 4217 currency code. It returns an
// error if s is not well-formed or not a supported currency code.
// The code "XXX" (no currency) is valid and returns the canonical XXX value
func CurrencyFromISO(s string) (*Currency, error) {
	var buf [4]byte // Take one byte more to detect oversized keys
	key := buf[:copy(buf[:], s)]
	if !data.FixCase("XXX", key) {
		return nil, ErrISOCodeMalformed
	}
	if i := currency.Index(key); i >= 0 {
		if i == xxx {
			// normalize to the canonical zero-value representation, so
			// that the result equals the exported XXX variable
			return &Currency{}, nil
		}
		return &Currency{uint16(i)}, nil
	}
	return nil, ErrISOCodeNotRecognized
}

// MustCurrencyFromISO is like CurrencyFromISO, but panics if the given code
// cannot be parsed. It simplifies safe initialization of Currency values
func MustCurrencyFromISO(s string) *Currency {
	c, err := CurrencyFromISO(s)
	if err != nil {
		panic(err)
	}
	return c
}

var (
	// Undefined and testing
	XXX Currency = Currency{}
	XTS Currency = Currency{xts}

	// G10 currencies https://en.wikipedia.org/wiki/G10_currencies
	USD Currency = Currency{usd}
	EUR Currency = Currency{eur}
	JPY Currency = Currency{jpy}
	GBP Currency = Currency{gbp}
	CHF Currency = Currency{chf}
	AUD Currency = Currency{aud}
	NZD Currency = Currency{nzd}
	CAD Currency = Currency{cad}
	SEK Currency = Currency{sek}
	NOK Currency = Currency{nok}

	// Additional common currencies as defined by CLDR
	BRL Currency = Currency{brl}
	CNY Currency = Currency{cny}
	DKK Currency = Currency{dkk}
	INR Currency = Currency{inr}
	RUB Currency = Currency{rub}
	HKD Currency = Currency{hkd}
	IDR Currency = Currency{idr}
	KRW Currency = Currency{krw}
	MXN Currency = Currency{mxn}
	PLN Currency = Currency{pln}
	SAR Currency = Currency{sar}
	THB Currency = Currency{thb}
	TRY Currency = Currency{try}
	TWD Currency = Currency{twd}
	ZAR Currency = Currency{zar}

	// Precious metals
	XAG Currency = Currency{xag}
	XAU Currency = Currency{xau}
	XPT Currency = Currency{xpt}
	XPD Currency = Currency{xpd}
)
