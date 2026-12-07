#!/usr/bin/env rust
//! Photonic VRE — Verification & Reasoning Engine
//! Gematria tokenization and semantic analysis for quantum computing

pub mod error;
pub mod gematria;
pub mod semantic;
pub mod tokenize;
pub mod cache;
pub mod qminsky;
pub mod secure_cache;
pub mod normalize;
pub mod proactive;
pub mod phase1;
pub mod normalize_ast;
pub mod phase3;
pub mod phase4;
pub use phase3::{proactive_tokenize_gated, GateContext, GateResult, SafetyClassifier, SafetyVerdict, Route, Confidence};

pub use error::{VreError, VreResult};
pub use gematria::{GematriaMap, GEMATRIA_MAP, MOD3_AXIS_NAMES};
pub use tokenize::{tokenize, tokenize_fallback, TokenizeResult, ReducedResult};
pub use semantic::{semantic_axis, SemanticAxis, AxisName};
pub use cache::{cache_key, cache_key_from_tokens};
pub use secure_cache::{blake2b_cache_key, blake2b_cache_key_from_text, legacy_cache_key};
pub use qminsky::{qminsky_params, qminsky_params_full, qminsky_params_full_struct, qminsky_params_from_tokens_full, QMinskyParams, splitmix64};
pub use normalize::normalize_input;
pub use proactive::{proactive_tokenize, ProactiveTokenization};

/// Main VRE interface for gematria operations
#[derive(Debug, Clone, Default)]
pub struct VREGematriaInterface {
    use_mcp: bool,
}

impl VREGematriaInterface {
    pub fn new(use_mcp: bool) -> Self {
        Self { use_mcp }
    }

    pub fn tokenize(&self, text: &str) -> crate::tokenize::TokenizeResult {
        crate::tokenize::tokenize(text)
    }

    pub fn semantic_axis(&self, text: &str) -> crate::semantic::SemanticAxis {
        crate::semantic::semantic_axis(text)
    }

    pub fn cache_key(&self, text: &str) -> String {
        crate::cache::cache_key(text, None)
    }

    pub fn blake2b_cache_key(&self, text: &str, secret: &[u8]) -> String {
        crate::secure_cache::blake2b_cache_key_from_text(text, secret)
    }

    pub fn normalize_input(&self, text: &str) -> String {
        crate::normalize::normalize_input(text)
    }

    pub fn qminsky_params(&self, text: &str, n_levels: usize) -> crate::qminsky::QMinskyParams {
        crate::qminsky::qminsky_params(text, n_levels)
    }

    pub fn qminsky_params_full(&self, text: &str, n_levels: usize) -> crate::qminsky::QMinskyParams {
        crate::qminsky::qminsky_params_full_struct(text, n_levels)
    }

    pub fn proactive_tokenize(&self, concept: &str) -> crate::proactive::ProactiveTokenization {
        crate::proactive::proactive_tokenize(concept)
    }
}

/// VRE trait for MCP integration (optional)
#[cfg(feature = "mcp")]
pub mod mcp {
    use super::*;
    use reqwest::Client;
    use serde::{Deserialize, Serialize};
    use std::collections::HashMap;

    #[derive(Debug, Serialize, Deserialize)]
    pub struct McpRequest {
        pub name: String,
        pub arguments: HashMap<String, serde_json::Value>,
    }

    #[derive(Debug, Deserialize)]
    pub struct McpResponse {
        pub ok: bool,
        pub result: Option<serde_json::Value>,
    }

    /// VRE MCP client for remote gematria operations
    pub struct VreMcpClient {
        client: Client,
        endpoint: String,
    }

    impl VreMcpClient {
        pub fn new(endpoint: String) -> Self {
            Self {
                client: Client::new(),
                endpoint,
            }
        }

        pub async fn tokenize(&self, text: &str) -> VreResult<TokenizeResult> {
            self.call_mcp("gematria_tokenize", serde_json::json!({"text": text})).await
        }

        pub async fn semantic_axis(&self, text: &str) -> VreResult<SemanticAxis> {
            self.call_mcp("gematria_semantic_axis", serde_json::json!({"text": text})).await
        }

        pub async fn cache_key(&self, text: &str, prefix_length: Option<usize>) -> VreResult<String> {
            let mut args = serde_json::json!({"text": text});
            if let Some(len) = prefix_length {
                args["prefix_length"] = serde_json::json!(len);
            }
            self.call_mcp("gematria_cache_key", args).await
        }

        async fn call_mcp<T: for<'de> Deserialize<'de>>(&self, tool: &str, arguments: serde_json::Value) -> VreResult<T> {
            let request = McpRequest {
                name: format!("mcp__reasoning__{}", tool),
                arguments: serde_json::from_value(arguments)?,
            };

            let response = self.client
                .post(&self.endpoint)
                .json(&request)
                .send()
                .await?
                .json::<McpResponse>()
                .await?;

            if !response.ok {
                return Err(VreError::McpError("MCP tool returned error".to_string()));
            }

            let result = response.result.ok_or(VreError::McpError("No result".to_string()))?;
            Ok(serde_json::from_value(result)?)
        }
    }
}

pub use phase1::{
    ASTNode, LiteralValue, NodeType, ConnectiveType, QuantifierType,
    Environment, Evaluator, EvalError,
    Parser, negate, simplify, to_nnf, equal,
    Substitution, alpha_equiv, free_vars, substitute, rename, beta_reduce,
};

pub use normalize_ast::{
    canonicalize, push_negations_inward, flatten_associative,
    sort_commutative, alpha_normalize, equivalent,
    semantic_cache_key, commutative_equiv, demorgan_equiv,
    associative_equiv, alpha_equiv_equiv,
};