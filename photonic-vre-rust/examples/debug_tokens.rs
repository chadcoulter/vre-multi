use photonic_vre::{tokenize, semantic_axis};

fn main() {
    let tests = vec![
        "quantum Fourier transform",
        "phase estimation",
        "quantum teleportation",
    ];
    
    for input in tests {
        println!("\n=== {} ===", input);
        let result = tokenize(input);
        println!("tokens: {:?}", result.tokens);
        println!("reduced: {:?}", result.reduced);
        println!("count: {}", result.count);
        
        let axis = semantic_axis(input);
        println!("mod3: {:?}", axis.mod3_tokens);
        println!("dominant_axis: {} ({})", axis.dominant_axis, axis.dominant_axis_name);
        println!("counts: {:?}", axis.bucket_counts);
    }
}