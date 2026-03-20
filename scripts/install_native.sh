#!/bin/sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)
CACHE_ROOT=${XDG_CACHE_HOME:-${HOME}/.cache}
PREFIX=${PREFIX:-"$CACHE_ROOT/zodl-zcash"}
TARGET_DIR=${CARGO_TARGET_DIR:-"$CACHE_ROOT/zodl-zcash-target"}

mkdir -p "$PREFIX/lib/pkgconfig" "$PREFIX/include" "$TARGET_DIR"

CARGO_TOOLCHAIN=
if cargo +1.85.1 --version >/dev/null 2>&1; then
  CARGO_TOOLCHAIN=+1.85.1
fi

NATIVE_STATIC_LIBS_OUTPUT=$(
  cargo ${CARGO_TOOLCHAIN} rustc \
    --manifest-path "$REPO_ROOT/rust/Cargo.toml" \
    --lib \
    --release \
    --target-dir "$TARGET_DIR" \
    -- \
    --print native-static-libs 2>&1
)

NATIVE_STATIC_LIBS=$(
  printf '%s\n' "$NATIVE_STATIC_LIBS_OUTPUT" \
    | sed -n 's/^note: native-static-libs: //p' \
    | tail -n 1
)

cp "$TARGET_DIR/release/libzodl_zcash.a" "$PREFIX/lib/libzodl_zcash.a"
cp "$REPO_ROOT/rust/include/zodl_zcash.h" "$PREFIX/include/zodl_zcash.h"

cat > "$PREFIX/lib/pkgconfig/zodl_zcash.pc" <<EOF
prefix=$PREFIX
libdir=\${prefix}/lib
includedir=\${prefix}/include

Name: zodl_zcash
Description: Zodl Zcash Rust FFI static library
Version: 0.1.0-alpha.1
Libs: -L\${libdir} -lzodl_zcash ${NATIVE_STATIC_LIBS}
Cflags: -I\${includedir}
EOF

printf '%s\n' "installed zodl_zcash into $PREFIX"
printf '%s\n' "export PKG_CONFIG_PATH=\"$PREFIX/lib/pkgconfig\${PKG_CONFIG_PATH:+:\$PKG_CONFIG_PATH}\""
