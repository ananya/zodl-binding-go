package zcash

import (
	"errors"
	"strings"
	"testing"
)

func TestIsValidAddress(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "transparent mainnet",
			input: "t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs",
			want:  true,
		},
		{
			name:  "sapling testnet",
			input: "ztestsapling1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqfhgwqu",
			want:  true,
		},
		{
			name:  "unified mainnet",
			input: "u1qpatys4zruk99pg59gcscrt7y6akvl9vrhcfyhm9yxvxz7h87q6n8cgrzzpe9zru68uq39uhmlpp5uefxu0su5uqyqfe5zp3tycn0ecl",
			want:  true,
		},
		{
			name:  "malformed",
			input: "not-a-zcash-address",
			want:  false,
		},
		{
			name:  "empty",
			input: "",
			want:  false,
		},
		{
			name:  "whitespace padded",
			input: " t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs ",
			want:  true,
		},
		{
			name:  "uppercase or mixed-case invalid",
			input: strings.ToUpper("zs1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqpq6d8g"),
			want:  false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := IsValidAddress(tt.input); got != tt.want {
				t.Fatalf("IsValidAddress(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestAddressNetwork(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    Network
		errCode ErrorCode
	}{
		{
			name:  "mainnet transparent",
			input: "t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs",
			want:  NetworkMainnet,
		},
		{
			name:  "testnet sapling",
			input: "ztestsapling1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqfhgwqu",
			want:  NetworkTestnet,
		},
		{
			name:    "invalid",
			input:   "bad",
			errCode: ErrParse,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := AddressNetwork(tt.input)
			if tt.errCode != "" {
				assertErrorCode(t, err, tt.errCode)
				return
			}

			if err != nil {
				t.Fatalf("AddressNetwork(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("AddressNetwork(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestAddressKindOf(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    AddressKind
		errCode ErrorCode
	}{
		{
			name:  "transparent",
			input: "t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs",
			want:  AddressTransparent,
		},
		{
			name:  "sapling",
			input: "zs1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqpq6d8g",
			want:  AddressSapling,
		},
		{
			name:  "unified",
			input: "u1qpatys4zruk99pg59gcscrt7y6akvl9vrhcfyhm9yxvxz7h87q6n8cgrzzpe9zru68uq39uhmlpp5uefxu0su5uqyqfe5zp3tycn0ecl",
			want:  AddressUnified,
		},
		{
			name:    "invalid",
			input:   "bad",
			errCode: ErrParse,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := AddressKindOf(tt.input)
			if tt.errCode != "" {
				assertErrorCode(t, err, tt.errCode)
				return
			}

			if err != nil {
				t.Fatalf("AddressKindOf(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("AddressKindOf(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestNormalizeAddress(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    string
		errCode ErrorCode
	}{
		{
			name:  "already canonical",
			input: "t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs",
			want:  "t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs",
		},
		{
			name:  "trim whitespace",
			input: " t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs ",
			want:  "t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs",
		},
		{
			name:    "invalid input",
			input:   "bad",
			errCode: ErrParse,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := NormalizeAddress(tt.input)
			if tt.errCode != "" {
				assertErrorCode(t, err, tt.errCode)
				return
			}

			if err != nil {
				t.Fatalf("NormalizeAddress(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("NormalizeAddress(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func assertErrorCode(t *testing.T, err error, want ErrorCode) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected error %q, got nil", want)
	}

	var zerr *Error
	if !errors.As(err, &zerr) {
		t.Fatalf("expected *Error, got %T (%v)", err, err)
	}

	if zerr.Code != want {
		t.Fatalf("error code = %q, want %q", zerr.Code, want)
	}
}
