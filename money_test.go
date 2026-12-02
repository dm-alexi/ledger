package ledger

import (
	"errors"
	"math"
	"testing"
)

func TestMoney_String(t *testing.T) {
	tests := []struct {
		name  string
		money Money
		want  string
	}{
		{
			name:  "Zero",
			money: 0,
			want:  "0.00",
		},
		{
			name:  "Positive",
			money: 1234,
			want:  "12.34",
		},
		{
			name:  "Negative",
			money: -5,
			want:  "-0.05",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.money.String()
			if got != tt.want {
				t.Errorf("String() = %v, want %v", got, tt.want)
			}
		})

	}
}

func TestParseMoney(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Money
	}{
		{
			name:  "Zero",
			input: "0",
			want:  0,
		},
		{
			name:  "Decimal zero",
			input: "-0.00",
			want:  0,
		},
		{
			name:  "Positive",
			input: "12",
			want:  1200,
		},
		{
			name:  "Decimal positive",
			input: "12.34",
			want:  1234,
		},
		{
			name:  "Negative",
			input: "-12",
			want:  -1200,
		},
		{
			name:  "Decimal negative",
			input: "-12.34",
			want:  -1234,
		},
		{
			name:  "Small amount",
			input: "0.05",
			want:  5,
		},
		{
			name:  "Small negative amount",
			input: "-0.05",
			want:  -5,
		},
		{
			name:  "Minimum",
			input: "-92233720368547758.08",
			want:  math.MinInt64,
		},
		{
			name:  "Maximum",
			input: "92233720368547758.07",
			want:  math.MaxInt64,
		},
		{
			name:  "Plus sign",
			input: "+3",
			want:  300,
		},
		{
			name:  "Leading and trailing whitespaces",
			input: " 1.00  ",
			want:  100,
		},
		{
			name:  "Loose format",
			input: " \t +025555.79   \n",
			want:  2555579,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMoney(tt.input)
			if err != nil {
				t.Fatalf("ParseMoney(%s), got error %v, want nil", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("ParseMoney(%s), got %v, want %v", tt.input, got, tt.want)
			}
		})

	}
}

func TestParseMoney_RoundTrip(t *testing.T) {
	tests := []Money{-1234, 0, -5, 5, -100, math.MaxInt64, math.MinInt64}
	for _, tt := range tests {
		t.Run(tt.String(), func(t *testing.T) {
			got, err := ParseMoney(tt.String())
			if err != nil {
				t.Fatalf("ParseMoney(%s), got error %v, want nil", tt.String(), err)
			}
			if got != tt {
				t.Errorf("ParseMoney(%s), got %v, want %v", tt.String(), got, tt)
			}
		})
	}
}

func TestParseMoney_Error(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "not a number",
			input: "1456fx",
		},
		{
			name:  "two signs",
			input: "--1456",
		},
		{
			name:  "extra decimal point",
			input: "1456.12.00",
		},
		{
			name:  "extra fraction digits",
			input: "1456.1200",
		},
		{
			name:  "out of bounds",
			input: "92233720368547758.08",
		},
		{
			name:  "out of bounds negative",
			input: "-92233720368547758.09",
		},
		{
			name:  "fraction too short",
			input: "1.5",
		},
		{
			name:  "fraction too long",
			input: "1.555",
		},
		{
			name:  "no integer part",
			input: ".50",
		},
		{
			name:  "empty",
			input: "",
		},
		{
			name:  "whitespaces only",
			input: "     ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseMoney(tt.input)
			if !errors.Is(err, ErrParse) {
				t.Fatalf("ParseMoney(%s), got error %v, want %v", tt.input, err, ErrParse)
			}
		})

	}
}
