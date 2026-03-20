use once_cell::sync::Lazy;
use std::ffi::CString;
use std::fmt::{Display, Formatter};
use std::os::raw::c_char;
use std::sync::Mutex;
use zcash_address::ParseError;
use zip321::Zip321Error;

pub const STATUS_OK: i32 = 0;
pub const STATUS_INVALID_INPUT: i32 = 1;
pub const STATUS_PARSE_FAILURE: i32 = 2;
pub const STATUS_UNSUPPORTED: i32 = 3;
pub const STATUS_INTERNAL: i32 = 4;

static LAST_ERROR: Lazy<Mutex<String>> = Lazy::new(|| Mutex::new(String::new()));

#[derive(Debug, Clone)]
pub struct FfiError {
    status: i32,
    message: String,
}

impl FfiError {
    pub fn invalid_input(message: impl Into<String>) -> Self {
        Self {
            status: STATUS_INVALID_INPUT,
            message: message.into(),
        }
    }

    pub fn parse(message: impl Into<String>) -> Self {
        Self {
            status: STATUS_PARSE_FAILURE,
            message: message.into(),
        }
    }

    pub fn unsupported(message: impl Into<String>) -> Self {
        Self {
            status: STATUS_UNSUPPORTED,
            message: message.into(),
        }
    }

    pub fn internal(message: impl Into<String>) -> Self {
        Self {
            status: STATUS_INTERNAL,
            message: message.into(),
        }
    }

    pub fn status(&self) -> i32 {
        self.status
    }

    pub fn message(&self) -> &str {
        &self.message
    }
}

impl Display for FfiError {
    fn fmt(&self, f: &mut Formatter<'_>) -> std::fmt::Result {
        write!(f, "{}", self.message)
    }
}

impl std::error::Error for FfiError {}

pub fn clear_last_error() {
    set_last_error("");
}

pub fn set_last_error(message: impl Into<String>) {
    if let Ok(mut last_error) = LAST_ERROR.lock() {
        *last_error = message.into();
    }
}

pub fn last_error_message() -> *mut c_char {
    let message = LAST_ERROR
        .lock()
        .map(|msg| msg.clone())
        .unwrap_or_else(|_| "failed to acquire last error lock".to_string());

    to_c_string(message).into_raw()
}

pub fn map_address_error(err: ParseError) -> FfiError {
    match err {
        ParseError::InvalidEncoding | ParseError::NotZcash | ParseError::Unified(_) => {
            FfiError::parse(err.to_string())
        }
    }
}

pub fn map_zip321_error(err: Zip321Error) -> FfiError {
    match err {
        Zip321Error::TooManyPayments(_) | Zip321Error::TransparentMemo(_) => {
            FfiError::unsupported(err.to_string())
        }
        Zip321Error::RecipientMissing(_)
        | Zip321Error::DuplicateParameter(_, _)
        | Zip321Error::ParseError(_)
        | Zip321Error::InvalidBase64(_)
        | Zip321Error::MemoBytesError(_) => FfiError::parse(err.to_string()),
    }
}

pub fn to_c_string(value: impl Into<String>) -> CString {
    let sanitized = value.into().replace('\0', "");
    CString::new(sanitized).expect("sanitized string must not contain interior NUL bytes")
}
