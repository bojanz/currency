// Copyright (c) 2020 Bojan Zivanovic and contributors
// SPDX-License-Identifier: MIT

package currency_test

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"sync"
	"testing"

	"github.com/bojanz/currency"
)

func TestNewAmount(t *testing.T) {
	for _, n := range []string{"INVALID", "NaN", "sNaN", "Infinity", "-Infinity"} {
		_, err := currency.NewAmount(n, "USD")
		if e, ok := err.(currency.InvalidNumberError); ok {
			if e.Number != n {
				t.Errorf("got %v, want %v", e.Number, n)
			}
			wantError := `invalid number "` + n + `"`
			if e.Error() != wantError {
				t.Errorf("got %v, want %v", e.Error(), wantError)
			}
		} else {
			t.Errorf("got %T, want currency.InvalidNumberError", err)
		}
	}

	_, err := currency.NewAmount("10.99", "usd")
	if e, ok := err.(currency.InvalidCurrencyCodeError); ok {
		if e.CurrencyCode != "usd" {
			t.Errorf("got %v, want usd", e.CurrencyCode)
		}
		wantError := `invalid currency code "usd"`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.InvalidCurrencyCodeError", err)
	}

	a, err := currency.NewAmount("10.99", "USD")
	if err != nil {
		t.Errorf("unexpected error %v", err)
	}
	if a.Number() != "10.99" {
		t.Errorf("got %v, want 10.99", a.Number())
	}
	if a.CurrencyCode() != "USD" {
		t.Errorf("got %v, want USD", a.CurrencyCode())
	}
	if a.String() != "10.99 USD" {
		t.Errorf("got %v, want 10.99 USD", a.String())
	}
}

func TestNewAmountFromBigInt(t *testing.T) {
	_, err := currency.NewAmountFromBigInt(nil, "USD")
	if e, ok := err.(currency.InvalidNumberError); ok {
		if e.Number != "nil" {
			t.Errorf("got %v, want nil", e.Number)
		}
		wantError := `invalid number "nil"`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.InvalidNumberError", err)
	}

	_, err = currency.NewAmountFromBigInt(big.NewInt(1099), "usd")
	if e, ok := err.(currency.InvalidCurrencyCodeError); ok {
		if e.CurrencyCode != "usd" {
			t.Errorf("got %v, want usd", e.CurrencyCode)
		}
		wantError := `invalid currency code "usd"`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.InvalidCurrencyCodeError", err)
	}

	// An integer larger than math.MaxInt64.
	hugeInt, _ := big.NewInt(0).SetString("922337203685477598799", 10)
	tests := []struct {
		n            *big.Int
		currencyCode string
		wantNumber   string
	}{
		{big.NewInt(2099), "USD", "20.99"},
		{big.NewInt(-2099), "USD", "-20.99"},
		{big.NewInt(5000), "USD", "50.00"},
		{big.NewInt(50), "JPY", "50"},
		{hugeInt, "USD", "9223372036854775987.99"},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			a, err := currency.NewAmountFromBigInt(tt.n, tt.currencyCode)
			if err != nil {
				t.Errorf("unexpected error %v", err)
			}
			if a.Number() != tt.wantNumber {
				t.Errorf("got %v, want %v", a.Number(), tt.wantNumber)
			}
			if a.CurrencyCode() != tt.currencyCode {
				t.Errorf("got %v, want %v", a.CurrencyCode(), tt.currencyCode)
			}
		})
	}
}

func TestNewAmountFromInt64(t *testing.T) {
	_, err := currency.NewAmountFromInt64(1099, "usd")
	if e, ok := err.(currency.InvalidCurrencyCodeError); ok {
		if e.CurrencyCode != "usd" {
			t.Errorf("got %v, want usd", e.CurrencyCode)
		}
		wantError := `invalid currency code "usd"`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.InvalidCurrencyCodeError", err)
	}

	tests := []struct {
		n            int64
		currencyCode string
		wantNumber   string
	}{
		{2099, "USD", "20.99"},
		{5000, "USD", "50.00"},
		{50, "JPY", "50"},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			a, err := currency.NewAmountFromInt64(tt.n, tt.currencyCode)
			if err != nil {
				t.Errorf("unexpected error %v", err)
			}
			if a.Number() != tt.wantNumber {
				t.Errorf("got %v, want %v", a.Number(), tt.wantNumber)
			}
			if a.CurrencyCode() != tt.currencyCode {
				t.Errorf("got %v, want %v", a.CurrencyCode(), tt.currencyCode)
			}
		})
	}
}

