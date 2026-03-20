package ffi

/*
#cgo CFLAGS: -I${SRCDIR}/../../../rust/include
#include <stdlib.h>
#include "zodl_zcash.h"
*/
import "C"

func takeOwnedString(ptr *C.char) string {
	if ptr == nil {
		return ""
	}
	defer C.zodl_zcash_string_free(ptr)
	return C.GoString(ptr)
}
