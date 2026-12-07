use photonic_vre::{tokenize, semantic_axis, cache_key};
use serde_json;
use std::fs;
use std::path::Path;

fn main() {
    let test_data_path = Path::new(env!("CARGO_MANIFEST_DIR")).join("../vre-test-suite/test_vectors.json");
    let json_content = fs::read_to_string(&test_data_path).unwrap();
    let test_data: serde_json::Value = serde_json::from_str(&json_content).unwrap();
    
    println!("RUST IMPLEMENTATION OUTPUT");
    println!("{}", "=".repeat(60));
    
    for tc in test_data["test_vectors"].as_array().unwrap() {
        let input = tc["input"].as_str().unwrap();
        let name = tc["name"].as_str().unwrap();
        
        let result = tokenize(input);
        let axis = semantic_axis(input);
        let cache = cache_key(input, None);
        
        println!("\n--- {}: \"{}\" ---", name, input);
        println!("  tokens: {:?}", result.tokens);
        println!("  reduced: {:?}", result.reduced);
        println!("  mod3: {:?}", axis.mod3_tokens);
        println!("  dominant: {} ({})", axis.dominant_axis, axis.dominant_axis_name);
        println!("  counts: {:?}", axis.bucket_counts);
        println!("  cache: {}", cache);
    }
}
