package ffi

/*
#cgo pkg-config: zodl_zcash
#include <stdint.h>
#include <stdlib.h>
#include "zodl_zcash.h"
*/
import "C"

import (
	"fmt"
	"sync"
	"unsafe"
)

var ffiMu sync.Mutex

type StatusError struct {
	Status  int32
	Message string
}

func (e *StatusError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("ffi status %d", e.Status)
}

func AddressIsValid(input string) bool {
	cInput := C.CString(input)
	defer C.free(unsafe.Pointer(cInput))

	return int32(C.zodl_zcash_address_is_valid(cInput)) == 1
}

func AddressNetwork(input string) ([]byte, error) {
	value, err := callStringWithInput(input, func(cInput *C.char, out **C.char) C.int32_t {
		return C.zodl_zcash_address_network(cInput, out)
	})
	if err != nil {
		return nil, err
	}
	return []byte(value), nil
}

func AddressKind(input string) ([]byte, error) {
	value, err := callStringWithInput(input, func(cInput *C.char, out **C.char) C.int32_t {
		return C.zodl_zcash_address_kind(cInput, out)
	})
	if err != nil {
		return nil, err
	}
	return []byte(value), nil
}

func NormalizeAddress(input string) (string, error) {
	return callStringWithInput(input, func(cInput *C.char, out **C.char) C.int32_t {
		return C.zodl_zcash_address_normalize(cInput, out)
	})
}

func ParseZIP321(uri string) ([]byte, error) {
	value, err := callStringWithInput(uri, func(cInput *C.char, out **C.char) C.int32_t {
		return C.zodl_zcash_zip321_parse(cInput, out)
	})
	if err != nil {
		return nil, err
	}
	return []byte(value), nil
}

func RenderZIP321(payload string) (string, error) {
	return callStringWithInput(payload, func(cInput *C.char, out **C.char) C.int32_t {
		return C.zodl_zcash_zip321_render(cInput, out)
	})
}

func callStringWithInput(input string, fn func(*C.char, **C.char) C.int32_t) (string, error) {
	ffiMu.Lock()
	defer ffiMu.Unlock()

	cInput := C.CString(input)
	defer C.free(unsafe.Pointer(cInput))

	var out *C.char
	status := int32(fn(cInput, &out))
	if status != 0 {
		return "", lastErrorLocked(status)
	}

	return takeOwnedString(out), nil
}

func lastErrorLocked(status int32) error {
	ptr := C.zodl_zcash_last_error_message()
	if ptr == nil {
		return &StatusError{Status: status}
	}
	defer C.zodl_zcash_error_message_free(ptr)

	return &StatusError{
		Status:  status,
		Message: C.GoString(ptr),
	}
}
