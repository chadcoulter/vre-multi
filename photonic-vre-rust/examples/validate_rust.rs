#!/usr/bin/env rust
//! VRE Test Suite - Rust Validator
//! Validates photonic-vre Rust crate against test vectors.

use photonic_vre::VREGematriaInterface;
use serde::{Deserialize};
use std::collections::HashMap;
use std::fs;
use std::path::Path;

#[derive(Debug, Deserialize)]
struct TestVectors {
    test_vectors: Vec<TestCase>,
    qminsky_params_tests: Vec<QMinskyTestCase>,
}

#[derive(Debug, Deserialize)]
struct TestCase {
    name: String,
    input: String,
    expected: ExpectedOutput,
}

#[derive(Debug, Deserialize)]
struct ExpectedOutput {
    tokens: Vec<u32>,
    count: usize,
    #[serde(default)]
    reduced_mod5: Vec<u8>,
    mod3: Vec<u8>,
    dominant_axis: u8,
    dominant_axis_name: String,
    counts: HashMap<String, usize>,
    cache_key: String,
}

#[derive(Debug, Deserialize)]
struct QMinskyTestCase {
    name: String,
    input: String,
    n_levels: usize,
    expected: QMinskyExpected,
}

#[derive(Debug, Deserialize)]
struct QMinskyExpected {
    k: u32,
    m: u32,
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    // Find test_vectors.json relative to the example
    let manifest_dir = Path::new(env!("CARGO_MANIFEST_DIR"));
    let test_data_path = std::env::var_os("VRE_TEST_VECTORS").map(std::path::PathBuf::from).unwrap_or_else(|| manifest_dir.join("../vre-test-suite/test_vectors.json"));
    let json_content = fs::read_to_string(&test_data_path)?;
    let test_data: TestVectors = serde_json::from_str(&json_content)?;
    
    let vre = VREGematriaInterface::new(false);
    
    println!("{}", "=".repeat(60));
    println!("VRE Test Suite - Rust Validator");
    println!("{}", "=".repeat(60));
    
    let mut all_passed = true;
    let mut total_tests = 0;
    let mut passed_tests = 0;
    
    // Test basic tokenization and semantic axis
    for tc in &test_data.test_vectors {
        total_tests += 4;
        println!("\nTesting: {}", tc.name);
        
        // Tokenize
        let result = vre.tokenize(&tc.input);
        let mut errors = Vec::new();
        
        if result.tokens != tc.expected.tokens {
            errors.push(format!("tokens mismatch: got {:?}, expected {:?}", result.tokens, tc.expected.tokens));
        }
        if result.count != tc.expected.count {
            errors.push(format!("count mismatch: got {}, expected {}", result.count, tc.expected.count));
        }
        if result.reduced != tc.expected.reduced_mod5 {
            errors.push(format!("reduced mismatch: got {:?}, expected {:?}", result.reduced, tc.expected.reduced_mod5));
        }
        
        if errors.is_empty() {
            println!("  ✅ tokenize");
            passed_tests += 1;
        } else {
            println!("  ❌ tokenize: {}", errors.join("; "));
            all_passed = false;
        }
        
        // Semantic axis
        let axis = vre.semantic_axis(&tc.input);
        let mut errors = Vec::new();
        
        if axis.dominant_axis != tc.expected.dominant_axis {
            errors.push(format!("dominant_axis mismatch: got {}, expected {}", axis.dominant_axis, tc.expected.dominant_axis));
        }
        if axis.dominant_axis_name != tc.expected.dominant_axis_name {
            errors.push(format!("dominant_axis_name mismatch: got {}, expected {}", axis.dominant_axis_name, tc.expected.dominant_axis_name));
        }
        if axis.mod3_tokens != tc.expected.mod3 {
            errors.push(format!("mod3_tokens mismatch: got {:?}, expected {:?}", axis.mod3_tokens, tc.expected.mod3));
        }
        // Compare counts for each axis (0, 1, 2) - JSON has all three keys, Rust only has non-zero
        for axis_key in ["0", "1", "2"] {
            let expected_count = *tc.expected.counts.get(axis_key).unwrap_or(&0);
            let actual_count = *axis.bucket_counts.get(&axis_key.parse::<u8>().unwrap()).unwrap_or(&0);
            if expected_count != actual_count {
                errors.push(format!("bucket_counts[{}] mismatch: got {}, expected {}", axis_key, actual_count, expected_count));
            }
        }
        
        if errors.is_empty() {
            println!("  ✅ semantic_axis");
            passed_tests += 1;
        } else {
            println!("  ❌ semantic_axis: {}", errors.join("; "));
            all_passed = false;
        }
        
        // Cache key
        let cache = vre.cache_key(&tc.input);
        if cache == tc.expected.cache_key {
            println!("  ✅ cache_key");
            passed_tests += 1;
        } else {
            println!("  ❌ cache_key: got '{}', expected '{}'", cache, tc.expected.cache_key);
            all_passed = false;
        }
        
        // Proactive tokenize
        let proactive = vre.proactive_tokenize(&tc.input);
        let mut errors = Vec::new();
        
        if proactive.concept != tc.input {
            errors.push(format!("concept mismatch: got '{}', expected '{}'", proactive.concept, tc.input));
        }
        if proactive.provenance != "FALLBACK" {
            errors.push(format!("provenance mismatch: got '{}', expected 'FALLBACK'", proactive.provenance));
        }
        if proactive.semantic_axis.dominant_axis != tc.expected.dominant_axis {
            errors.push("semantic axis mismatch in proactive".to_string());
        }
        if proactive.cache_key != tc.expected.cache_key {
            errors.push(format!("cache_key mismatch in proactive: got '{}', expected '{}'", proactive.cache_key, tc.expected.cache_key));
        }
        
        if errors.is_empty() {
            println!("  ✅ proactive");
            passed_tests += 1;
        } else {
            println!("  ❌ proactive: {}", errors.join("; "));
            all_passed = false;
        }
    }
    
    // Test Q-Minsky params
    for tc in &test_data.qminsky_params_tests {
        total_tests += 1;
        println!("\nTesting Q-Minsky: {}", tc.name);
        
        let params = vre.qminsky_params(&tc.input, tc.n_levels);
        let mut errors = Vec::new();
        
        if params.k != tc.expected.k {
            errors.push(format!("k mismatch: got {}, expected {}", params.k, tc.expected.k));
        }
        if params.m != tc.expected.m {
            errors.push(format!("m mismatch: got {}, expected {}", params.m, tc.expected.m));
        }
        
        if errors.is_empty() {
            println!("  ✅ qminsky_params");
            passed_tests += 1;
        } else {
            println!("  ❌ qminsky_params: {}", errors.join("; "));
            all_passed = false;
        }
    }
    
    println!("\n{}", "=".repeat(60));
    println!("Results: {}/{} tests passed", passed_tests, total_tests);
    println!("{}", "=".repeat(60));
    
    if all_passed {
        Ok(())
    } else {
        std::process::exit(1);
    }
}