func TestAmount_Number(t *testing.T) {
	// The number never has an exponent, even if it's very small or large.
	tests := []struct {
		n    string
		want string
	}{
		{"3.45", "3.45"},
		{"0.00000001", "0.00000001"},
		{"-0.0000001", "-0.0000001"},
		{"0.00000000", "0.00000000"},
		{"1E+3", "1000"},
	}
	for _, tt := range tests {
		t.Run(tt.n, func(t *testing.T) {
			a, err := currency.NewAmount(tt.n, "USD")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got := a.Number(); got != tt.want {
				t.Errorf("number: got %v, want %v", got, tt.want)
			}
			if got := a.String(); got != tt.want+" USD" {
				t.Errorf("string: got %v, want %v USD", got, tt.want)
			}
			if got, _ := a.Value(); got != "("+tt.want+",USD)" {
				t.Errorf("value: got %v, want (%v,USD)", got, tt.want)
			}
		})
	}
}

func TestAmount_BigInt(t *testing.T) {
	tests := []struct {
		number       string
		currencyCode string
		want         *big.Int
	}{
		{"20.99", "USD", big.NewInt(2099)},
		// Number with additional decimals.
		{"12.3564", "USD", big.NewInt(1236)},
		// Number with no decimals.
		{"50", "USD", big.NewInt(5000)},
		{"50", "JPY", big.NewInt(50)},
		// Negative number.
		{"-12.3564", "USD", big.NewInt(-1236)},
		{"-50", "JPY", big.NewInt(-50)},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			a, _ := currency.NewAmount(tt.number, tt.currencyCode)
			got := a.BigInt()
			if got.Cmp(tt.want) != 0 {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			// Confirm that a is unchanged.
			if a.Number() != tt.number {
				t.Errorf("got %v, want %v", a.Number(), tt.number)
			}
		})
	}
}

func TestAmount_Int64(t *testing.T) {
	// Number that can't be represented as an int64.
	a, _ := currency.NewAmount("922337203685477598799", "USD")
	n, err := a.Int64()
	if n != 0 {
		t.Error("expected a.Int64() to be 0")
	}
	if err == nil {
		t.Error("expected a.Int64() to return an error")
	}

	tests := []struct {
		number       string
		currencyCode string
		want         int64
	}{
		{"20.99", "USD", 2099},
		// Number with additional decimals.
		{"12.3564", "USD", 1236},
		// Number with no decimals.
		{"50", "USD", 5000},
		{"50", "JPY", 50},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			a, _ := currency.NewAmount(tt.number, tt.currencyCode)
			got, _ := a.Int64()
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
			// Confirm that a is unchanged.
			if a.Number() != tt.number {
				t.Errorf("got %v, want %v", a.Number(), tt.number)
			}
		})
	}
}

func TestAmount_Convert(t *testing.T) {
	a, _ := currency.NewAmount("20.99", "USD")

	_, err := a.Convert("eur", "0.91")
	if e, ok := err.(currency.InvalidCurrencyCodeError); ok {
		if e.CurrencyCode != "eur" {
			t.Errorf("got %v, want eur", e.CurrencyCode)
		}
		wantError := `invalid currency code "eur"`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.InvalidCurrencyCodeError", err)
	}

	for _, n := range []string{"INVALID", "NaN"} {
		_, err := a.Convert("EUR", n)
		if e, ok := err.(currency.InvalidNumberError); ok {
			if e.Number != n {
				t.Errorf("got %v, want %v", e.Number, n)
			}
			wantError := `invalid number "` + n + `"`
			if e.Error() != wantError {
				t.Errorf("got %v, want %v", e.Error(), wantError)
			}
		} else {
			t.Errorf("got %T, want currency.InvalidNumberError", err)
		}
	}

	b, err := a.Convert("EUR", "0.91")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if b.String() != "19.1009 EUR" {
		t.Errorf("got %v, want 19.1009 EUR", b.String())
	}
	// Confirm that a is unchanged.
	if a.String() != "20.99 USD" {
		t.Errorf("got %v, want 20.99 USD", a.String())
	}

	// An amount larger than math.MaxInt64.
	c, _ := currency.NewAmount("922337203685477598799", "USD")
	d, err := c.Convert("RSD", "100")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if d.String() != "92233720368547759879900 RSD" {
		t.Errorf("got %v, want 92233720368547759879900 RSD", d.String())
	}
}

