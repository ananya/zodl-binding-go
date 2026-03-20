# zodl-binding-go

`zodl-binding-go` is an alpha Go binding for a small Zcash surface area. It wraps Zcash Rust functionality through a C ABI shim and keeps its compatibility target anchored to `zcash-light-client-ffi` semantics where that surface exists.

## Alpha Status

This package is `v0.1.0-alpha` software. The public API is intentionally small and may change while the binding matures.

## Scope

`v0.1.0-alpha.1` currently supports:

- address validation
- address network detection
- address kind detection
- address normalization
- ZIP-321 parse/render for single-payment requests

Out of scope for this alpha:

- wallet sync
- transaction construction
- private payment building
- account derivation

## Install

```bash
go get github.com/ananya/zodl-binding-go@v0.1.0-alpha.1
```

This repository links against a Rust static library discovered via `pkg-config`. Install the native library into a user-writable prefix before running Go tests or building downstream binaries:

```bash
PREFIX="${HOME}/.cache/zodl-zcash" \
CARGO_TARGET_DIR="${HOME}/.cache/zodl-zcash-target" \
sh ./scripts/install_native.sh
export PKG_CONFIG_PATH="${HOME}/.cache/zodl-zcash/lib/pkgconfig:${PKG_CONFIG_PATH}"
go test ./...
```

If you are consuming the module via `go get`, run the same installer from the module directory reported by `go list -f '{{.Dir}}' -m github.com/ananya/zodl-binding-go`.

## Requirements

- Go 1.21+
- a Rust stable toolchain new enough for the pinned Zcash crate versions
- `pkg-config`

## Examples

Validate and classify an address:

```go
package main

import (
	"fmt"

	"github.com/ananya/zodl-binding-go/zcash"
)

func main() {
	addr := "t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs"

	fmt.Println(zcash.IsValidAddress(addr))

	network, _ := zcash.AddressNetwork(addr)
	kind, _ := zcash.AddressKindOf(addr)
	fmt.Println(network, kind)
}
```

Parse a ZIP-321 URI:

```go
req, err := zcash.ParseZIP321("zcash:ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k?amount=1.25&message=hello")
if err != nil {
	panic(err)
}
fmt.Println(req.Address)
```

Render a ZIP-321 URI:

```go
amount := int64(125000000)
uri, err := zcash.RenderZIP321(zcash.PaymentRequest{
	Address:        "ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k",
	AmountZatoshis: &amount,
})
if err != nil {
	panic(err)
}
fmt.Println(uri)
```

## Compatibility

The compatibility baseline is documented in [compat/compatibility.md](compat/compatibility.md).

Summary:

| Capability | Status |
|---|---|
| Address validation | Full |
| Address network detection | Full |
| Address kind detection | Full |
| Address normalization | Full |
| ZIP-321 parse | Extension |
| ZIP-321 render | Extension |
| Wallet sync | Not yet implemented |
| Private payment construction | Not yet implemented |

## Roadmap

- account and address derivation helpers
- wallet sync helpers over the light client stack
- payment construction primitives
- stronger compatibility and API stability after alpha
