//! Phase 2: equivalence under the supported normalization rules (not a theorem prover).
use crate::phase1::{
    free_vars, is_literal_false, is_literal_true, ASTNode as N, ConnectiveType as C, LiteralValue,
};
use std::collections::HashSet;

// The same typed representation drives ordering, deduplication, equality and keying.
fn identity(n: &N) -> Vec<u8> {
    serde_json::to_vec(n).expect("serializing an AST into memory")
}

fn map_children(n: &N, mut f: impl FnMut(&N) -> N) -> N {
    match n {
        N::Proposition { name, args } => N::Proposition {
            name: name.clone(),
            args: args.iter().map(f).collect(),
        },
        N::Function { name, args } => N::Function {
            name: name.clone(),
            args: args.iter().map(f).collect(),
        },
        N::Connective { op, left, right } => N::Connective {
            op: op.clone(),
            left: left.as_deref().map(|a| Box::new(f(a))),
            right: right.as_deref().map(|a| Box::new(f(a))),
        },
        N::Quantifier {
            quant_type,
            var,
            body,
        } => N::Quantifier {
            quant_type: quant_type.clone(),
            var: var.clone(),
            body: Box::new(f(body)),
        },
        N::Conditional {
            condition,
            then_branch,
            else_branch,
        } => N::Conditional {
            condition: Box::new(f(condition)),
            then_branch: Box::new(f(then_branch)),
            else_branch: Box::new(f(else_branch)),
        },
        N::Literal { .. } | N::Variable { .. } => n.clone(),
    }
}

pub fn push_negations_inward(n: &N) -> N {
    if let N::Connective {
        op: C::Not,
        left: None,
        right: Some(arg),
    } = n
    {
        match &**arg {
            N::Literal {
                value: LiteralValue::Bool(b),
            } => return boolean(!b),
            N::Quantifier { .. }
            | N::Connective {
                op: C::Not,
                left: None,
                right: Some(_),
            }
            | N::Connective {
                op: C::And | C::Or | C::Implies | C::Iff,
                left: Some(_),
                right: Some(_),
            } => return push_negations_inward(&crate::phase1::negate(n)),
            _ => (),
        }
    }
    map_children(n, push_negations_inward)
}

// Preserve malformed optional-child shapes as distinct nodes, not identities.
fn gather(n: N, target: &C, terms: &mut Vec<N>) {
    match n {
        N::Connective {
            op,
            left: Some(l),
            right: Some(r),
        } if &op == target => {
            gather(*l, target, terms);
            gather(*r, target, terms);
        }
        other => terms.push(other),
    }
}
fn tree(terms: Vec<N>, op: &C) -> N {
    terms
        .into_iter()
        .rev()
        .reduce(|r, l| N::Connective {
            op: op.clone(),
            left: Some(Box::new(l)),
            right: Some(Box::new(r)),
        })
        .expect("at least one operand")
}
fn boolean(b: bool) -> N {
    N::Literal {
        value: LiteralValue::Bool(b),
    }
}
fn not(n: &N) -> N {
    push_negations_inward(&N::Connective {
        op: C::Not,
        left: None,
        right: Some(Box::new(n.clone())),
    })
}

fn normalize_ops(n: &N, sort: bool, simplify: bool) -> N {
    let n = map_children(n, |a| normalize_ops(a, sort, simplify));
    if let N::Connective {
        op,
        left: Some(l),
        right: Some(r),
    } = &n
    {
        if matches!(op, C::And | C::Or) {
            let op = op.clone();
            let mut terms = Vec::new();
            gather(n, &op, &mut terms);
            if simplify {
                let and = op == C::And;
                if terms.iter().any(if and {
                    is_literal_false
                } else {
                    is_literal_true
                }) {
                    return boolean(!and);
                }
                terms.retain(|n| {
                    !(if and {
                        is_literal_true(n)
                    } else {
                        is_literal_false(n)
                    })
                });
                if terms.is_empty() {
                    return boolean(and);
                }
            }
            if sort {
                terms.sort_by_cached_key(identity);
            }
            if simplify {
                terms.dedup_by(|a, b| identity(a) == identity(b));
            }
            return tree(terms, &op);
        }
        if simplify {
            match op {
                C::Implies if is_literal_false(l) || is_literal_true(r) => return boolean(true),
                C::Implies | C::Iff if is_literal_true(l) => return (**r).clone(),
                C::Implies | C::Iff if is_literal_false(r) => return not(l),
                C::Iff if is_literal_true(r) => return (**l).clone(),
                C::Iff if is_literal_false(l) => return not(r),
                C::Iff if identity(l) == identity(r) => return boolean(true),
                _ => (),
            }
        }
    }
    n
}
pub fn flatten_associative(n: &N) -> N {
    normalize_ops(n, false, false)
}
pub fn sort_commutative(n: &N) -> N {
    normalize_ops(n, true, false)
}

pub fn alpha_normalize(n: &N) -> N {
    fn visit(n: &N, free: &HashSet<String>, scope: &mut Vec<(String, String)>, next: usize) -> N {
        match n {
            N::Variable { name } => scope
                .iter()
                .rev()
                .find(|(v, _)| v == name)
                .map_or_else(|| n.clone(), |(_, v)| N::Variable { name: v.clone() }),
            N::Quantifier {
                quant_type,
                var,
                body,
            } => {
                let (i, name) = (next..)
                    .map(|i| (i, format!("v{i}")))
                    .find(|(_, v)| !free.contains(v))
                    .unwrap();
                scope.push((var.clone(), name.clone()));
                let body = Box::new(visit(body, free, scope, i + 1));
                scope.pop();
                N::Quantifier {
                    quant_type: quant_type.clone(),
                    var: name,
                    body,
                }
            }
            _ => map_children(n, |a| visit(a, free, scope, next)),
        }
    }
    visit(n, &free_vars(n).into_iter().collect(), &mut Vec::new(), 0)
}

pub fn canonicalize(n: &N) -> N {
    let mut current = push_negations_inward(n);
    loop {
        let next = normalize_ops(&alpha_normalize(&current), true, true);
        // Simplification can remove free names or expose another reducible connective.
        if identity(&next) == identity(&current) {
            return next;
        }
        current = next;
    }
}
pub fn equivalent(a: &N, b: &N) -> bool {
    identity(&canonicalize(a)) == identity(&canonicalize(b))
}

pub fn semantic_cache_key(n: &N, secret: &[u8]) -> String {
    use blake2::{
        digest::{KeyInit, Mac},
        Blake2b, Blake2bMac, Digest,
    };
    use typenum::U32;
    // Derive a fixed-width MAC key so callers may supply any secret length.
    let key = Blake2b::<U32>::digest(secret);
    let mut mac = <Blake2bMac<U32> as KeyInit>::new_from_slice(&key).expect("32-byte BLAKE2 key");
    Mac::update(&mut mac, b"vre-phase2-ast-v1\0");
    Mac::update(&mut mac, &identity(&canonicalize(n)));
    hex::encode(mac.finalize().into_bytes())
}

/// Convenience functions for common equivalences
pub fn commutative_equiv(a: &N, b: &N) -> bool {
    equivalent(a, b)
}

pub fn demorgan_equiv(a: &N, b: &N) -> bool {
    equivalent(a, b)
}

pub fn associative_equiv(a: &N, b: &N) -> bool {
    equivalent(a, b)
}

pub fn alpha_equiv_equiv(a: &N, b: &N) -> bool {
    equivalent(a, b)
}