func TestAmount_Add(t *testing.T) {
	a, _ := currency.NewAmount("20.99", "USD")
	b, _ := currency.NewAmount("3.50", "USD")
	x, _ := currency.NewAmount("99.99", "EUR")
	var z currency.Amount

	_, err := a.Add(x)
	if e, ok := err.(currency.MismatchError); ok {
		if e.A != a {
			t.Errorf("got %v, want %v", e.A, a)
		}
		if e.B != x {
			t.Errorf("got %v, want %v", e.B, x)
		}
		wantError := `amounts "20.99 USD" and "99.99 EUR" have mismatched currency codes`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.MismatchError", err)
	}

	c, err := a.Add(b)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if c.String() != "24.49 USD" {
		t.Errorf("got %v, want 24.49 USD", c.String())
	}
	// Confirm that a and b are unchanged.
	if a.String() != "20.99 USD" {
		t.Errorf("got %v, want 20.99 USD", a.String())
	}
	if b.String() != "3.50 USD" {
		t.Errorf("got %v, want 3.50 USD", b.String())
	}

	// An amount equal to math.MaxInt64.
	d, _ := currency.NewAmount("9223372036854775807", "USD")
	e, err := d.Add(a)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if e.String() != "9223372036854775827.99 USD" {
		t.Errorf("got %v, want 9223372036854775827.99 USD", e.String())
	}

	// A small coefficient with a sub-minor-unit fraction must not be rounded away.
	h, _ := currency.NewAmount("1000000000", "USD")
	i, _ := currency.NewAmount("0.0000000001", "USD")
	j, err := h.Add(i)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if j.String() != "1000000000.0000000001 USD" {
		t.Errorf("got %v, want 1000000000.0000000001 USD", j.String())
	}

	// Test that addition with the zero value works and yields the other operand.
	f, err := a.Add(z)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !f.Equal(a) {
		t.Errorf("%v + zero = %v, want %v", a, f, a)
	}

	g, err := z.Add(a)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !g.Equal(a) {
		t.Errorf("%v + zero = %v, want %v", a, g, a)
	}
}

func TestAmount_Sub(t *testing.T) {
	a, _ := currency.NewAmount("20.99", "USD")
	b, _ := currency.NewAmount("3.50", "USD")
	x, _ := currency.NewAmount("99.99", "EUR")
	var z currency.Amount

	_, err := a.Sub(x)
	if e, ok := err.(currency.MismatchError); ok {
		if e.A != a {
			t.Errorf("got %v, want %v", e.A, a)
		}
		if e.B != x {
			t.Errorf("got %v, want %v", e.B, x)
		}
		wantError := `amounts "20.99 USD" and "99.99 EUR" have mismatched currency codes`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.MismatchError", err)
	}

	c, err := a.Sub(b)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if c.String() != "17.49 USD" {
		t.Errorf("got %v, want 17.49 USD", c.String())
	}
	// Confirm that a and b are unchanged.
	if a.String() != "20.99 USD" {
		t.Errorf("got %v, want 20.99 USD", a.String())
	}
	if b.String() != "3.50 USD" {
		t.Errorf("got %v, want 3.50 USD", b.String())
	}

	// An amount larger than math.MaxInt64.
	d, _ := currency.NewAmount("922337203685477598799", "USD")
	e, err := d.Sub(a)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if e.String() != "922337203685477598778.01 USD" {
		t.Errorf("got %v, want 922337203685477598778.01 USD", e.String())
	}

	// A small coefficient with a sub-minor-unit fraction must not be rounded away.
	h, _ := currency.NewAmount("2000000000", "USD")
	i, _ := currency.NewAmount("0.0000000001", "USD")
	j, err := h.Sub(i)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if j.String() != "1999999999.9999999999 USD" {
		t.Errorf("got %v, want 1999999999.9999999999 USD", j.String())
	}

	// Test that subtraction with the zero value works.
	f, err := a.Sub(z)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !f.Equal(a) {
		t.Errorf("%v - zero = %v, want %v", a, f, a)
	}

	g, err := z.Sub(a)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	negA, err := a.Mul("-1")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !g.Equal(negA) {
		t.Errorf("zero - %v = %v, want %v", a, g, negA)
	}
}

