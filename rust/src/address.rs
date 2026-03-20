use crate::error::{map_address_error, FfiError};
use serde::Serialize;
use std::convert::Infallible;
use zcash_address::{TryFromAddress, ZcashAddress};
use zcash_protocol::consensus::NetworkType;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
enum ParsedKind {
    Unknown,
    Transparent,
    Sapling,
    Unified,
    Tex,
}

struct KindMarker(ParsedKind);

impl TryFromAddress for KindMarker {
    type Error = Infallible;

    fn try_from_sprout(
        _net: NetworkType,
        _data: [u8; 64],
    ) -> Result<Self, zcash_address::ConversionError<Self::Error>> {
        Ok(Self(ParsedKind::Unknown))
    }

    fn try_from_sapling(
        _net: NetworkType,
        _data: [u8; 43],
    ) -> Result<Self, zcash_address::ConversionError<Self::Error>> {
        Ok(Self(ParsedKind::Sapling))
    }

    fn try_from_unified(
        _net: NetworkType,
        _data: zcash_address::unified::Address,
    ) -> Result<Self, zcash_address::ConversionError<Self::Error>> {
        Ok(Self(ParsedKind::Unified))
    }

    fn try_from_transparent_p2pkh(
        _net: NetworkType,
        _data: [u8; 20],
    ) -> Result<Self, zcash_address::ConversionError<Self::Error>> {
        Ok(Self(ParsedKind::Transparent))
    }

    fn try_from_transparent_p2sh(
        _net: NetworkType,
        _data: [u8; 20],
    ) -> Result<Self, zcash_address::ConversionError<Self::Error>> {
        Ok(Self(ParsedKind::Transparent))
    }

    fn try_from_tex(
        _net: NetworkType,
        _data: [u8; 20],
    ) -> Result<Self, zcash_address::ConversionError<Self::Error>> {
        Ok(Self(ParsedKind::Tex))
    }
}

#[derive(Serialize)]
struct NetworkPayload<'a> {
    network: &'a str,
}

#[derive(Serialize)]
struct KindPayload<'a> {
    kind: &'a str,
}

pub fn is_valid(input: &str) -> bool {
    input.parse::<ZcashAddress>().is_ok()
}

pub fn network(input: &str) -> Result<String, FfiError> {
    let address = parse_address(input)?;
    let (network, _) = address
        .convert::<(NetworkType, KindMarker)>()
        .map_err(|err| FfiError::internal(err.to_string()))?;

    serde_json::to_string(&NetworkPayload {
        network: network_name(network),
    })
    .map_err(|err| FfiError::internal(format!("failed to encode network payload: {err}")))
}

pub fn kind(input: &str) -> Result<String, FfiError> {
    let address = parse_address(input)?;
    let (_, kind) = address
        .convert::<(NetworkType, KindMarker)>()
        .map_err(|err| FfiError::internal(err.to_string()))?;

    serde_json::to_string(&KindPayload {
        kind: kind_name(kind.0),
    })
    .map_err(|err| FfiError::internal(format!("failed to encode kind payload: {err}")))
}

pub fn normalize(input: &str) -> Result<String, FfiError> {
    let address = parse_address(input)?;
    Ok(address.encode())
}

fn parse_address(input: &str) -> Result<ZcashAddress, FfiError> {
    input.parse::<ZcashAddress>().map_err(map_address_error)
}

fn network_name(network: NetworkType) -> &'static str {
    match network {
        NetworkType::Main => "mainnet",
        NetworkType::Test => "testnet",
        NetworkType::Regtest => "regtest",
    }
}

fn kind_name(kind: ParsedKind) -> &'static str {
    match kind {
        ParsedKind::Unknown => "unknown",
        ParsedKind::Transparent => "transparent",
        ParsedKind::Sapling => "sapling",
        ParsedKind::Unified => "unified",
        ParsedKind::Tex => "tex",
    }
}

#[cfg(test)]
mod tests {
    use super::{is_valid, kind, network, normalize};

    #[test]
    fn validates_and_classifies_addresses() {
        assert!(is_valid("t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs"));
        assert_eq!(
            network("t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs").unwrap(),
            "{\"network\":\"mainnet\"}"
        );
        assert_eq!(
            kind("u1qpatys4zruk99pg59gcscrt7y6akvl9vrhcfyhm9yxvxz7h87q6n8cgrzzpe9zru68uq39uhmlpp5uefxu0su5uqyqfe5zp3tycn0ecl").unwrap(),
            "{\"kind\":\"unified\"}"
        );
    }

    #[test]
    fn normalizes_trimmed_address() {
        assert_eq!(
            normalize(" t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs ").unwrap(),
            "t1Hsc1LR8yKnbbe3twRp88p6vFfC5t7DLbs"
        );
    }
}
