use crate::error::{map_address_error, map_zip321_error, FfiError};
use percent_encoding::{utf8_percent_encode, AsciiSet, CONTROLS};
use serde::{Deserialize, Serialize};
use std::collections::BTreeMap;
use std::convert::TryFrom;
use std::str::FromStr;
use zcash_address::ZcashAddress;
use zcash_protocol::memo::Memo;
use zcash_protocol::memo::MemoBytes;
use zcash_protocol::value::{Zatoshis, COIN};
use zip321::{memo_to_base64, Payment, TransactionRequest};

const QCHAR_ENCODE: &AsciiSet = &CONTROLS
    .add(b' ')
    .add(b'"')
    .add(b'#')
    .add(b'%')
    .add(b'&')
    .add(b'/')
    .add(b'<')
    .add(b'=')
    .add(b'>')
    .add(b'?')
    .add(b'[')
    .add(b'\\')
    .add(b']')
    .add(b'^')
    .add(b'`')
    .add(b'{')
    .add(b'|')
    .add(b'}');

#[derive(Debug, Serialize, Deserialize, Clone, PartialEq, Eq)]
pub struct PaymentRequestPayload {
    pub address: String,
    #[serde(rename = "amount_zatoshis")]
    pub amount_zatoshis: Option<i64>,
    pub memo: Option<String>,
    pub label: Option<String>,
    pub message: Option<String>,
    #[serde(rename = "other_params")]
    pub other_params: Option<BTreeMap<String, String>>,
}

pub fn parse_uri(uri: &str) -> Result<String, FfiError> {
    if uri.trim().is_empty() {
        return Err(FfiError::invalid_input("ZIP-321 URI must not be empty"));
    }

    let request = TransactionRequest::from_uri(uri).map_err(map_zip321_error)?;
    if request.payments().is_empty() {
        return Err(FfiError::unsupported(
            "empty ZIP-321 requests are unsupported by this Go API",
        ));
    }
    if request.payments().len() != 1 {
        return Err(FfiError::unsupported(
            "multi-payment ZIP-321 requests are unsupported by this Go API",
        ));
    }

    let payment = request.payments().values().next().unwrap();
    let amount_zatoshis = if uri_has_param(uri, "amount") {
        Some(
            i64::try_from(u64::from(payment.amount()))
                .map_err(|_| FfiError::internal("amount did not fit into i64"))?,
        )
    } else {
        None
    };

    let memo = payment.memo().map(memo_to_string).transpose()?;

    let other_params = if payment.other_params().is_empty() {
        None
    } else {
        Some(payment.other_params().iter().cloned().collect())
    };

    serde_json::to_string(&PaymentRequestPayload {
        address: payment.recipient_address().encode(),
        amount_zatoshis,
        memo,
        label: payment.label().cloned(),
        message: payment.message().cloned(),
        other_params,
    })
    .map_err(|err| FfiError::internal(format!("failed to encode ZIP-321 payload: {err}")))
}

pub fn render_from_json(json_spec: &str) -> Result<String, FfiError> {
    if json_spec.trim().is_empty() {
        return Err(FfiError::invalid_input(
            "ZIP-321 JSON payload must not be empty",
        ));
    }

    let payload: PaymentRequestPayload = serde_json::from_str(json_spec)
        .map_err(|err| FfiError::invalid_input(format!("invalid ZIP-321 JSON payload: {err}")))?;

    if payload.address.trim().is_empty() {
        return Err(FfiError::invalid_input(
            "ZIP-321 payment request must include an address",
        ));
    }

    let address =
        ZcashAddress::try_from_encoded(payload.address.trim()).map_err(map_address_error)?;

    let amount = payload
        .amount_zatoshis
        .map(Zatoshis::from_nonnegative_i64)
        .transpose()
        .map_err(|err| FfiError::parse(format!("invalid amount: {err}")))?;

    let memo = payload
        .memo
        .as_deref()
        .map(Memo::from_str)
        .transpose()
        .map_err(|err| FfiError::parse(format!("invalid memo: {err}")))?
        .map(|memo| memo.encode());

    let label = payload.label;
    let message = payload.message;
    let other_params = payload.other_params.unwrap_or_default();

    Payment::new(
        address.clone(),
        amount.unwrap_or(Zatoshis::ZERO),
        memo.clone(),
        label.clone(),
        message.clone(),
        other_params.clone().into_iter().collect(),
    )
    .ok_or_else(|| {
        FfiError::unsupported("ZIP-321 payment is invalid for the supplied address or memo")
    })?;

    let rendered = render_single_payment(
        &address,
        amount,
        memo.as_ref(),
        label.as_deref(),
        message.as_deref(),
        &other_params,
    );

    let request = TransactionRequest::from_uri(&rendered).map_err(map_zip321_error)?;
    if request.payments().len() != 1 {
        return Err(FfiError::internal(
            "rendered ZIP-321 URI did not round-trip as a single payment",
        ));
    }

    Ok(rendered)
}

