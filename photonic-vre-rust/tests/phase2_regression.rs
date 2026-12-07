use photonic_vre::{
    normalize_ast::{equivalent, semantic_cache_key},
    phase1::{ASTNode as N, ConnectiveType as C, QuantifierType as Q},
};

#[test]
fn identity() {
    fn p(n: &str) -> N {
        N::Proposition {
            name: n.into(),
            args: vec![],
        }
    }
    fn v(n: &str) -> N {
        N::Variable { name: n.into() }
    }
    fn q(n: &str, b: N) -> N {
        N::Quantifier {
            quant_type: Q::Forall,
            var: n.into(),
            body: Box::new(b),
        }
    }
    fn pair(a: N, b: N) -> N {
        N::Function {
            name: "pair".into(),
            args: vec![a, b],
        }
    }
    fn neg(a: N) -> N {
        N::Connective {
            op: C::Not,
            left: None,
            right: Some(Box::new(a)),
        }
    }
    fn both(a: N, b: N) -> N {
        N::Connective {
            op: C::And,
            left: Some(Box::new(a)),
            right: Some(Box::new(b)),
        }
    }
    fn either(a: N, b: N) -> N {
        N::Connective {
            op: C::Or,
            left: Some(Box::new(a)),
            right: Some(Box::new(b)),
        }
    }
    for (name, a, b, want) in [
        ("capture", q("x", v("v0")), q("x", v("x")), false),
        (
            "scope",
            pair(q("x", v("x")), v("x")),
            pair(q("x", v("x")), v("v0")),
            false,
        ),
        ("same display", p("A"), v("A"), false),
        ("nested collision", both(p("A"), v("A")), p("A"), false),
        ("atomic negation", neg(p("A")), p("A"), false),
        ("triple negation", neg(neg(neg(p("A")))), neg(p("A")), true),
        ("case sensitive", p("A"), p("a"), false),
        (
            "argument boundary",
            pair(p("A, B"), p("C")),
            pair(p("A"), p("B, C")),
            false,
        ),
        (
            "literal type",
            N::Literal {
                value: photonic_vre::LiteralValue::Int(1),
            },
            N::Literal {
                value: photonic_vre::LiteralValue::Float(1.0),
            },
            false,
        ),
        (
            "mixed nested sort",
            both(either(p("A"), p("B")), p("Z")),
            both(p("Z"), either(p("B"), p("A"))),
            true,
        ),
        (
            "flat duplicates",
            both(p("A"), both(p("A"), p("B"))),
            both(p("B"), p("A")),
            true,
        ),
        (
            "quantified duplicates",
            both(q("x", v("x")), q("y", v("y"))),
            q("z", v("z")),
            true,
        ),
        (
            "bound arg",
            q("v0", pair(v("v0"), v("w"))),
            q("z", pair(v("z"), v("w"))),
            true,
        ),
        (
            "shadowing",
            q("x", q("x", v("x"))),
            q("a", q("b", v("a"))),
            false,
        ),
        ("alpha positive", q("x", v("x")), q("y", v("y")), true),
        (
            "deep De Morgan",
            neg(both(p("A"), both(p("B"), p("C")))),
            either(neg(p("A")), either(neg(p("B")), neg(p("C")))),
            true,
        ),
        ("idempotent", both(p("A"), p("A")), p("A"), true),
    ] {
        assert_ne!(
            semantic_cache_key(&a, b"first"),
            semantic_cache_key(&a, b"second"),
            "secret: {name}"
        );
        let ca = photonic_vre::canonicalize(&a);
        assert_eq!(ca, photonic_vre::canonicalize(&ca), "fixed point: {name}");
        assert_eq!(
            ca == photonic_vre::canonicalize(&b),
            want,
            "canonical: {name}"
        );
        assert_eq!(equivalent(&a, &b), want, "{name}");
        assert_eq!(
            semantic_cache_key(&a, b"key") == semantic_cache_key(&b, b"key"),
            want,
            "{name}"
        );
    }
}
