package main

import (
	"errors"
	"testing"
)

func TestToRoman(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want string
	}{
		{name: "smallest", in: 1, want: "I"},
		{name: "four", in: 4, want: "IV"},
		{name: "nine", in: 9, want: "IX"},
		{name: "forty", in: 40, want: "XL"},
		{name: "ninety", in: 90, want: "XC"},
		{name: "four hundred", in: 400, want: "CD"},
		{name: "nine hundred", in: 900, want: "CM"},
		{name: "year", in: 1987, want: "MCMLXXXVII"},
		{name: "largest", in: 3999, want: "MMMCMXCIX"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ToRoman(tc.in)
			if err != nil {
				t.Fatalf("ToRoman(%d) returned error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("ToRoman(%d) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestRoundTripTable(t *testing.T) {
	for _, pair := range numeralTable {
		numeral, err := ToRoman(pair.value)
		if err != nil {
			t.Fatalf("ToRoman(%d) returned error: %v", pair.value, err)
		}
		got, err := FromRoman(numeral)
		if err != nil {
			t.Fatalf("FromRoman(%q) returned error: %v", numeral, err)
		}
		if got != pair.value {
			t.Fatalf("round trip of %d gave %d", pair.value, got)
		}
	}
}

func TestToRomanRange(t *testing.T) {
	for _, n := range []int{-1, 0, 4000} {
		if _, err := ToRoman(n); !errors.Is(err, ErrOutOfRange) {
			t.Fatalf("ToRoman(%d) error = %v, want ErrOutOfRange", n, err)
		}
	}
}

func TestFromRoman(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want int
	}{
		{name: "single", in: "I", want: 1},
		{name: "subtractive", in: "IV", want: 4},
		{name: "year", in: "MCMLXXXVII", want: 1987},
		{name: "lowercase", in: "mcmlxxxvii", want: 1987},
		{name: "largest", in: "MMMCMXCIX", want: 3999},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := FromRoman(tc.in)
			if err != nil {
				t.Fatalf("FromRoman(%q) returned error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("FromRoman(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestFromRomanErrors(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want error
	}{
		{name: "empty", in: "", want: ErrEmptyNumeral},
		{name: "unknown symbol", in: "ABC", want: ErrInvalidSymbol},
		{name: "repeated too often", in: "IIII", want: ErrBadOrder},
		{name: "descending pair", in: "VX", want: ErrBadOrder},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := FromRoman(tc.in)
			if !errors.Is(err, tc.want) {
				t.Fatalf("FromRoman(%q) error = %v, want %v", tc.in, err, tc.want)
			}
		})
	}
}