fn memo_to_string(memo: &zcash_protocol::memo::MemoBytes) -> Result<String, FfiError> {
    match Memo::try_from(memo.clone())
        .map_err(|err| FfiError::parse(format!("failed to decode memo bytes: {err}")))?
    {
        Memo::Empty => Ok(String::new()),
        Memo::Text(text) => Ok(String::from(text)),
        Memo::Future(_) | Memo::Arbitrary(_) => Err(FfiError::unsupported(
            "only text memos are supported by this Go API",
        )),
    }
}

fn render_single_payment(
    address: &ZcashAddress,
    amount: Option<Zatoshis>,
    memo: Option<&MemoBytes>,
    label: Option<&str>,
    message: Option<&str>,
    other_params: &BTreeMap<String, String>,
) -> String {
    let mut query_params = Vec::new();

    if let Some(amount) = amount {
        query_params.push(format!("amount={}", amount_to_string(amount)));
    }

    if let Some(memo) = memo {
        query_params.push(format!("memo={}", memo_to_base64(memo)));
    }

    if let Some(label) = label {
        query_params.push(render_string_param("label", label));
    }

    if let Some(message) = message {
        query_params.push(render_string_param("message", message));
    }

    for (name, value) in other_params {
        query_params.push(render_string_param(name, value));
    }

    if query_params.is_empty() {
        format!("zcash:{}", address.encode())
    } else {
        format!("zcash:{}?{}", address.encode(), query_params.join("&"))
    }
}

fn render_string_param(name: &str, value: &str) -> String {
    format!("{}={}", name, utf8_percent_encode(value, QCHAR_ENCODE))
}

fn amount_to_string(amount: Zatoshis) -> String {
    let coins = u64::from(amount) / COIN;
    let zatoshis = u64::from(amount) % COIN;
    if zatoshis == 0 {
        format!("{coins}")
    } else {
        format!("{coins}.{zatoshis:0>8}")
            .trim_end_matches('0')
            .to_string()
    }
}

fn uri_has_param(uri: &str, name: &str) -> bool {
    uri.split_once('?')
        .map(|(_, query)| {
            query.split('&').any(|entry| {
                entry
                    .split_once('=')
                    .map(|(key, _)| key == name)
                    .unwrap_or(false)
            })
        })
        .unwrap_or(false)
}

#[cfg(test)]
mod tests {
    use super::{parse_uri, render_from_json, PaymentRequestPayload};
    use std::collections::BTreeMap;

    #[test]
    fn parses_single_payment_uri() {
        let json = parse_uri("zcash:ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k?amount=3768769.02796286&message=").unwrap();
        let payload: PaymentRequestPayload = serde_json::from_str(&json).unwrap();
        assert_eq!(payload.amount_zatoshis, Some(376876902796286));
        assert_eq!(payload.message.as_deref(), Some(""));
    }

    #[test]
    fn renders_single_payment_uri() {
        let payload = PaymentRequestPayload {
            address: "ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k".to_string(),
            amount_zatoshis: Some(125000000),
            memo: None,
            label: Some("coffee".to_string()),
            message: Some("hello".to_string()),
            other_params: Some(BTreeMap::new()),
        };

        let uri = render_from_json(&serde_json::to_string(&payload).unwrap()).unwrap();
        assert_eq!(
            uri,
            "zcash:ztestsapling1n65uaftvs2g7075q2x2a04shfk066u3lldzxsrprfrqtzxnhc9ps73v4lhx4l9yfxj46sl0q90k?amount=1.25&label=coffee&message=hello"
        );
    }
}
