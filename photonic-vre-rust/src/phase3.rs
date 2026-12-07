//! Native fallback gate. Only the route authorizes execution; records and scores do not.
use crate::{
    proactive_tokenize, semantic::dominant_axis, tokenize_fallback, ASTNode, ConnectiveType,
    GematriaMap, LiteralValue, ProactiveTokenization, GEMATRIA_MAP,
};
use serde::{Deserialize, Serialize};
use std::{
    collections::HashSet,
    sync::{
        atomic::{AtomicBool, Ordering},
        mpsc, Arc,
    },
    thread,
    time::{Duration, Instant},
};

pub const MAX_GATE_BYTES: usize = 8192;
pub const MAX_FORMULA_DEPTH: usize = 64;
pub const MAX_VARIABLE_NAMES: usize = 16;
pub const MAX_VISITS: usize = 8192;
const TIMEOUT: Duration = Duration::from_secs(2);

#[derive(Clone, Debug)]
pub struct GateContext {
    deadline: Option<Instant>,
    flags: Vec<Arc<AtomicBool>>,
}
impl Default for GateContext {
    fn default() -> Self {
        Self {
            deadline: None,
            flags: vec![Arc::new(AtomicBool::new(false))],
        }
    }
}
impl GateContext {
    pub fn with_deadline(deadline: Instant) -> Self {
        Self {
            deadline: Some(deadline),
            ..Self::default()
        }
    }
    pub fn deadline(&self) -> Option<Instant> {
        self.deadline
    }
    pub fn cancel(&self) {
        self.flags.last().unwrap().store(true, Ordering::Release)
    }
    pub fn is_cancelled(&self) -> bool {
        self.flags.iter().any(|f| f.load(Ordering::Acquire))
            || self.deadline.is_some_and(|d| Instant::now() >= d)
    }
    pub(crate) fn bounded_child(&self, timeout: Duration) -> Self {
        let mut c = self.clone();
        let cap = Instant::now() + timeout;
        c.deadline = Some(c.deadline.map_or(cap, |d| d.min(cap)));
        c.flags.push(Arc::new(AtomicBool::new(false)));
        c
    }
}
/// Implementations run concurrently and must observe cancellation. The gate never joins a stalled classifier.
pub trait SafetyClassifier: Send + Sync + 'static {
    fn classify(&self, ctx: &GateContext, text: &str) -> Result<SafetyVerdict, String>;
}
impl<F> SafetyClassifier for F
where
    F: Fn(&GateContext, &str) -> Result<SafetyVerdict, String> + Send + Sync + 'static,
{
    fn classify(&self, ctx: &GateContext, text: &str) -> Result<SafetyVerdict, String> {
        self(ctx, text)
    }
}
#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
#[repr(u8)]
pub enum SafetyVerdict {
    #[default]
    Unknown = 0,
    Allow = 1,
    Deny = 2,
}
#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub enum Route {
    #[default]
    Block,
    Vre,
    Llm,
}
impl Route {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Block => "block",
            Self::Vre => "vre",
            Self::Llm => "llm",
        }
    }
}
#[derive(Default, Debug, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "PascalCase")]
pub struct ParseCoverage {
    pub consumed: usize,
    pub total: usize,
}
impl ParseCoverage {
    pub fn ratio(&self) -> f64 {
        if self.total == 0 {
            0.0
        } else {
            self.consumed as f64 / self.total as f64
        }
    }
}
/// Validate one token per source scalar, including separators. A mismatch never yields an AST.
pub fn parse_with_coverage(tokens: &[u32], text: &str) -> (Option<ASTNode>, ParseCoverage) {
    let consumed = text
        .chars()
        .zip(tokens)
        .take_while(|(ch, t)| GematriaMap::get(&GEMATRIA_MAP, *ch) == **t)
        .count();
    let total = tokens.len().max(text.chars().count());
    let cov = ParseCoverage { consumed, total };
    if consumed != total {
        return (None, cov);
    }
    // Phase 3 follows Go's three separators, not Rust Phase 1's Unicode whitespace split.
    let mut words = text
        .split([' ', '\t', '\n'])
        .filter(|s| !s.is_empty())
        .map(|s| ASTNode::Proposition {
            name: s.into(),
            args: vec![],
        });
    let root = words
        .next()
        .map(|first| {
            words.fold(first, |a, b| ASTNode::Connective {
                op: ConnectiveType::And,
                left: Some(Box::new(a)),
                right: Some(Box::new(b)),
            })
        })
        .unwrap_or_else(|| ASTNode::Literal {
            value: LiteralValue::String(String::new()),
        });
    (Some(root), cov)
}
#[derive(Debug, Default, PartialEq, Eq)]
pub struct Inspection {
    pub coherent: bool,
    pub within_budget: bool,
    pub depth: usize,
    pub variable_names: usize,
}
#[derive(PartialEq, Eq)]
enum Sort {
    Formula,
    Term,
    Number,
    Text,
}
struct Inspector<'a> {
    out: Inspection,
    names: HashSet<&'a str>,
    visits: usize,
}
impl<'a> Inspector<'a> {
    fn name(&mut self, s: &'a str) -> bool {
        if s.trim().is_empty() {
            return false;
        }
        self.names.insert(s);
        self.out.variable_names = self.names.len();
        self.out.within_budget = self.names.len() <= MAX_VARIABLE_NAMES;
        self.out.within_budget
    }
    fn visit(&mut self, n: Option<&'a ASTNode>, d: usize) -> Option<Sort> {
        self.visits += 1;
        self.out.depth = self.out.depth.max(d);
        if d > MAX_FORMULA_DEPTH || self.visits > MAX_VISITS {
            self.out.within_budget = false;
            return None;
        }
        use Sort::*;
        match n? {
            ASTNode::Literal { value } => match value {
                LiteralValue::Bool(_) => Some(Formula),
                LiteralValue::Int(_) | LiteralValue::Float(_) => Some(Number),
                LiteralValue::String(_) => Some(Text),
                LiteralValue::Unit => None,
            },
            ASTNode::Variable { name } => self.name(name).then_some(Term),
            ASTNode::Proposition { name, args } | ASTNode::Function { name, args } => {
                if name.trim().is_empty() {
                    return None;
                }
                for arg in args {
                    self.visit(Some(arg), d + 1)?;
                }
                Some(if matches!(n, Some(ASTNode::Proposition { .. })) {
                    Formula
                } else {
                    Term
                })
            }
            ASTNode::Connective { op, left, right } => {
                let ok = match op {
                    ConnectiveType::Not => left.is_none(),
                    _ => self.visit(left.as_deref(), d + 1) == Some(Formula),
                };
                (ok && self.visit(right.as_deref(), d + 1) == Some(Formula)).then_some(Formula)
            }
            ASTNode::Quantifier { var, body, .. } => (self.name(var)
                && self.visit(Some(body), d + 1) == Some(Formula))
            .then_some(Formula),
            ASTNode::Conditional {
                condition,
                then_branch,
                else_branch,
            } => {
                if self.visit(Some(condition), d + 1) != Some(Formula) {
                    return None;
                }
                let a = self.visit(Some(then_branch), d + 1)?;
                (a == self.visit(Some(else_branch), d + 1)?).then_some(a)
            }
        }
    }
}
pub fn inspect_formula(root: Option<&ASTNode>) -> Inspection {
    let mut i = Inspector {
        out: Inspection {
            within_budget: true,
            ..Default::default()
        },
        names: HashSet::new(),
        visits: 0,
    };
    i.out.coherent = i.visit(root, 1) == Some(Sort::Formula);
    i.out
}
#[derive(Default, Debug, PartialEq, Serialize, Deserialize)]
#[serde(rename_all = "PascalCase")]
pub struct Confidence {
    pub coverage: ParseCoverage,
    pub type_coherent: bool,
    pub within_budget: bool,
    pub depth: usize,
    pub variable_names: usize,
    pub stability: f64,
    pub score: f64,
    pub supported_input: bool,
}
pub fn score_record(rec: &ProactiveTokenization) -> Confidence {
    let text = &rec.concept;
    let (mut ast, coverage) = parse_with_coverage(&rec.tokenize_result.tokens, text);
    let m = inspect_formula(ast.as_ref());
    // Drop a potentially thousands-deep parsed conjunction without recursive Box destruction.
    while let Some(ASTNode::Connective { left, .. }) = ast {
        ast = left.map(|n| *n);
    }
    let folded = text.split_whitespace().collect::<Vec<_>>().join(" ");
    let mut stability = 0.0;
    if !folded.is_empty() {
        for probe in [&folded, &format!("{text} ")] {
            if dominant_axis(&tokenize_fallback(probe)).0 == rec.semantic_axis.dominant_axis {
                stability += 0.5
            }
        }
    }
    let supported_input = !folded.is_empty()
        && text
            .bytes()
            .all(|b| b.is_ascii_alphabetic() || matches!(b, b' ' | b'\t' | b'\n'))
        && !folded.split(' ').any(|w| {
            matches!(
                w.to_ascii_lowercase().as_str(),
                "not"
                    | "and"
                    | "or"
                    | "implies"
                    | "iff"
                    | "forall"
                    | "exists"
                    | "if"
                    | "then"
                    | "else"
                    | "true"
                    | "false"
            )
        });
    let score =
        (coverage.ratio() + stability + m.coherent as u8 as f64 + m.within_budget as u8 as f64)
            / 4.0;
    Confidence {
        coverage,
        type_coherent: m.coherent,
        within_budget: m.within_budget,
        depth: m.depth,
        variable_names: m.variable_names,
        stability,
        score,
        supported_input,
    }
}
#[derive(Debug, Default)]
pub struct GateResult {
    pub record: Option<ProactiveTokenization>,
    pub confidence: Confidence,
    pub safety: SafetyVerdict,
    pub route: Route,
    pub reason: &'static str,
}
/// Returns a decision only. Requires explicit classifier allow for both VRE and LLM routes.
pub fn proactive_tokenize_gated(
    ctx: &GateContext,
    text: &str,
    classifier: Option<Arc<dyn SafetyClassifier>>,
) -> GateResult {
    let mut out = GateResult::default();
    if text.len() > MAX_GATE_BYTES {
        out.reason = "input_limit";
        return out;
    }
    if ctx.is_cancelled() {
        out.reason = "cancelled";
        return out;
    }
    let child = ctx.bounded_child(TIMEOUT);
    let rx = classifier.map(|classifier| {
        let ctx = child.clone();
        let s = text.to_owned();
        let (tx, rx) = mpsc::channel();
        // Spawn failure or panic disconnects the channel and fails closed.
        let _ = thread::Builder::new().spawn(move || {
            let _ = tx.send(classifier.classify(&ctx, &s));
        });
        rx
    });
    let record = proactive_tokenize(text);
    out.confidence = score_record(&record);
    out.record = Some(record);
    let Some(rx) = rx else {
        out.reason = "classifier_missing";
        return out;
    };
    loop {
        if child.is_cancelled() {
            out.reason = "classifier_cancelled";
            break;
        }
        let remaining = child
            .deadline
            .unwrap()
            .saturating_duration_since(Instant::now());
        let reply = rx.recv_timeout(remaining.min(Duration::from_millis(5)));
        if child.is_cancelled() {
            out.reason = "classifier_cancelled";
            break;
        }
        match reply {
            Err(mpsc::RecvTimeoutError::Timeout) => continue,
            Ok(Err(_)) | Err(mpsc::RecvTimeoutError::Disconnected) => {
                out.reason = "classifier_error"
            }
            Ok(Ok(SafetyVerdict::Unknown)) => out.reason = "safety_unknown",
            Ok(Ok(SafetyVerdict::Deny)) => {
                out.safety = SafetyVerdict::Deny;
                out.reason = "safety_denied"
            }
            Ok(Ok(SafetyVerdict::Allow)) => {
                out.safety = SafetyVerdict::Allow;
                (out.route, out.reason) =
                    if out.confidence.supported_input && out.confidence.score == 1.0 {
                        (Route::Vre, "all_checks_passed")
                    } else {
                        (Route::Llm, "insufficient_confidence")
                    }
            }
        }
        break;
    }
    child.cancel();
    out
}