func TestAmount_Mul(t *testing.T) {
	a, _ := currency.NewAmount("20.99", "USD")

	for _, n := range []string{"INVALID", "NaN"} {
		_, err := a.Mul(n)
		if e, ok := err.(currency.InvalidNumberError); ok {
			if e.Number != n {
				t.Errorf("got %v, want %v", e.Number, n)
			}
			wantError := `invalid number "` + n + `"`
			if e.Error() != wantError {
				t.Errorf("got %v, want %v", e.Error(), wantError)
			}
		} else {
			t.Errorf("got %T, want currency.InvalidNumberError", err)
		}
	}

	b, err := a.Mul("0.20")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if b.String() != "4.1980 USD" {
		t.Errorf("got %v, want 4.1980 USD", b.String())
	}
	// Confirm that a is unchanged.
	if a.String() != "20.99 USD" {
		t.Errorf("got %v, want 20.99 USD", a.String())
	}

	// An amount equal to math.MaxInt64.
	d, _ := currency.NewAmount("9223372036854775807", "USD")
	e, err := d.Mul("10")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if e.String() != "92233720368547758070 USD" {
		t.Errorf("got %v, want 92233720368547758070 USD", e.String())
	}
}

func TestAmount_Div(t *testing.T) {
	a, _ := currency.NewAmount("99.99", "USD")

	for _, n := range []string{"INVALID", "NaN", "0"} {
		_, err := a.Div(n)
		if e, ok := err.(currency.InvalidNumberError); ok {
			if e.Number != n {
				t.Errorf("got %v, want %v", e.Number, n)
			}
		} else {
			t.Errorf("got %T, want currency.InvalidNumberError", err)
		}
	}

	b, err := a.Div("3")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if b.String() != "33.33 USD" {
		t.Errorf("got %v, want 33.33 USD", b.String())
	}
	// Confirm that a is unchanged.
	if a.String() != "99.99 USD" {
		t.Errorf("got %v, want 99.99 USD", a.String())
	}

	// An amount equal to math.MaxInt64.
	d, _ := currency.NewAmount("9223372036854775807", "USD")
	e, err := d.Div("0.5")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if e.String() != "18446744073709551614 USD" {
		t.Errorf("got %v, want 18446744073709551614 USD", e.String())
	}

	// Trailing zeros are not turned into an exponent.
	f, _ := currency.NewAmount("1000", "USD")
	g, err := f.Div("2")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if g.String() != "500 USD" {
		t.Errorf("got %v, want 500 USD", g.String())
	}
}

func TestAmount_Split(t *testing.T) {
	a, _ := currency.NewAmount("99.99", "USD")

	for _, n := range []int{0, -1} {
		if _, err := a.Split(n); err == nil {
			t.Errorf("Split(%d): expected an error", n)
		}
	}

	tests := []struct {
		n    int
		want []string
	}{
		{1, []string{"99.99"}},
		{2, []string{"50.00", "49.99"}},
		{7, []string{"14.29", "14.29", "14.29", "14.28", "14.28", "14.28", "14.28"}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d", tt.n), func(t *testing.T) {
			parts, err := a.Split(tt.n)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertParts(t, a, parts, tt.want)
		})
	}
}

