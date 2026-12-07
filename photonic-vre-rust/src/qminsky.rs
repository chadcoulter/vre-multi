use crate::tokenize::tokenize;
use serde::{Deserialize, Serialize};

/// Q-Minsky register parameters derived from gematria tokens
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QMinskyParams {
    pub text: String,
    pub n_levels: usize,
    pub k: u32,  // cinc increment (tokens[0] % n_levels)
    pub m: u32,  // prep state (tokens[1] % n_levels)
    pub first_tokens: Vec<u32>,
}

/// Derive Q-Minsky register parameters from gematria tokens
/// k = tokens[0] % n_levels (cinc increment)
/// m = tokens[1] % n_levels (prep state)
pub fn qminsky_params(text: &str, n_levels: usize) -> QMinskyParams {
    let result = tokenize(text);
    let raw = result.tokens;

    let k = raw.get(0).copied().unwrap_or(0) % n_levels as u32;
    let m = raw.get(1).copied().unwrap_or(1) % n_levels as u32;

    QMinskyParams {
        text: text.to_string(),
        n_levels,
        k,
        m,
        first_tokens: raw.into_iter().take(5).collect(),
    }
}

/// Derive Q-Minsky params from pre-computed tokens
pub fn qminsky_params_from_tokens(tokens: &[u32], n_levels: usize) -> QMinskyParams {
    let k = tokens.get(0).copied().unwrap_or(0) % n_levels as u32;
    let m = tokens.get(1).copied().unwrap_or(1) % n_levels as u32;

    QMinskyParams {
        text: "from_tokens".to_string(),
        n_levels,
        k,
        m,
        first_tokens: tokens.iter().take(5).copied().collect(),
    }
}

/// Q-Minsky register operations (for integration with qminsky crate)
pub mod ops {
    use super::*;

    /// Increment register (mod n_levels)
    pub fn inc(registers: &mut [u32], reg: usize, n_levels: usize) {
        if reg < registers.len() {
            registers[reg] = (registers[reg] + 1) % n_levels as u32;
        }
    }

    /// Decrement register toward target_zero (DEC-JZ)
    pub fn dec_branch(registers: &mut [u32], reg: usize, n_levels: usize, target_zero: u32) -> bool {
        if reg >= registers.len() {
            return false;
        }
        while registers[reg] != target_zero {
            registers[reg] = (registers[reg] + n_levels as u32 - 1) % n_levels as u32;
            // In real implementation, would check cos² gate probability here
        }
        true
    }

    /// Cos² phase gate
    pub fn cos2_gate(phase_a: f64, phase_b: f64, decoherence: f64) -> f64 {
        let ideal = ((phase_a - phase_b) / 2.0).cos().powi(2);
        decoherence * ideal + (1.0 - decoherence) * 0.5
    }
}