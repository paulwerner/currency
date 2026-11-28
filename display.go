package currency

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Display formats the amount for the given locale using the locale's
// standard currency format pattern from CLDR, e.g. "€19.99" for "en" and
// "19,99 €" for "de".
//
// The locale is a BCP 47 tag matched case-insensitively; both "-" and "_"
// subtag separators are accepted ("de-CH", "de_ch"). Lookup tries the
// exact tag first, then truncates subtags ("de-CH-1996" → "de-CH" → "de"),
// and falls back to the root locale for tags not in the generated tables.
// The currency symbol is resolved along the locale's CLDR parent chain and
// falls back to the ISO code when no symbol is defined; where the symbol
// abuts the number with a character that is neither a symbol nor a
// separator, a no-break space is inserted (CLDR's currency-spacing rule),
// e.g. "CHF 12.34" for "en". Digits are separated with the locale's
// currency-specific decimal and group separators where CLDR defines them:
// "€ 1.234,56" for "de-AT" and "1 234.56 CHF" for "fr-CH".
//
// Limitations: only the "latn" numbering system is supported, per-currency
// pattern overrides and CLDR's minimum-grouping-digits rule are not
// applied, and no bidi isolation marks are emitted for RTL locales. No
// likely-subtags mapping is applied either: truncation sends "zh-TW" to
// "zh" (Simplified), not to "zh-Hant" — pass the script subtag explicitly
// where it matters. Truncation also differs from CLDR's own parent chain
// for regional variants that are not in the generated tables: "es-US"
// renders like "es" ("1.234,56") although CLDR inherits it from "es-419"
// ("1,234.56"). Where decimal and group separators must be right, pass a
// locale the tables contain.
func (a Amount) Display(locale string) string {
	scale, _ := a.currency.roundingFor(standard)
	return a.display(lookupLocale(locale), formatStandard, a.value, scale)
}

// DisplayKind formats the amount for the given locale according to the
// kind's display rules. Standard renders exactly like Display. Accounting
// uses the locale's accounting pattern, which typically wraps negative
// amounts in parentheses, e.g. "($12.34)" for "en". Cash first applies
// the currency's cash rounding and cash scale, e.g. "CHF 10.15" for
// 10.13 CHF (0.05 increments) and "12 kr" for 12.34 SEK (Swedish cash
// has no öre). Ties round away from zero, as in Amount.Round.
//
// In the extreme case that cash rounding is not representable — the
// value lies within half a cash step of the int bounds, including
// math.MinInt — the amount is rendered unrounded at the currency's
// standard scale rather than silently changing its magnitude.
//
// Locale lookup, symbol resolution, currency spacing, and the documented
// limitations are the same as for Display.
func (a Amount) DisplayKind(locale string, k Kind) string {
	stdScale, _ := a.currency.roundingFor(standard)
	v, scale := a.value, stdScale
	if k.rounding == cash {
		v, scale = a.cashValue(k, stdScale)
	}
	return a.display(lookupLocale(locale), k.format, v, scale)
}

// cashValue applies the kind's cash rounding to the amount and re-scales
// the result from the currency's standard scale to its cash scale,
// returning the value in units of 10^-scale. When rounding overflows it
// falls back to the unrounded value at the standard scale (see the
// DisplayKind doc comment)
func (a Amount) cashValue(k Kind, stdScale int) (v, scale int) {
	r, err := a.Round(k)
	if err != nil {
		return a.value, stdScale
	}
	cashScale, _ := a.currency.roundingFor(k.rounding)
	if cashScale > stdScale {
		// same clamp as roundingStep: scales beyond the currency's
		// minor unit cannot be represented
		cashScale = stdScale
	}
	f, ok := pow(10, stdScale-cashScale)
	if !ok {
		// unreachable: the generated roundings table caps scales at 4
		return a.value, stdScale
	}
	// r is a multiple of the cash step, which is a multiple of f, so
	// the division is exact
	return r.value / f, cashScale
}