func TestAmount_Allocate(t *testing.T) {
	a, _ := currency.NewAmount("99.99", "USD")

	for _, ratios := range [][]int{{}, {0, 0}, {1, -1}} {
		if _, err := a.Allocate(ratios...); err == nil {
			t.Errorf("Allocate(%v): expected an error", ratios)
		}
	}

	tests := []struct {
		number       string
		currencyCode string
		ratios       []int
		want         []string
	}{
		{"99.99", "USD", []int{1}, []string{"99.99"}},
		{"100", "USD", []int{1, 1, 1}, []string{"33.34", "33.33", "33.33"}},
		{"100", "USD", []int{70, 30}, []string{"70.00", "30.00"}},
		{"0.05", "USD", []int{70, 30}, []string{"0.04", "0.01"}},
		{"100", "USD", []int{1, 2, 3}, []string{"16.67", "33.33", "50.00"}},
		{"0", "USD", []int{1, 2, 3}, []string{"0.00", "0.00", "0.00"}},
		// Zero ratios get nothing, including the remainder.
		{"0.05", "USD", []int{0, 1, 1}, []string{"0.00", "0.03", "0.02"}},
		{"-100", "USD", []int{1, 1, 1}, []string{"-33.34", "-33.33", "-33.33"}},
		{"-0.02", "USD", []int{1, 1, 1}, []string{"-0.01", "-0.01", "0.00"}},
		// Currencies with 0 and 3 fraction digits.
		{"100", "JPY", []int{1, 1, 1}, []string{"34", "33", "33"}},
		{"100", "KWD", []int{1, 1, 1}, []string{"33.334", "33.333", "33.333"}},
		// Amounts with more fraction digits than the currency keep their precision.
		{"10.005", "USD", []int{1, 2}, []string{"3.335", "6.670"}},
		{"1E+2", "USD", []int{1, 1, 1}, []string{"33.34", "33.33", "33.33"}},
		// A ratio total larger than math.MaxInt must not overflow.
		{"100", "USD", []int{math.MaxInt, 1}, []string{"100.00", "0.00"}},
		// An amount equal to math.MaxInt64.
		{"9223372036854775807", "USD", []int{1, 2}, []string{"3074457345618258602.34", "6148914691236517204.66"}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s %s / %v", tt.number, tt.currencyCode, tt.ratios), func(t *testing.T) {
			a, _ := currency.NewAmount(tt.number, tt.currencyCode)
			parts, err := a.Allocate(tt.ratios...)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			assertParts(t, a, parts, tt.want)
		})
	}
}

// assertParts checks the parts against the expected numbers and confirms that they add up to a.
func assertParts(t *testing.T, a currency.Amount, parts []currency.Amount, want []string) {
	t.Helper()
	if len(parts) != len(want) {
		t.Fatalf("got %d parts, want %d", len(parts), len(want))
	}
	sum := currency.Amount{}
	for i, part := range parts {
		if part.Number() != want[i] {
			t.Errorf("part %d: got %v, want %v", i, part.Number(), want[i])
		}
		if part.CurrencyCode() != a.CurrencyCode() {
			t.Errorf("part %d: got %v, want %v", i, part.CurrencyCode(), a.CurrencyCode())
		}
		sum, _ = sum.Add(part)
	}
	if !sum.Equal(a) {
		t.Errorf("parts add up to %v, want %v", sum, a)
	}
}

func TestAmount_Round(t *testing.T) {
	tests := []struct {
		number       string
		currencyCode string
		want         string
	}{
		{"12.345", "USD", "12.35"},
		{"12.345", "JPY", "12"},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			a, _ := currency.NewAmount(tt.number, tt.currencyCode)
			b := a.Round()
			if b.Number() != tt.want {
				t.Errorf("got %v, want %v", b.Number(), tt.want)
			}
			// Confirm that a is unchanged.
			if a.Number() != tt.number {
				t.Errorf("got %v, want %v", a.Number(), tt.number)
			}
		})
	}
}

