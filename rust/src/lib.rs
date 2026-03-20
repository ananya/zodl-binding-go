mod address;
mod error;
mod zip321;

use crate::error::{
    clear_last_error, last_error_message, set_last_error, to_c_string, FfiError, STATUS_INTERNAL,
};
use std::ffi::{CStr, CString};
use std::os::raw::c_char;
use std::panic::{catch_unwind, AssertUnwindSafe};

#[no_mangle]
pub extern "C" fn zodl_zcash_address_is_valid(input: *const c_char) -> i32 {
    match read_input(input).ok() {
        Some(value) => i32::from(address::is_valid(&value)),
        None => 0,
    }
}

#[no_mangle]
pub extern "C" fn zodl_zcash_address_network(
    input: *const c_char,
    out_json: *mut *mut c_char,
) -> i32 {
    handle_string_result(out_json, || {
        let input = read_input(input)?;
        address::network(&input)
    })
}

#[no_mangle]
pub extern "C" fn zodl_zcash_address_kind(input: *const c_char, out_json: *mut *mut c_char) -> i32 {
    handle_string_result(out_json, || {
        let input = read_input(input)?;
        address::kind(&input)
    })
}

#[no_mangle]
pub extern "C" fn zodl_zcash_address_normalize(
    input: *const c_char,
    out_str: *mut *mut c_char,
) -> i32 {
    handle_string_result(out_str, || {
        let input = read_input(input)?;
        address::normalize(&input)
    })
}

#[no_mangle]
pub extern "C" fn zodl_zcash_zip321_parse(uri: *const c_char, out_json: *mut *mut c_char) -> i32 {
    handle_string_result(out_json, || {
        let uri = read_input(uri)?;
        zip321::parse_uri(&uri)
    })
}

#[no_mangle]
pub extern "C" fn zodl_zcash_zip321_render(
    json_spec: *const c_char,
    out_str: *mut *mut c_char,
) -> i32 {
    handle_string_result(out_str, || {
        let json_spec = read_input(json_spec)?;
        zip321::render_from_json(&json_spec)
    })
}

#[no_mangle]
pub extern "C" fn zodl_zcash_last_error_message() -> *mut c_char {
    last_error_message()
}

#[no_mangle]
pub extern "C" fn zodl_zcash_string_free(ptr: *mut c_char) {
    if ptr.is_null() {
        return;
    }

    // SAFETY: `ptr` must come from `CString::into_raw` in this library.
    unsafe {
        let _ = CString::from_raw(ptr);
    }
}

#[no_mangle]
pub extern "C" fn zodl_zcash_error_message_free(ptr: *mut c_char) {
    zodl_zcash_string_free(ptr);
}

fn handle_string_result<F>(out: *mut *mut c_char, f: F) -> i32
where
    F: FnOnce() -> Result<String, FfiError>,
{
    match catch_unwind(AssertUnwindSafe(f)) {
        Ok(Ok(value)) => {
            clear_last_error();
            match write_output(out, value) {
                Ok(()) => 0,
                Err(err) => {
                    set_last_error(err.message().to_string());
                    err.status()
                }
            }
        }
        Ok(Err(err)) => {
            set_last_error(err.message().to_string());
            err.status()
        }
        Err(_) => {
            let err = FfiError::internal("panic while executing FFI call");
            set_last_error(err.message().to_string());
            STATUS_INTERNAL
        }
    }
}

fn read_input(input: *const c_char) -> Result<String, FfiError> {
    if input.is_null() {
        return Err(FfiError::invalid_input("input pointer must not be null"));
    }

    // SAFETY: caller provides a NUL-terminated string.
    let c_str = unsafe { CStr::from_ptr(input) };
    let input = c_str
        .to_str()
        .map_err(|err| FfiError::invalid_input(format!("input must be valid UTF-8: {err}")))?;

    Ok(input.to_owned())
}

fn write_output(out: *mut *mut c_char, value: String) -> Result<(), FfiError> {
    if out.is_null() {
        return Err(FfiError::invalid_input("output pointer must not be null"));
    }

    // SAFETY: `out` was validated as non-null above.
    unsafe {
        *out = to_c_string(value).into_raw();
    }

    Ok(())
}
