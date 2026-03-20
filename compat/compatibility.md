# Compatibility Matrix

| Capability | Upstream source | Upstream symbol / concept | Go binding status | Notes |
|---|---|---|---|---|
| Address validation | `light-client-ffi` | documented FFI behavior | Full | same semantics |
| Address network detection | `light-client-ffi` or Zcash crate behavior | documented address parsing behavior | Full | thin wrapper |
| Address kind detection | `light-client-ffi` or Zcash crate behavior | documented address parsing behavior | Full | thin wrapper |
| Address normalization | local shim over upstream crates | normalization behavior | Full | compatibility-oriented extension |
| ZIP-321 parse | local shim over `zip321` crate | `zip321` parse/render behavior | Extension | not present in upstream FFI |
| ZIP-321 render | local shim over `zip321` crate | `zip321` parse/render behavior | Extension | not present in upstream FFI |
| Wallet sync | `light-client-ffi` | sync/account DB APIs | Not yet implemented | out of scope for alpha |
| Private payment construction | `light-client-ffi` | transaction APIs | Not yet implemented | out of scope for alpha |