func TestAmount_RoundTo(t *testing.T) {
	tests := []struct {
		number string
		digits uint8
		mode   currency.RoundingMode
		want   string
	}{
		{"12.343", 2, currency.RoundHalfUp, "12.34"},
		{"12.345", 2, currency.RoundHalfUp, "12.35"},
		{"12.347", 2, currency.RoundHalfUp, "12.35"},

		{"12.343", 2, currency.RoundHalfDown, "12.34"},
		{"12.345", 2, currency.RoundHalfDown, "12.34"},
		{"12.347", 2, currency.RoundHalfDown, "12.35"},

		{"12.343", 2, currency.RoundUp, "12.35"},
		{"12.345", 2, currency.RoundUp, "12.35"},
		{"12.347", 2, currency.RoundUp, "12.35"},

		{"12.343", 2, currency.RoundDown, "12.34"},
		{"12.345", 2, currency.RoundDown, "12.34"},
		{"12.347", 2, currency.RoundDown, "12.34"},

		{"12.344", 2, currency.RoundHalfEven, "12.34"},
		{"12.345", 2, currency.RoundHalfEven, "12.34"},
		{"12.346", 2, currency.RoundHalfEven, "12.35"},

		{"12.334", 2, currency.RoundHalfEven, "12.33"},
		{"12.335", 2, currency.RoundHalfEven, "12.34"},
		{"12.336", 2, currency.RoundHalfEven, "12.34"},

		// Negative amounts.
		{"-12.345", 2, currency.RoundHalfUp, "-12.35"},
		{"-12.345", 2, currency.RoundHalfDown, "-12.34"},
		{"-12.345", 2, currency.RoundUp, "-12.35"},
		{"-12.345", 2, currency.RoundDown, "-12.34"},
		{"-12.345", 2, currency.RoundHalfEven, "-12.34"},
		{"-12.335", 2, currency.RoundHalfEven, "-12.34"},

		// More digits that the amount has.
		{"12.345", 4, currency.RoundHalfUp, "12.3450"},
		{"12.345", 4, currency.RoundHalfDown, "12.3450"},

		// Same number of digits that the amount has.
		{"12.345", 3, currency.RoundHalfUp, "12.345"},
		{"12.345", 3, currency.RoundHalfDown, "12.345"},
		{"12.345", 3, currency.RoundUp, "12.345"},
		{"12.345", 3, currency.RoundDown, "12.345"},

		// 0 digits.
		{"12.345", 0, currency.RoundHalfUp, "12"},
		{"12.345", 0, currency.RoundHalfDown, "12"},
		{"12.345", 0, currency.RoundUp, "13"},
		{"12.345", 0, currency.RoundDown, "12"},

		// Amounts larger than math.MaxInt64.
		{"12345678901234567890.0345", 3, currency.RoundHalfUp, "12345678901234567890.035"},
		{"12345678901234567890.0345", 3, currency.RoundHalfDown, "12345678901234567890.034"},
		{"12345678901234567890.0345", 3, currency.RoundUp, "12345678901234567890.035"},
		{"12345678901234567890.0345", 3, currency.RoundDown, "12345678901234567890.034"},

		// Results with many more digits than the amount has.
		{"1", 30, currency.RoundHalfUp, "1.000000000000000000000000000000"},
		{"1", 30, currency.RoundDown, "1.000000000000000000000000000000"},
		{"1E+17", 2, currency.RoundHalfUp, "100000000000000000.00"},

		// Rounding up adds a digit.
		{"9999999999999999999999999999999999999.995", 2, currency.RoundHalfUp, "10000000000000000000000000000000000000.00"},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			a, _ := currency.NewAmount(tt.number, "USD")
			before := a.Number()
			b := a.RoundTo(tt.digits, tt.mode)
			if b.Number() != tt.want {
				t.Errorf("got %v, want %v", b.Number(), tt.want)
			}
			// Confirm that a is unchanged.
			if a.Number() != before {
				t.Errorf("got %v, want %v", a.Number(), before)
			}
		})
	}
}

func TestAmount_RoundToWithConcurrency(t *testing.T) {
	n := 2
	roundingModes := []currency.RoundingMode{
		currency.RoundHalfUp,
		currency.RoundHalfDown,
		currency.RoundUp,
		currency.RoundDown,
	}

	for _, roundingMode := range roundingModes {
		t.Run(fmt.Sprintf("rounding_mode_%d", roundingMode), func(t *testing.T) {
			t.Parallel()

			var allDone sync.WaitGroup
			allDone.Add(n)

			for range n {
				go func() {
					defer allDone.Done()
					amount, _ := currency.NewAmount("10.99", "EUR")
					amount.RoundTo(1, roundingMode)
				}()
			}

			allDone.Wait()
		})
	}
}

