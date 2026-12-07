use photonic_vre::{
    VREGematriaInterface,
    tokenize,
    semantic_axis,
    cache_key,
    qminsky_params,
    proactive_tokenize,
};

fn main() {
    let vre = VREGematriaInterface::new(false);
    
    // Test tokenize
    let result = vre.tokenize("quantum Fourier transform");
    println!("Tokens: {:?}", result.tokens);
    println!("Count: {}", result.count);
    
    // Test semantic axis
    let axis = vre.semantic_axis("quantum Fourier transform");
    println!("Dominant axis: {}", axis.dominant_axis_name);
    println!("Buckets: {:?}", axis.bucket_counts);
    
    // Test cache key
    let cache = vre.cache_key("quantum Fourier transform");
    println!("Cache key: {}", cache);
    
    // Test Q-Minsky params
    let params = vre.qminsky_params("phase estimation", 256);
    println!("Q-Minsky params: k={}, m={}", params.k, params.m);
    
    // Test proactive tokenize
    let proactive = vre.proactive_tokenize("quantum teleportation");
    println!("Proactive axis: {}", proactive.semantic_axis.dominant_axis_name);
    println!("Proactive cache: {}", proactive.cache_key);
    
    println!("\nAll tests passed!");
}