// display renders v — an integer in units of 10^-scale of the amount's
// currency — using the locale at the given table index and the pattern
// selected by the format style
func (a Amount) display(idx int, style formatStyle, v, scale int) string {
	loc := flattenLocale(idx)
	p := loc.standard
	if style == formatAccounting {
		p = loc.accounting
	}

	number := formatDigits(p, loc.decimal, loc.group, v, scale)
	prefix, suffix := p.posPrefix, p.posSuffix
	if v < 0 {
		prefix, suffix = p.negPrefix, p.negSuffix
	}
	symbol := localeSymbol(idx, a.currency.Code())

	var b strings.Builder
	b.WriteString(expandAffix(prefix, symbol, loc.minus))
	// CLDR currency spacing (beforeCurrency/afterCurrency): the number
	// always starts and ends with a digit, so only the symbol's side
	// needs checking, and only where the pattern puts the symbol right
	// next to the number
	if strings.HasSuffix(prefix, currencyPlaceholder) {
		if r, _ := utf8.DecodeLastRuneInString(symbol); needsCurrencySpacing(r) {
			b.WriteString("\u00a0")
		}
	}
	b.WriteString(number)
	if strings.HasPrefix(suffix, currencyPlaceholder) {
		if r, _ := utf8.DecodeRuneInString(symbol); needsCurrencySpacing(r) {
			b.WriteString("\u00a0")
		}
	}
	b.WriteString(expandAffix(suffix, symbol, loc.minus))
	return b.String()
}

// currencyPlaceholder marks the position of the currency symbol in the
// affixes of a localePattern
const currencyPlaceholder = "¤"

// needsCurrencySpacing reports whether the edge character of a currency
// symbol has to be set off from an adjacent digit by a no-break space.
// This is CLDR's currencyMatch set [[:^S:]&[:^Z:]], everything that is
// neither a symbol nor a separator: letters as in "CHF", but also the
// "." of "kr." and the directional mark closing "ر.س.\u200f". The
// generator verifies that no locale in the tables deviates from the rule
func needsCurrencySpacing(r rune) bool {
	return !unicode.IsSymbol(r) && !unicode.In(r, unicode.Z)
}

// formatDigits renders the absolute decimal value of v — an integer in
// units of 10^-scale — with the locale's separators: the integer digits
// grouped as the pattern prescribes, the fractional digits zero-padded
// to the given scale
func formatDigits(p *localePattern, decimal, group string, v, scale int) string {
	exp := 1
	if scale > 0 {
		var ok bool
		if exp, ok = pow(10, scale); !ok {
			// unreachable: the generated roundings table caps scales
			// at 4, so pow(10, scale) fits even in 32-bit int. The
			// fallback renders minor units as whole units, corrupting
			// the magnitude — if scales ever come from another source,
			// it must not stay silent
			scale, exp = 0, 1
		}
	}
	whole, frac := v/exp, v%exp
	if frac < 0 {
		// |frac| < exp, safe to negate
		frac = -frac
	}
	// strconv renders the sign, which is carried by the pattern affixes
	// instead; trimming it also sidesteps negating loBound, which would
	// overflow in a scale-0 currency
	digits := strings.TrimPrefix(strconv.Itoa(whole), "-")

	var b strings.Builder
	b.WriteString(groupDigits(digits, group, p.primGroup, p.secGroup))
	if scale > 0 {
		b.WriteString(decimal)
		fmt.Fprintf(&b, "%0*d", scale, frac)
	}
	return b.String()
}

// groupDigits inserts the group separator into an unsigned digit string.
// prim is the size of the rightmost digit group and sec the size of every
// group to its left ("#,##0.00" is 3/3, the Indian "#,##,##0.00" is 3/2);
// a prim of 0 means the pattern does not group digits
func groupDigits(digits, sep string, prim, sec uint8) string {
	p := int(prim)
	if p == 0 || len(digits) <= p || sep == "" {
		return digits
	}
	s := int(sec)
	if s == 0 {
		s = p
	}
	var b strings.Builder
	head := (len(digits)-p-1)%s + 1
	b.WriteString(digits[:head])
	for i := head; i < len(digits)-p; i += s {
		b.WriteString(sep)
		b.WriteString(digits[i : i+s])
	}
	b.WriteString(sep)
	b.WriteString(digits[len(digits)-p:])
	return b.String()
}

