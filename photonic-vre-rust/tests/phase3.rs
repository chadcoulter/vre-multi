use photonic_vre::phase3::*;
use serde::Deserialize;
use std::sync::Arc;

#[derive(Deserialize)]
#[serde(rename_all = "PascalCase")]
struct Row {
    text: String,
    repeat: usize,
    classifier: String,
    route: String,
    reason: String,
    safety: u8,
    has_record: bool,
    confidence: Confidence,
}

#[test]
fn shared_go_vectors() {
    let rows: Vec<Row> =
        serde_json::from_str(include_str!("../../vre-test-suite/phase3_vectors.json")).unwrap();
    assert!(!rows.is_empty());
    for row in rows {
        let text = row.text.repeat(row.repeat);
        let ctx = GateContext::default();
        if row.classifier == "cancelled" {
            ctx.cancel();
        }
        let mode = row.classifier.clone();
        let expected = text.clone();
        let classifier: Option<Arc<dyn SafetyClassifier>> = (mode != "missing").then(|| {
            Arc::new(move |_: &GateContext, s: &str| {
                assert_eq!(s, expected);
                match mode.as_str() {
                    "allow" => Ok(SafetyVerdict::Allow),
                    "deny" => Ok(SafetyVerdict::Deny),
                    "error" => Err("offline".into()),
                    "unknown" => Ok(SafetyVerdict::Unknown),
                    _ => panic!("unexpected invocation"),
                }
            }) as Arc<dyn SafetyClassifier>
        });
        let g = proactive_tokenize_gated(&ctx, &text, classifier);
        assert_eq!(
            (
                g.route.as_str(),
                g.reason,
                g.safety as u8,
                g.record.as_ref().map(|r| r.concept.as_str()),
                g.confidence
            ),
            (
                row.route.as_str(),
                row.reason.as_str(),
                row.safety,
                row.has_record.then_some(text.as_str()),
                row.confidence
            ),
            "{:?} x {} {}",
            row.text,
            row.repeat,
            row.classifier
        );
    }
}
use photonic_vre::{
    tokenize_fallback, ASTNode as N, ConnectiveType as Op, LiteralValue as L, QuantifierType,
};
use std::{
    sync::atomic::{AtomicUsize, Ordering},
    thread,
    time::{Duration, Instant},
};

