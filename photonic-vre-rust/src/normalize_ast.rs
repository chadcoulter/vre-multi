// Phase 2: Semantic Equivalence - Canonicalization for Rust VRE

use std::collections::HashMap;
use crate::phase1::{
    ASTNode, LiteralValue, ConnectiveType,
};

/// Canonicalize applies all canonicalization rules to produce a canonical form
pub fn canonicalize(node: &ASTNode) -> ASTNode {
    // 1. Push negations inward (to NNF) if needed
    let mut node = push_negations_inward(node);

    // 2. Flatten nested associative connectives (AND/OR)
    node = flatten_associative(&node);

    // 3. Sort commutative connectives (AND/OR) for deterministic ordering
    node = sort_commutative(&node);

    // 4. Apply alpha-equivalence normalization (rename bound vars)
    node = alpha_normalize(&node);

    // 5. Simplify
    node = crate::phase1::simplify(&node);

    node
}

/// Push negations inward (to NNF) without adding negations
pub fn push_negations_inward(node: &ASTNode) -> ASTNode {
    match node {
        ASTNode::Connective { op: ConnectiveType::Not, right, .. } => {
            // This is a negation - apply De Morgan
            crate::phase1::negate(node)
        }
        ASTNode::Connective { op, left, right } => {
            // Recursively process children
            let new_left = left.as_ref().map(|l| Box::new(push_negations_inward(l)));
            let new_right = right.as_ref().map(|r| Box::new(push_negations_inward(r)));
            ASTNode::Connective { op: op.clone(), left: new_left, right: new_right }
        }
        ASTNode::Quantifier { quant_type, var, body } => {
            ASTNode::Quantifier {
                quant_type: quant_type.clone(),
                var: var.clone(),
                body: Box::new(push_negations_inward(body)),
            }
        }
        ASTNode::Conditional { condition, then_branch, else_branch } => {
            ASTNode::Conditional {
                condition: Box::new(push_negations_inward(condition)),
                then_branch: Box::new(push_negations_inward(then_branch)),
                else_branch: Box::new(push_negations_inward(else_branch)),
            }
        }
        ASTNode::Proposition { name, args } | ASTNode::Function { name, args } => {
            let new_args = args.iter().map(push_negations_inward).collect();
            if matches!(node, ASTNode::Proposition { .. }) {
                ASTNode::Proposition { name: name.clone(), args: new_args }
            } else {
                ASTNode::Function { name: name.clone(), args: new_args }
            }
        }
        _ => node.clone(),
    }
}

/// Flatten nested AND/OR connectives: (A ∧ B) ∧ C → A ∧ B ∧ C
pub fn flatten_associative(node: &ASTNode) -> ASTNode {
    match node {
        ASTNode::Connective { op, left, right } if *op == ConnectiveType::And || *op == ConnectiveType::Or => {
            let operands = collect_operands(node, op);
            // Recursively flatten each operand
            let flattened: Vec<ASTNode> = operands.iter().map(flatten_associative).collect();
            // Rebuild as right-associative tree
            build_tree(flattened, op)
        }
        ASTNode::Connective { op, left, right } => {
            let new_left = left.as_ref().map(|l| Box::new(flatten_associative(l)));
            let new_right = right.as_ref().map(|r| Box::new(flatten_associative(r)));
            ASTNode::Connective { op: op.clone(), left: new_left, right: new_right }
        }
        ASTNode::Quantifier { quant_type, var, body } => {
            ASTNode::Quantifier {
                quant_type: quant_type.clone(),
                var: var.clone(),
                body: Box::new(flatten_associative(body)),
            }
        }
        ASTNode::Conditional { condition, then_branch, else_branch } => {
            ASTNode::Conditional {
                condition: Box::new(flatten_associative(condition)),
                then_branch: Box::new(flatten_associative(then_branch)),
                else_branch: Box::new(flatten_associative(else_branch)),
            }
        }
        ASTNode::Proposition { name, args } | ASTNode::Function { name, args } => {
            let new_args = args.iter().map(flatten_associative).collect();
            if matches!(node, ASTNode::Proposition { .. }) {
                ASTNode::Proposition { name: name.clone(), args: new_args }
            } else {
                ASTNode::Function { name: name.clone(), args: new_args }
            }
        }
        _ => node.clone(),
    }
}

/// Collect all operands of the same connective type recursively
fn collect_operands(node: &ASTNode, target_op: &ConnectiveType) -> Vec<ASTNode> {
    let mut result = Vec::new();
    match node {
        ASTNode::Connective { op, left, right } if op == target_op => {
            if let Some(l) = left { result.extend(collect_operands(l, target_op)); }
            if let Some(r) = right { result.extend(collect_operands(r, target_op)); }
        }
        _ => result.push(node.clone()),
    }
    result
}

/// Build a right-associative tree from operands
fn build_tree(mut operands: Vec<ASTNode>, op: &ConnectiveType) -> ASTNode {
    if operands.is_empty() {
        return ASTNode::Literal { value: LiteralValue::Bool(true) }; // Identity for AND
    }
    if operands.len() == 1 {
        return operands.pop().unwrap();
    }
    // Right-associative: A ∧ (B ∧ C)
    let first = operands.remove(0);
    ASTNode::Connective {
        op: op.clone(),
        left: Some(Box::new(first)),
        right: Some(Box::new(build_tree(operands, op))),
    }
}