// expandAffix substitutes the affix placeholders: "-" with the locale's
// minus sign, then "¤" with the resolved currency symbol, in that order
// so that a symbol containing "-" is never re-substituted
func expandAffix(affix, symbol, minus string) string {
	affix = strings.ReplaceAll(affix, "-", minus)
	return strings.ReplaceAll(affix, currencyPlaceholder, symbol)
}

// flatLocale is one locale's number-formatting data with the parent
// chain's inheritance already applied, so every field is populated
type flatLocale struct {
	decimal, group, minus string
	standard, accounting  *localePattern
}

// flattenLocale overlays the locale at the given table index over its
// parent chain. The root locale defines every field (an invariant checked
// by the table tests), so the result is fully populated
func flattenLocale(idx int) flatLocale {
	var f flatLocale
	for i := idx; ; i = int(locales[i].parent) {
		l := &locales[i]
		if f.decimal == "" {
			f.decimal = l.decimal
		}
		if f.group == "" {
			f.group = l.group
		}
		if f.minus == "" {
			f.minus = l.minus
		}
		if f.standard == nil && l.standard != 0 {
			f.standard = &localePatterns[l.standard-1]
		}
		if f.accounting == nil && l.accounting != 0 {
			f.accounting = &localePatterns[l.accounting-1]
		}
		if i == 0 {
			return f
		}
	}
}

// localeSymbol resolves the symbol a locale displays the given ISO 4217
// code with by walking the locale's parent chain; it falls back to the
// ISO code itself when no locale in the chain defines a symbol
func localeSymbol(idx int, code string) string {
	for i := idx; ; i = int(locales[i].parent) {
		syms := locales[i].symbols
		j := sort.Search(len(syms), func(k int) bool { return syms[k].code >= code })
		if j < len(syms) && syms[j].code == code {
			return syms[j].symbol
		}
		if i == 0 {
			return code
		}
	}
}

// lookupLocale maps a BCP 47 tag to an index into the locales table:
// exact match on the canonicalized tag first, then repeatedly truncating
// the last subtag, then the root locale at index 0
func lookupLocale(tag string) int {
	name := canonicalTag(tag)
	for name != "" {
		if i := findLocale(name); i >= 0 {
			return i
		}
		j := strings.LastIndexByte(name, '-')
		if j < 0 {
			break
		}
		name = name[:j]
	}
	return 0
}

// findLocale returns the table index of the locale with the given
// canonical name, or -1. The table is sorted by name after the root
// entry at index 0
func findLocale(name string) int {
	if name == "root" {
		return 0
	}
	rest := locales[1:]
	i := sort.Search(len(rest), func(k int) bool { return rest[k].name >= name })
	if i < len(rest) && rest[i].name == name {
		return i + 1
	}
	return -1
}

// canonicalTag normalizes a locale tag to the form used by the locales
// table: subtags separated by "-", the language subtag lower case, script
// subtags in title case and region subtags upper case, so "de_ch" and
// "DE-CH" both become "de-CH". Unrecognized subtag shapes are kept as-is;
// they never match and are truncated away by the lookup
func canonicalTag(tag string) string {
	parts := strings.FieldsFunc(tag, func(r rune) bool {
		return r == '-' || r == '_'
	})
	for i, p := range parts {
		switch {
		case i == 0:
			parts[i] = strings.ToLower(p)
		case len(p) == 4 && isASCIIAlpha(p):
			parts[i] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		case len(p) == 2 && isASCIIAlpha(p):
			parts[i] = strings.ToUpper(p)
		}
	}
	return strings.Join(parts, "-")
}

func isASCIIAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i] | 0x20 // fold to lower case
		if c < 'a' || c > 'z' {
			return false
		}
	}
	return true
}