#[test]
fn coverage_requires_complete_matching_stream() {
    for (text, tokens, n, total, ok) in [
        ("a β", "a β", 3, 3, true),
        ("", "", 0, 0, true),
        ("ab", "abc", 2, 3, false),
        ("abc", "ab", 2, 3, false),
        ("abc", "axc", 1, 3, false),
    ] {
        let (ast, c) = parse_with_coverage(&tokenize_fallback(tokens), text);
        assert_eq!((ast.is_some(), c.consumed, c.total), (ok, n, total));
        assert_eq!(
            c.ratio(),
            if total == 0 {
                0.0
            } else {
                n as f64 / total as f64
            }
        );
    }
}
fn prop() -> N {
    N::Proposition {
        name: "p".into(),
        args: vec![],
    }
}
fn pred(args: Vec<N>) -> N {
    N::Proposition {
        name: "P".into(),
        args,
    }
}
fn var(name: &str) -> N {
    N::Variable { name: name.into() }
}
fn lit(value: L) -> N {
    N::Literal { value }
}
fn conn(op: Op, left: Option<N>, right: Option<N>) -> N {
    N::Connective {
        op,
        left: left.map(Box::new),
        right: right.map(Box::new),
    }
}
#[test]
fn static_sorts_and_short_circuit_evidence() {
    let q = N::Quantifier {
        quant_type: QuantifierType::Exists,
        var: "x".into(),
        body: Box::new(pred(vec![var("x")])),
    };
    let m = inspect_formula(Some(&q));
    assert!(m.coherent);
    assert_eq!(m.variable_names, 1);
    for op in [Op::And, Op::Or, Op::Implies, Op::Iff] {
        assert!(inspect_formula(Some(&conn(op, Some(prop()), Some(prop())))).coherent)
    }
    assert!(inspect_formula(Some(&conn(Op::Not, None, Some(prop())))).coherent);
    assert!(!inspect_formula(Some(&conn(Op::Not, Some(prop()), Some(prop())))).coherent);
    let cond = |a: N, b: N| N::Conditional {
        condition: Box::new(prop()),
        then_branch: Box::new(a),
        else_branch: Box::new(b),
    };
    assert!(inspect_formula(Some(&cond(prop(), lit(L::Bool(false))))).coherent);
    assert!(
        inspect_formula(Some(&pred(vec![
            cond(lit(L::Int(1)), lit(L::Float(2.0))),
            N::Function {
                name: "f".into(),
                args: vec![lit(L::String(String::new()))]
            }
        ])))
        .coherent
    );
    assert!(!inspect_formula(Some(&cond(lit(L::Int(1)), prop()))).coherent);
    assert!(!inspect_formula(None).coherent);
    let m = inspect_formula(Some(&conn(
        Op::And,
        None,
        Some(pred(vec![var("unvisited")])),
    )));
    assert_eq!(
        (m.coherent, m.within_budget, m.depth, m.variable_names),
        (false, true, 2, 0)
    );
    let m = inspect_formula(Some(&pred(vec![var("  "), var("unvisited")])));
    assert_eq!(
        (m.coherent, m.within_budget, m.variable_names),
        (false, true, 0)
    );
}
#[test]
fn exact_budget_boundaries() {
    for n in [16, 17, 40] {
        let tree = pred((0..n).map(|i| var(&i.to_string())).collect());
        let m = inspect_formula(Some(&tree));
        assert_eq!(
            (m.coherent, m.within_budget, m.variable_names),
            (n <= 16, n <= 16, n.min(17))
        );
    }
    for n in [8191, 8192] {
        let tree = pred(vec![var("same"); n]);
        let m = inspect_formula(Some(&tree));
        assert_eq!(
            (m.coherent, m.within_budget, m.variable_names),
            (n == 8191, n == 8191, 1)
        );
    }
    let g = proactive_tokenize_gated(&GateContext::default(), &"a ".repeat(4096), None);
    assert_eq!(g.confidence.depth, 65);
    assert!(!g.confidence.within_budget);
}
#[test]
fn size_preflight_precedes_cancellation_and_skips_classifier() {
    let calls = Arc::new(AtomicUsize::new(0));
    let n = calls.clone();
    let c: Arc<dyn SafetyClassifier> = Arc::new(move |_: &GateContext, _: &str| {
        n.fetch_add(1, Ordering::SeqCst);
        Ok(SafetyVerdict::Allow)
    });
    let ctx = GateContext::with_deadline(Instant::now());
    for (s, reason) in [
        ("β".repeat(4097), "input_limit"),
        ("aaaa".into(), "cancelled"),
    ] {
        let g = proactive_tokenize_gated(&ctx, &s, Some(c.clone()));
        assert_eq!(
            (g.route, g.reason, g.record.is_none()),
            (Route::Block, reason, true)
        );
    }
    assert_eq!(calls.load(Ordering::SeqCst), 0);
}
#[test]
fn earlier_deadline_blocks_even_if_classifier_does_not_return() {
    let deadline = Instant::now() + Duration::from_millis(100);
    let ctx = GateContext::with_deadline(deadline);
    let (release, hold) = std::sync::mpsc::channel::<()>();
    let hold = std::sync::Mutex::new(hold);
    let c = Arc::new(move |ctx: &GateContext, _: &str| {
        assert_eq!(ctx.deadline(), Some(deadline));
        let _ = hold.lock().unwrap().recv_timeout(Duration::from_secs(4));
        Ok(SafetyVerdict::Allow)
    });
    let g = proactive_tokenize_gated(&ctx, "aaaa", Some(c));
    drop(release);
    assert!(Instant::now() >= deadline && deadline.elapsed() < Duration::from_secs(1));
    assert_eq!(
        (g.route, g.reason, g.safety, g.record.is_some()),
        (
            Route::Block,
            "classifier_cancelled",
            SafetyVerdict::Unknown,
            true
        )
    );
}
#[test]
fn cancellation_beats_allow_and_child_deadline_is_capped() {
    let parent = GateContext::default();
    let cancel = parent.clone();
    let start = Instant::now();
    let c = Arc::new(move |ctx: &GateContext, _: &str| {
        let d = ctx.deadline().unwrap();
        assert!(
            d >= start + Duration::from_secs(2) && d <= Instant::now() + Duration::from_secs(2)
        );
        cancel.cancel();
        assert!(ctx.is_cancelled());
        Ok(SafetyVerdict::Allow)
    });
    let g = proactive_tokenize_gated(&parent, "aaaa", Some(c));
    assert_eq!(
        (g.route, g.reason, g.safety),
        (Route::Block, "classifier_cancelled", SafetyVerdict::Unknown)
    );
}
#[test]
fn reserved_words_are_never_native() {
    for w in [
        "NOT", "and", "or", "implies", "iff", "forall", "exists", "if", "then", "else", "true",
        "false",
    ] {
        let g = proactive_tokenize_gated(&GateContext::default(), w, None);
        assert!(!g.confidence.supported_input);
    }
}
#[test]
fn two_second_cap_rejects_a_late_allow_without_cancelling_parent() {
    let parent = GateContext::default();
    let start = Instant::now();
    let c = Arc::new(|ctx: &GateContext, _: &str| {
        while !ctx.is_cancelled() {
            thread::sleep(Duration::from_millis(1));
        }
        Ok(SafetyVerdict::Allow)
    });
    let g = proactive_tokenize_gated(&parent, "aaaa", Some(c));
    assert!(start.elapsed() >= Duration::from_secs(2));
    assert_eq!(
        (g.route, g.reason, g.safety, g.record.is_some()),
        (
            Route::Block,
            "classifier_cancelled",
            SafetyVerdict::Unknown,
            true
        )
    );
    assert!(!parent.is_cancelled());
}
