package zcash

import "testing"

func TestParseZIP321(t *testing.T) {
	t.Parallel()

	amount := int64(376876902796286)
	empty := ""
	memo := "This is a simple memo."
	label := "coffee"
	message := "Thank you"

	tests := []struct {
		name    string
		uri     string
		want    *PaymentRequest
		errCode ErrorCode
	}{
		{
			name: "address only",
			uri:  "zcash:ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k",
			want: &PaymentRequest{
				Address: "ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k",
			},
		},
		{
			name: "with amount",
			uri:  "zcash:ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k?amount=3768769.02796286&message=",
			want: &PaymentRequest{
				Address:        "ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k",
				AmountZatoshis: &amount,
				Message:        &empty,
			},
		},
		{
			name: "with memo",
			uri:  "zcash:ztestsapling10yy2ex5dcqkclhc7z7yrnjq2z6feyjad56ptwlfgmy77dmaqqrl9gyhprdx59qgmsnyfska2kez?amount=1&memo=VGhpcyBpcyBhIHNpbXBsZSBtZW1vLg&message=Thank%20you%20for%20your%20purchase",
			want: &PaymentRequest{
				Address:        "ztestsapling10yy2ex5dcqkclhc7z7yrnjq2z6feyjad56ptwlfgmy77dmaqqrl9gyhprdx59qgmsnyfska2kez",
				AmountZatoshis: int64Ptr(100000000),
				Memo:           &memo,
				Message:        stringPtr("Thank you for your purchase"),
			},
		},
		{
			name: "label and message and unknown params",
			uri:  "zcash:ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k?label=coffee&message=Thank%20you&vendor=demo",
			want: &PaymentRequest{
				Address:     "ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k",
				Label:       &label,
				Message:     &message,
				OtherParams: map[string]string{"vendor": "demo"},
			},
		},
		{
			name:    "invalid scheme",
			uri:     "https://example.com",
			errCode: ErrParse,
		},
		{
			name:    "invalid amount",
			uri:     "zcash:ztestsapling10yy2ex5dcqkclhc7z7yrnjq2z6feyjad56ptwlfgmy77dmaqqrl9gyhprdx59qgmsnyfska2kez?amount=-1",
			errCode: ErrParse,
		},
		{
			name:    "invalid utf8 after percent decode",
			uri:     "zcash:ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k?message=%FF",
			errCode: ErrParse,
		},
		{
			name:    "duplicate parameters unsupported",
			uri:     "zcash:?amount=1.234&amount=2.345&address=tmEZhbWHTpdKMw5it8YDspUXSMGQyFwovpU",
			errCode: ErrParse,
		},
		{
			name:    "empty uri",
			uri:     "",
			errCode: ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := ParseZIP321(tt.uri)
			if tt.errCode != "" {
				assertErrorCode(t, err, tt.errCode)
				return
			}

			if err != nil {
				t.Fatalf("ParseZIP321(%q) unexpected error: %v", tt.uri, err)
			}
			assertPaymentRequestEqual(t, got, tt.want)
		})
	}
}

func TestRenderZIP321(t *testing.T) {
	t.Parallel()

	t.Run("canonical render", func(t *testing.T) {
		t.Parallel()

		req := PaymentRequest{
			Address:        "ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k",
			AmountZatoshis: int64Ptr(125000000),
			Label:          stringPtr("coffee"),
			Message:        stringPtr("hello"),
		}

		got, err := RenderZIP321(req)
		if err != nil {
			t.Fatalf("RenderZIP321 unexpected error: %v", err)
		}

		want := "zcash:ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k?amount=1.25&label=coffee&message=hello"
		if got != want {
			t.Fatalf("RenderZIP321() = %q, want %q", got, want)
		}
	})

	t.Run("round trip", func(t *testing.T) {
		t.Parallel()

		req := PaymentRequest{
			Address:        "ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k",
			AmountZatoshis: int64Ptr(100000000),
			Memo:           stringPtr("This is a simple memo."),
			OtherParams:    map[string]string{"vendor": "demo"},
		}

		uri, err := RenderZIP321(req)
		if err != nil {
			t.Fatalf("RenderZIP321 unexpected error: %v", err)
		}

		parsed, err := ParseZIP321(uri)
		if err != nil {
			t.Fatalf("ParseZIP321 unexpected error: %v", err)
		}

		assertPaymentRequestEqual(t, parsed, &req)
	})

	t.Run("missing address", func(t *testing.T) {
		t.Parallel()

		_, err := RenderZIP321(PaymentRequest{})
		assertErrorCode(t, err, ErrInvalidInput)
	})
}

func int64Ptr(v int64) *int64 {
	return &v
}

func stringPtr(v string) *string {
	return &v
}

func assertPaymentRequestEqual(t *testing.T, got, want *PaymentRequest) {
	t.Helper()

	if got == nil || want == nil {
		if got != want {
			t.Fatalf("payment request mismatch: got=%v want=%v", got, want)
		}
		return
	}

	if got.Address != want.Address {
		t.Fatalf("Address = %q, want %q", got.Address, want.Address)
	}

	compareOptionalInt64(t, "AmountZatoshis", got.AmountZatoshis, want.AmountZatoshis)
	compareOptionalString(t, "Memo", got.Memo, want.Memo)
	compareOptionalString(t, "Label", got.Label, want.Label)
	compareOptionalString(t, "Message", got.Message, want.Message)

	if len(got.OtherParams) != len(want.OtherParams) {
		t.Fatalf("OtherParams len = %d, want %d", len(got.OtherParams), len(want.OtherParams))
	}
	for k, wantV := range want.OtherParams {
		if got.OtherParams[k] != wantV {
			t.Fatalf("OtherParams[%q] = %q, want %q", k, got.OtherParams[k], wantV)
		}
	}
}

func compareOptionalInt64(t *testing.T, field string, got, want *int64) {
	t.Helper()

	if got == nil || want == nil {
		if got != want {
			t.Fatalf("%s mismatch: got=%v want=%v", field, got, want)
		}
		return
	}
	if *got != *want {
		t.Fatalf("%s = %d, want %d", field, *got, *want)
	}
}

func compareOptionalString(t *testing.T, field string, got, want *string) {
	t.Helper()

	if got == nil || want == nil {
		if got != want {
			t.Fatalf("%s mismatch: got=%v want=%v", field, got, want)
		}
		return
	}
	if *got != *want {
		t.Fatalf("%s = %q, want %q", field, *got, *want)
	}
}
