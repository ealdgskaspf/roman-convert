package main

import (
	"errors"
	"fmt"
	"strings"
)

const (
	// MinValue is the smallest integer the converter accepts.
	MinValue = 1
	// MaxValue is the largest integer the converter accepts.
	MaxValue = 3999
)

var (
	ErrOutOfRange    = errors.New("value out of supported range")
	ErrEmptyNumeral  = errors.New("numeral is empty")
	ErrInvalidSymbol = errors.New("numeral contains an invalid symbol")
	ErrBadOrder      = errors.New("numeral is not in canonical order")
)

type numeralPair struct {
	value  int
	symbol string
}

// numeralTable lists the symbols from largest to smallest so that greedy
// subtraction always produces the canonical form.
var numeralTable = []numeralPair{
	{1000, "M"},
	{900, "CM"},
	{500, "D"},
	{400, "CD"},
	{100, "C"},
	{90, "XC"},
	{50, "L"},
	{40, "XL"},
	{10, "X"},
	{9, "IX"},
	{5, "V"},
	{4, "IV"},
	{1, "I"},
}

var symbolValues = map[byte]int{
	'I': 1,
	'V': 5,
	'X': 10,
	'L': 50,
	'C': 100,
	'D': 500,
	'M': 1000,
}

// ToRoman renders n as a Roman numeral between I and MMMCMXCIX.
func ToRoman(n int) (string, error) {
	if n < MinValue || n > MaxValue {
		return "", fmt.Errorf("%w: %d", ErrOutOfRange, n)
	}

	var b strings.Builder
	for _, pair := range numeralTable {
		for n >= pair.value {
			b.WriteString(pair.symbol)
			n -= pair.value
		}
	}
	return b.String(), nil
}

// FromRoman parses a Roman numeral and returns its integer value. The input is
// matched case-insensitively but must be canonical, so IIII and VX fail.
func FromRoman(s string) (int, error) {
	if s == "" {
		return 0, ErrEmptyNumeral
	}

	upper := strings.ToUpper(s)
	total := 0
	for i := 0; i < len(upper); i++ {
		value, ok := symbolValues[upper[i]]
		if !ok {
			return 0, fmt.Errorf("%w: %q", ErrInvalidSymbol, upper[i])
		}
		if i+1 < len(upper) {
			if next, ok := symbolValues[upper[i+1]]; ok && value < next {
				total -= value
				continue
			}
		}
		total += value
	}

	canonical, err := ToRoman(total)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrBadOrder, s)
	}
	if canonical != upper {
		return 0, fmt.Errorf("%w: %q", ErrBadOrder, s)
	}
	return total, nil
}