func TestAmount_Cmp(t *testing.T) {
	a, _ := currency.NewAmount("3.33", "USD")
	b, _ := currency.NewAmount("3.33", "EUR")
	_, err := a.Cmp(b)
	if e, ok := err.(currency.MismatchError); ok {
		if e.A != a {
			t.Errorf("got %v, want %v", e.A, a)
		}
		if e.B != b {
			t.Errorf("got %v, want %v", e.B, b)
		}
		wantError := `amounts "3.33 USD" and "3.33 EUR" have mismatched currency codes`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.MismatchError", err)
	}

	tests := []struct {
		aNumber string
		bNumber string
		want    int
	}{
		{"3.33", "6.66", -1},
		{"3.33", "3.33", 0},
		{"6.66", "3.33", 1},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			a, _ := currency.NewAmount(tt.aNumber, "USD")
			b, _ := currency.NewAmount(tt.bNumber, "USD")
			got, err := a.Cmp(b)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAmount_Equal(t *testing.T) {
	tests := []struct {
		aNumber       string
		aCurrencyCode string
		bNumber       string
		bCurrencyCode string
		want          bool
	}{
		{"3.33", "USD", "6.66", "EUR", false},
		{"3.33", "USD", "3.33", "EUR", false},
		{"3.33", "USD", "3.33", "USD", true},
		{"3.33", "USD", "6.66", "USD", false},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			a, _ := currency.NewAmount(tt.aNumber, tt.aCurrencyCode)
			b, _ := currency.NewAmount(tt.bNumber, tt.bCurrencyCode)
			got := a.Equal(b)
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAmount_Checks(t *testing.T) {
	tests := []struct {
		number       string
		wantPositive bool
		wantNegative bool
		wantZero     bool
	}{
		{"9.99", true, false, false},
		{"-9.99", false, true, false},
		{"0", false, false, true},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			a, _ := currency.NewAmount(tt.number, "USD")
			gotPositive := a.IsPositive()
			gotNegative := a.IsNegative()
			gotZero := a.IsZero()
			if gotPositive != tt.wantPositive {
				t.Errorf("positive: got %v, want %v", gotPositive, tt.wantPositive)
			}
			if gotNegative != tt.wantNegative {
				t.Errorf("negative: got %v, want %v", gotNegative, tt.wantNegative)
			}
			if gotZero != tt.wantZero {
				t.Errorf("zero: got %v, want %v", gotZero, tt.wantZero)
			}
		})
	}
}

func TestAmount_MarshalBinary(t *testing.T) {
	a, _ := currency.NewAmount("3.45", "USD")
	d, err := a.MarshalBinary()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	got := string(d)
	want := "USD3.45"
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAmount_UnmarshalBinary(t *testing.T) {
	d := []byte("US")
	a := &currency.Amount{}
	err := a.UnmarshalBinary(d)
	if e, ok := err.(currency.InvalidCurrencyCodeError); ok {
		if e.CurrencyCode != "US" {
			t.Errorf("got %v, want US", e.CurrencyCode)
		}
		wantError := `invalid currency code "US"`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.InvalidCurrencyCodeError", err)
	}

	for _, n := range []string{"3,60", "NaN"} {
		d := []byte("USD" + n)
		err := a.UnmarshalBinary(d)
		if e, ok := err.(currency.InvalidNumberError); ok {
			if e.Number != n {
				t.Errorf("got %v, want %v", e.Number, n)
			}
			wantError := `invalid number "` + n + `"`
			if e.Error() != wantError {
				t.Errorf("got %v, want %v", e.Error(), wantError)
			}
		} else {
			t.Errorf("got %T, want currency.InvalidNumberError", err)
		}
	}

	d = []byte("XXX2.60")
	err = a.UnmarshalBinary(d)
	if e, ok := err.(currency.InvalidCurrencyCodeError); ok {
		if e.CurrencyCode != "XXX" {
			t.Errorf("got %v, want XXX", e.CurrencyCode)
		}
		wantError := `invalid currency code "XXX"`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.InvalidCurrencyCodeError", err)
	}

	d = []byte("USD3.45")
	err = a.UnmarshalBinary(d)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if a.Number() != "3.45" {
		t.Errorf("got %v, want 3.45", a.Number())
	}
	if a.CurrencyCode() != "USD" {
		t.Errorf("got %v, want USD", a.CurrencyCode())
	}
}

func TestAmount_MarshalJSON(t *testing.T) {
	a, _ := currency.NewAmount("3.45", "USD")
	d, err := json.Marshal(a)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	got := string(d)
	want := `{"number":"3.45","currency":"USD"}`
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAmount_UnmarshalJSON(t *testing.T) {
	unmarshalled := &currency.Amount{}
	for _, n := range []string{"INVALID", "NaN"} {
		d := []byte(`{"number":"` + n + `","currency":"USD"}`)
		err := json.Unmarshal(d, unmarshalled)
		if e, ok := err.(currency.InvalidNumberError); ok {
			if e.Number != n {
				t.Errorf("got %v, want %v", e.Number, n)
			}
			wantError := `invalid number "` + n + `"`
			if e.Error() != wantError {
				t.Errorf("got %v, want %v", e.Error(), wantError)
			}
		} else {
			t.Errorf("got %T, want currency.InvalidNumberError", err)
		}
	}

	d := []byte(`{"number": {"key": "value"}, "currency": "USD"}`)
	err := json.Unmarshal(d, unmarshalled)
	if e, ok := err.(currency.InvalidNumberError); ok {
		if e.Number != `{"key": "value"}` {
			t.Errorf(`got %v, "want {"key": "value"}"`, e.Number)
		}
		wantError := `invalid number "{\"key\": \"value\"}"`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.InvalidNumberError", err)
	}

	d = []byte(`{"number":3.45,"currency":"USD"}`)
	err = json.Unmarshal(d, unmarshalled)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if unmarshalled.Number() != "3.45" {
		t.Errorf("got %v, want 3.45", unmarshalled.Number())
	}
	if unmarshalled.CurrencyCode() != "USD" {
		t.Errorf("got %v, want USD", unmarshalled.CurrencyCode())
	}

	d = []byte(`{"number":"3.45","currency":"usd"}`)
	err = json.Unmarshal(d, unmarshalled)
	if e, ok := err.(currency.InvalidCurrencyCodeError); ok {
		if e.CurrencyCode != "usd" {
			t.Errorf("got %v, want usd", e.CurrencyCode)
		}
		wantError := `invalid currency code "usd"`
		if e.Error() != wantError {
			t.Errorf("got %v, want %v", e.Error(), wantError)
		}
	} else {
		t.Errorf("got %T, want currency.InvalidCurrencyCodeError", err)
	}

	d = []byte(`{"number":"3.45","currency":"USD"}`)
	err = json.Unmarshal(d, unmarshalled)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if unmarshalled.Number() != "3.45" {
		t.Errorf("got %v, want 3.45", unmarshalled.Number())
	}
	if unmarshalled.CurrencyCode() != "USD" {
		t.Errorf("got %v, want USD", unmarshalled.CurrencyCode())
	}

	d = []byte(`{"number":"0","currency":""}`)
	err = json.Unmarshal(d, unmarshalled)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !unmarshalled.Equal(currency.Amount{}) {
		t.Errorf("got %v, want the zero value", unmarshalled)
	}

	d = []byte(`{'break_please'}`)
	amount := &currency.Amount{}
	err = amount.UnmarshalJSON(d)
	if err == nil {
		t.Errorf("error expected")
	}

}

func TestAmount_Value(t *testing.T) {
	a, _ := currency.NewAmount("3.45", "USD")
	got, _ := a.Value()
	want := "(3.45,USD)"
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	var b currency.Amount
	got, _ = b.Value()
	want = "(0,)"
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAmount_Scan(t *testing.T) {
	tests := []struct {
		src              any
		wantNumber       string
		wantCurrencyCode string
		wantError        string
	}{
		{"", "0", "", ""},
		{nil, "0", "", ""},
		{[]byte(nil), "0", "", ""},
		{"(3.45,USD)", "3.45", "USD", ""},
		{"(3.45,)", "0", "", `invalid currency code ""`},
		{"(,USD)", "0", "", `invalid number ""`},
		{"(NaN,USD)", "0", "", `invalid number "NaN"`},
		{"(0,)", "0", "", ""},
		{"(0,   )", "0", "", ""},
		{[]byte("(0.00000,EUR)"), "0.00000", "EUR", ""},
		{123, "0", "", "value is not a string or []byte: 123"},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			var a currency.Amount
			err := a.Scan(tt.src)
			if a.Number() != tt.wantNumber {
				t.Errorf("number: got %v, want %v", a.Number(), tt.wantNumber)
			}
			if a.CurrencyCode() != tt.wantCurrencyCode {
				t.Errorf("currency code: got %v, want %v", a.CurrencyCode(), tt.wantCurrencyCode)
			}
			errStr := ""
			if err != nil {
				errStr = err.Error()
			}
			if errStr != tt.wantError {
				t.Errorf("error: got %v, want %v", errStr, tt.wantError)
			}
		})
	}

	// Scanning a nil or empty value resets a previously set amount.
	for _, src := range []any{nil, "", []byte(nil)} {
		a, err := currency.NewAmount("3.45", "USD")
		if err != nil {
			t.Fatal(err)
		}
		if err := a.Scan(src); err != nil {
			t.Errorf("Scan(%v): unexpected error %v", src, err)
		}
		if a.Number() != "0" || a.CurrencyCode() != "" {
			t.Errorf("Scan(%v): got %q %q, want zero amount", src, a.Number(), a.CurrencyCode())
		}
	}
}
