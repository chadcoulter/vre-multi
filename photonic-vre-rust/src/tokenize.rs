use crate::gematria::{GEMATRIA_MAP, GEMATRIA_HASH, GematriaMap};
use serde::{Deserialize, Serialize};

/// Result of tokenization with raw tokens and reduced (mod-5) buckets
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TokenizeResult {
    pub tokens: Vec<u32>,
    pub reduced: Vec<u8>, // mod-5 buckets
    pub count: usize,
}

/// Result of tokenization with just reduced buckets (mod-5)
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ReducedResult {
    pub reduced: Vec<u8>,
    pub count: usize,
}

/// Tokenize text using English gematria mapping
/// Returns raw tokens and reduced (mod-5) buckets
pub fn tokenize(text: &str) -> TokenizeResult {
    tokenize_with_map(text, &GEMATRIA_MAP)
}

/// Tokenize with a custom gematria map
pub fn tokenize_with_map<M: crate::gematria::GematriaMap>(text: &str, map: &M) -> TokenizeResult {
    let mut tokens = Vec::with_capacity(text.len());
    let mut reduced = Vec::with_capacity(text.len());

    for ch in text.chars() {
        let val = map.get(ch);
        tokens.push(val);
        reduced.push((val % 5) as u8); // base-6 mod-5 buckets
    }

    TokenizeResult {
        count: tokens.len(),
        tokens,
        reduced,
    }
}

/// Quick standalone fallback tokenization (no caching)
pub fn tokenize_fallback(text: &str) -> Vec<u32> {
    text.chars()
        .map(|ch| GEMATRIA_HASH.get(&ch.to_ascii_lowercase()).copied().unwrap_or(0))
        .collect()
}

/// Reduced-only tokenization (mod-5 buckets only)
pub fn tokenize_reduced(text: &str) -> ReducedResult {
    let result = tokenize(text);
    ReducedResult {
        reduced: result.reduced,
        count: result.count,
    }
}