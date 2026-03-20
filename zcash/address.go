package zcash

import (
	"encoding/json"
	"fmt"

	internalffi "github.com/ananya/zodl-binding-go/zcash/internal/ffi"
)

type Network string

const (
	NetworkMainnet Network = "mainnet"
	NetworkTestnet Network = "testnet"
	NetworkRegtest Network = "regtest"
	NetworkUnknown Network = "unknown"
)

type AddressKind string

const (
	AddressTransparent AddressKind = "transparent"
	AddressSapling     AddressKind = "sapling"
	AddressUnified     AddressKind = "unified"
	AddressTEX         AddressKind = "tex"
	AddressUnknown     AddressKind = "unknown"
)

type networkPayload struct {
	Network Network `json:"network"`
}

type kindPayload struct {
	Kind AddressKind `json:"kind"`
}

// IsValidAddress reports whether the input is a syntactically valid Zcash address.
// Upstream compatibility: this mirrors address parsing behavior from the underlying
// Zcash address parsing crates.
func IsValidAddress(input string) bool {
	return internalffi.AddressIsValid(input)
}

// AddressNetwork classifies the address network.
// Upstream compatibility: this relies on the same canonical parse and network
// classification logic as the underlying Rust crates.
func AddressNetwork(input string) (Network, error) {
	payload, err := internalffi.AddressNetwork(input)
	if err != nil {
		return "", wrapFFIError(err)
	}

	var decoded networkPayload
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return "", &Error{
			Code:    ErrInternal,
			Message: fmt.Sprintf("failed to decode network payload: %v", err),
		}
	}

	return decoded.Network, nil
}

// AddressKindOf classifies the address kind.
// Upstream compatibility: this mirrors kind detection built on the same parsed
// address representation as the original Rust implementation.
func AddressKindOf(input string) (AddressKind, error) {
	payload, err := internalffi.AddressKind(input)
	if err != nil {
		return "", wrapFFIError(err)
	}

	var decoded kindPayload
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return "", &Error{
			Code:    ErrInternal,
			Message: fmt.Sprintf("failed to decode kind payload: %v", err),
		}
	}

	return decoded.Kind, nil
}

// NormalizeAddress returns the canonical string form for a parsed address.
// Upstream compatibility: this is a thin wrapper over parse-then-encode behavior.
func NormalizeAddress(input string) (string, error) {
	value, err := internalffi.NormalizeAddress(input)
	if err != nil {
		return "", wrapFFIError(err)
	}
	return value, nil
}
