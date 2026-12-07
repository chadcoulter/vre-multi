/- Decision-level specification. Times/bytes are natural numbers. Parser and
   classifier observations are inputs; this module does not execute either. -/
namespace VRE.Phase3

structure Metrics where
  consumed : Nat
  total : Nat
  bounded : consumed ≤ total
  coherent : Bool
  probe₁ : Bool
  probe₂ : Bool
  budget : Bool
  supported : Bool

def Metrics.ready (m : Metrics) : Bool :=
  m.supported && (m.total != 0) && (m.consumed == m.total) &&
    m.coherent && m.probe₁ && m.probe₂ && m.budget

-- Exact numerator of the four-metric mean over denominator 8 * total.
-- Each stability probe contributes half a metric. Empty coverage is never full.
def Metrics.points (m : Metrics) : Nat := 2*m.consumed +
  (if m.coherent then 2*m.total else 0) + (if m.probe₁ then m.total else 0) +
  (if m.probe₂ then m.total else 0) + (if m.budget then 2*m.total else 0)

theorem full_score (m : Metrics) : m.ready = true ↔
    m.supported = true ∧ m.total ≠ 0 ∧ m.points = 8*m.total := by
  obtain ⟨c,t,h,a,b,e,d,f⟩ := m
  cases a <;> cases b <;> cases e <;> cases d <;> cases f <;>
    simp [Metrics.ready, Metrics.points] <;> omega

inductive Verdict where | allow | deny | unknown deriving DecidableEq, Repr
inductive Reply where | missing | failed | answered (v : Verdict) deriving DecidableEq, Repr
inductive Route where | block | vre | llm deriving DecidableEq, Repr
inductive Reason where
  | inputLimit | cancelled | missing | late | failed | denied | unknown | native | fallback
  deriving DecidableEq, Repr

def Reason.route : Reason → Route
  | .native => .vre | .fallback => .llm | _ => .block

-- live means the context was still valid at the final decision check.
def gate (bytes : Nat) (started live : Bool) (reply : Reply) (m : Metrics) : Reason :=
  if bytes > 8192 then .inputLimit else if !started then .cancelled else
  match reply with
  | .missing => .missing
  | other => if !live then .late else match other with
    | .failed => .failed
    | .answered .deny => .denied
    | .answered .unknown => .unknown
    | .answered .allow => if m.ready then .native else .fallback
    | .missing => .missing

def authorized (n : Nat) (s l : Bool) (r : Reply) : Prop :=
  n ≤ 8192 ∧ s = true ∧ l = true ∧ r = .answered .allow

private theorem routes (n : Nat) (s l : Bool) (r : Reply) (m : Metrics) :
    ((gate n s l r m).route ≠ .block ↔ authorized n s l r) ∧
    ((gate n s l r m).route = .vre ↔ authorized n s l r ∧ m.ready = true) ∧
    ((gate n s l r m).route = .llm ↔ authorized n s l r ∧ m.ready = false) := by
  by_cases h : n > 8192
  · simp [gate, h, authorized, Reason.route, Nat.not_le_of_lt h]
  · have hn : n ≤ 8192 := by omega
    cases r with
    | answered v => cases v <;> cases s <;> cases l <;> cases hm : m.ready <;>
                      simp [gate, h, hn, authorized, Reason.route, hm]
    | _ => cases s <;> cases l <;> simp [gate, h, hn, authorized, Reason.route]

structure Contract : Prop where
  permit : ∀ n s l r m, (gate n s l r m).route ≠ .block ↔ authorized n s l r
  native : ∀ n s l r m, (gate n s l r m).route = .vre ↔ authorized n s l r ∧ m.ready = true
  fallback : ∀ n s l r m, (gate n s l r m).route = .llm ↔ authorized n s l r ∧ m.ready = false
  score : ∀ m : Metrics, m.ready = true ↔ m.supported = true ∧ m.total ≠ 0 ∧ m.points = 8*m.total

theorem gate_contract : Contract :=
  ⟨fun n s l r m => (routes n s l r m).1, fun n s l r m => (routes n s l r m).2.1,
   fun n s l r m => (routes n s l r m).2.2, full_score⟩

-- Relative nanoseconds. The earlier caller deadline wins, including equality.
def effectiveDeadline (start caller : Nat) := min caller (start + 2000000000)
theorem expired_allow_blocks (start caller now bytes : Nat) (s : Bool) (m : Metrics)
    (expired : effectiveDeadline start caller ≤ now) :
    (gate bytes s (decide (now < effectiveDeadline start caller)) (.answered .allow) m).route = .block := by
  have h : ¬ now < effectiveDeadline start caller := by omega
  cases s <;> by_cases lim : bytes > 8192 <;> simp [gate, Reason.route, lim, h]

end VRE.Phase3