/// Sort operands of commutative connectives (AND, OR) for canonical ordering
pub fn sort_commutative(node: &ASTNode) -> ASTNode {
    match node {
        ASTNode::Connective { op, left, right } if *op == ConnectiveType::And || *op == ConnectiveType::Or => {
            let mut operands = collect_operands(node, op);
            // Sort by string representation for deterministic order
            operands.sort_by(|a, b| a.to_string().cmp(&b.to_string()));
            build_tree(operands, op)
        }
        ASTNode::Connective { op, left, right } => {
            let new_left = left.as_ref().map(|l| Box::new(sort_commutative(l)));
            let new_right = right.as_ref().map(|r| Box::new(sort_commutative(r)));
            ASTNode::Connective { op: op.clone(), left: new_left, right: new_right }
        }
        ASTNode::Quantifier { quant_type, var, body } => {
            ASTNode::Quantifier {
                quant_type: quant_type.clone(),
                var: var.clone(),
                body: Box::new(sort_commutative(body)),
            }
        }
        ASTNode::Conditional { condition, then_branch, else_branch } => {
            ASTNode::Conditional {
                condition: Box::new(sort_commutative(condition)),
                then_branch: Box::new(sort_commutative(then_branch)),
                else_branch: Box::new(sort_commutative(else_branch)),
            }
        }
        ASTNode::Proposition { name, args } | ASTNode::Function { name, args } => {
            let new_args = args.iter().map(sort_commutative).collect();
            if matches!(node, ASTNode::Proposition { .. }) {
                ASTNode::Proposition { name: name.clone(), args: new_args }
            } else {
                ASTNode::Function { name: name.clone(), args: new_args }
            }
        }
        _ => node.clone(),
    }
}

/// AlphaNormalize renames bound variables to canonical names (v0, v1, v2...)
pub fn alpha_normalize(node: &ASTNode) -> ASTNode {
    let mut normalizer = AlphaNormalizer::new();
    normalizer.normalize(node)
}

struct AlphaNormalizer {
    var_counter: usize,
    var_map: HashMap<String, String>,
}

impl AlphaNormalizer {
    fn new() -> Self {
        Self { var_counter: 0, var_map: HashMap::new() }
    }

    fn normalize(&mut self, node: &ASTNode) -> ASTNode {
        match node {
            ASTNode::Variable { name } => {
                if let Some(canonical) = self.var_map.get(name) {
                    ASTNode::Variable { name: canonical.clone() }
                } else {
                    node.clone()
                }
            }
            ASTNode::Proposition { name, args } => {
                let new_args = args.iter().map(|a| self.normalize(a)).collect();
                ASTNode::Proposition { name: name.clone(), args: new_args }
            }
            ASTNode::Function { name, args } => {
                let new_args = args.iter().map(|a| self.normalize(a)).collect();
                ASTNode::Function { name: name.clone(), args: new_args }
            }
            ASTNode::Connective { op, left, right } => {
                ASTNode::Connective {
                    op: op.clone(),
                    left: left.as_ref().map(|l| Box::new(self.normalize(l))),
                    right: right.as_ref().map(|r| Box::new(self.normalize(r))),
                }
            }
            ASTNode::Quantifier { quant_type, var, body } => {
                // Assign canonical name to bound variable
                let canonical = format!("v{}", self.var_counter);
                self.var_counter += 1;
                let old_map = self.var_map.clone();
                self.var_map.insert(var.clone(), canonical.clone());

                let new_body = self.normalize(body);
                self.var_map = old_map;
                ASTNode::Quantifier {
                    quant_type: quant_type.clone(),
                    var: canonical,
                    body: Box::new(new_body),
                }
            }
            ASTNode::Conditional { condition, then_branch, else_branch } => {
                ASTNode::Conditional {
                    condition: Box::new(self.normalize(condition)),
                    then_branch: Box::new(self.normalize(then_branch)),
                    else_branch: Box::new(self.normalize(else_branch)),
                }
            }
            ASTNode::Proposition { name, args } | ASTNode::Function { name, args } => {
                let new_args = args.iter().map(|a| self.normalize(a)).collect();
                if matches!(node, ASTNode::Proposition { .. }) {
                    ASTNode::Proposition { name: name.clone(), args: new_args }
                } else {
                    ASTNode::Function { name: name.clone(), args: new_args }
                }
            }
            _ => node.clone(),
        }
    }
}

/// Equivalent checks if two AST nodes are semantically equivalent
pub fn equivalent(a: &ASTNode, b: &ASTNode) -> bool {
    canonicalize(a).to_string() == canonicalize(b).to_string()
}

/// SemanticCacheKey generates a semantic cache key from an AST node
/// Uses HMAC-BLAKE2b (imported from secure_cache)
pub fn semantic_cache_key(node: &ASTNode, secret: &[u8]) -> String {
    use crate::secure_cache::blake2b_cache_key_from_text;
    let canonical = canonicalize(node);
    blake2b_cache_key_from_text(&canonical.to_string(), secret)
}

/// Convenience functions for common equivalences
pub fn commutative_equiv(a: &ASTNode, b: &ASTNode) -> bool {
    equivalent(a, b)
}

pub fn demorgan_equiv(a: &ASTNode, b: &ASTNode) -> bool {
    equivalent(a, b)
}

pub fn associative_equiv(a: &ASTNode, b: &ASTNode) -> bool {
    equivalent(a, b)
}

pub fn alpha_equiv_equiv(a: &ASTNode, b: &ASTNode) -> bool {
    equivalent(a, b)
}