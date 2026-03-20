package zcash

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type addressFixture struct {
	Input          string `json:"input"`
	ExpectedOutput struct {
		Valid      bool        `json:"valid"`
		Network    Network     `json:"network"`
		Kind       AddressKind `json:"kind"`
		Normalized string      `json:"normalized"`
	} `json:"expected_output"`
	ExpectedErrorCode string `json:"expected_error_code"`
	UpstreamReference string `json:"upstream_reference"`
}

type zip321Fixture struct {
	URI               string          `json:"uri"`
	Request           *PaymentRequest `json:"request"`
	Rendered          string          `json:"rendered"`
	ExpectedErrorCode string          `json:"expected_error_code"`
	UpstreamReference string          `json:"upstream_reference"`
}

func TestAddressFixtures(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob(filepath.Join("..", "testdata", "addresses", "*.json"))
	if err != nil {
		t.Fatalf("Glob failed: %v", err)
	}

	for _, file := range files {
		file := file
		t.Run(filepath.Base(file), func(t *testing.T) {
			t.Parallel()

			var fixture addressFixture
			loadJSONFixture(t, file, &fixture)

			if got := IsValidAddress(fixture.Input); got != fixture.ExpectedOutput.Valid {
				t.Fatalf("[%s] IsValidAddress = %v, want %v", fixture.UpstreamReference, got, fixture.ExpectedOutput.Valid)
			}

			if fixture.ExpectedErrorCode != "" {
				_, err := AddressNetwork(fixture.Input)
				assertErrorCode(t, err, ErrorCode(fixture.ExpectedErrorCode))
				return
			}

			network, err := AddressNetwork(fixture.Input)
			if err != nil {
				t.Fatalf("[%s] AddressNetwork unexpected error: %v", fixture.UpstreamReference, err)
			}
			if network != fixture.ExpectedOutput.Network {
				t.Fatalf("[%s] AddressNetwork = %q, want %q", fixture.UpstreamReference, network, fixture.ExpectedOutput.Network)
			}

			kind, err := AddressKindOf(fixture.Input)
			if err != nil {
				t.Fatalf("[%s] AddressKindOf unexpected error: %v", fixture.UpstreamReference, err)
			}
			if kind != fixture.ExpectedOutput.Kind {
				t.Fatalf("[%s] AddressKindOf = %q, want %q", fixture.UpstreamReference, kind, fixture.ExpectedOutput.Kind)
			}

			normalized, err := NormalizeAddress(fixture.Input)
			if err != nil {
				t.Fatalf("[%s] NormalizeAddress unexpected error: %v", fixture.UpstreamReference, err)
			}
			if normalized != fixture.ExpectedOutput.Normalized {
				t.Fatalf("[%s] NormalizeAddress = %q, want %q", fixture.UpstreamReference, normalized, fixture.ExpectedOutput.Normalized)
			}
		})
	}
}

func TestZIP321Fixtures(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob(filepath.Join("..", "testdata", "zip321", "*.json"))
	if err != nil {
		t.Fatalf("Glob failed: %v", err)
	}

	for _, file := range files {
		file := file
		t.Run(filepath.Base(file), func(t *testing.T) {
			t.Parallel()

			var fixture zip321Fixture
			loadJSONFixture(t, file, &fixture)

			if fixture.ExpectedErrorCode != "" {
				_, err := ParseZIP321(fixture.URI)
				assertErrorCode(t, err, ErrorCode(fixture.ExpectedErrorCode))
				return
			}

			req, err := ParseZIP321(fixture.URI)
			if err != nil {
				t.Fatalf("[%s] ParseZIP321 unexpected error: %v", fixture.UpstreamReference, err)
			}
			assertPaymentRequestEqual(t, req, fixture.Request)

			rendered, err := RenderZIP321(*fixture.Request)
			if err != nil {
				t.Fatalf("[%s] RenderZIP321 unexpected error: %v", fixture.UpstreamReference, err)
			}
			if rendered != fixture.Rendered {
				t.Fatalf("[%s] RenderZIP321 = %q, want %q", fixture.UpstreamReference, rendered, fixture.Rendered)
			}
		})
	}
}

func loadJSONFixture(t *testing.T, path string, dest any) {
	t.Helper()

	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) failed: %v", path, err)
	}

	if err := json.Unmarshal(payload, dest); err != nil {
		t.Fatalf("Unmarshal(%q) failed: %v", path, err)
	}
}
