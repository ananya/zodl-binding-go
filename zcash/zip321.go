package zcash

import (
	"encoding/json"
	"fmt"

	internalffi "github.com/ananya/zodl-binding-go/zcash/internal/ffi"
)

type PaymentRequest struct {
	Address        string            `json:"address"`
	AmountZatoshis *int64            `json:"amount_zatoshis,omitempty"`
	Memo           *string           `json:"memo,omitempty"`
	Label          *string           `json:"label,omitempty"`
	Message        *string           `json:"message,omitempty"`
	OtherParams    map[string]string `json:"other_params,omitempty"`
}

// ParseZIP321 parses a single-payment ZIP-321 URI.
// Upstream compatibility: ZIP-321 support is a local extension over the upstream
// `zip321` crate rather than a function sourced from `light-client-ffi`.
func ParseZIP321(uri string) (*PaymentRequest, error) {
	payload, err := internalffi.ParseZIP321(uri)
	if err != nil {
		return nil, wrapFFIError(err)
	}

	var decoded PaymentRequest
	if err := json.Unmarshal(payload, &decoded); err != nil {
		return nil, &Error{
			Code:    ErrInternal,
			Message: fmt.Sprintf("failed to decode ZIP-321 payload: %v", err),
		}
	}

	return &decoded, nil
}

// RenderZIP321 renders a single-payment ZIP-321 URI.
// Upstream compatibility: ZIP-321 support is a local extension over the upstream
// `zip321` crate rather than a function sourced from `light-client-ffi`.
func RenderZIP321(req PaymentRequest) (string, error) {
	encoded, err := json.Marshal(req)
	if err != nil {
		return "", &Error{
			Code:    ErrInternal,
			Message: fmt.Sprintf("failed to encode ZIP-321 payload: %v", err),
		}
	}

	value, err := internalffi.RenderZIP321(string(encoded))
	if err != nil {
		return "", wrapFFIError(err)
	}

	return value, nil
}
