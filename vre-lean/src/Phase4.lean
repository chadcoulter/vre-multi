import Phase3

/- A sequential, per-session authorization and commit model. Lists store newest
   first. Adapter results and the final cancellation observation are inputs.
   Provider context selection is abstracted; no transport or classifier is modeled. -/
namespace VRE.Phase4
open Phase3

structure Entry where
  input : String
  output : String
  deriving DecidableEq, Repr
structure Session where
  history : List Entry := []
  cache : List Entry := []
  deriving DecidableEq, Repr
structure Limits where
  history : Nat
  cache : Nat
structure Turn where
  input : String
  started : Bool
  live : Bool
  reply : Reply
  metrics : Metrics
  builtinInspect : Bool -- trusted registry identity, not merely a tool name

def Turn.route (t : Turn) := (gate t.input.utf8ByteSize t.started t.live t.reply t.metrics).route
def Turn.allowed (t : Turn) := authorized t.input.utf8ByteSize t.started t.live t.reply

inductive Action where
  | stop | cached (out : String) | inspect | plugin | provider
  deriving DecidableEq, Repr

def lookup (input : String) : List Entry → Option String
  | [] => none
  | e :: es => if e.input = input then some e.output else lookup input es

def plan (l : Limits) (s : Session) (t : Turn) : Action :=
  match t.route with
  | .block => .stop
  | .llm => .provider
  | .vre => if !t.builtinInspect then .plugin else if l.cache = 0 then .inspect else
      match lookup t.input s.cache with
      | none => .inspect
      | some out => .cached out

theorem stop_iff (l : Limits) (s : Session) (t : Turn) :
    plan l s t = .stop ↔ ¬ t.allowed := by
  have h := gate_contract.permit t.input.utf8ByteSize t.started t.live t.reply t.metrics
  change t.route ≠ .block ↔ t.allowed at h
  cases hr : t.route <;> cases hb : t.builtinInspect <;> by_cases hn : l.cache = 0 <;>
    cases hl : lookup t.input s.cache <;> simp_all [plan]

theorem provider_iff (l : Limits) (s : Session) (t : Turn) :
    plan l s t = .provider ↔ t.allowed ∧ t.metrics.ready = false := by
  have h := gate_contract.fallback t.input.utf8ByteSize t.started t.live t.reply t.metrics
  change t.route = .llm ↔ t.allowed ∧ t.metrics.ready = false at h
  rw [← h]
  cases hr : t.route <;> cases hb : t.builtinInspect <;> by_cases hn : l.cache = 0 <;>
    cases hl : lookup t.input s.cache <;> simp [plan, hr, hb, hn, hl]

theorem exact_hit (l : Limits) (s : Session) (t : Turn) (out : String) :
    plan l s t = .cached out ↔ t.route = .vre ∧ t.builtinInspect = true ∧
      l.cache ≠ 0 ∧ lookup t.input s.cache = some out := by
  cases hr : t.route <;> cases hb : t.builtinInspect <;> by_cases hn : l.cache = 0 <;>
    cases hl : lookup t.input s.cache <;> simp [plan, hr, hb, hn, hl]

structure EndState where
  session : Session
  output : Option String
  deriving DecidableEq, Repr

def finish (l : Limits) (s : Session) (input : String) (a : Action)
    (adapter : Option String) (live : Bool) : EndState :=
  let result := match a with
    | .stop => none | .cached out => some out | _ => adapter
  match live, result with
  | true, some out =>
    let e := Entry.mk input out
    ⟨⟨(e :: s.history).take l.history,
       if a = .inspect then (e :: s.cache).take l.cache else s.cache⟩, some out⟩
  | _, _ => ⟨s, none⟩

def step (l : Limits) (s : Session) (t : Turn) := finish l s t.input (plan l s t)

theorem denied_unchanged (l : Limits) (s : Session) (t : Turn) (h : ¬ t.allowed) (out live) :
    step l s t out live = ⟨s, none⟩ := by
  cases live <;> simp [step, (stop_iff l s t).2 h, finish]

theorem cancelled_unchanged (l : Limits) (s : Session) (t : Turn) (out) :
    step l s t out false = ⟨s, none⟩ := by cases plan l s t <;> rfl

theorem adapter_failure (l : Limits) (s : Session) (input) (a : Action)
    (h : ∀ v, a ≠ .cached v) (live) : finish l s input a none live = ⟨s, none⟩ := by
  cases a <;> cases live <;> simp_all [finish]

theorem cache_isolation (l : Limits) (s : Session) (input a out live) (h : a ≠ .inspect) :
    (finish l s input a out live).session.cache = s.cache := by
  cases a <;> cases out <;> cases live <;> simp_all [finish]

def Bounded (l : Limits) (s : Session) := s.history.length ≤ l.history ∧ s.cache.length ≤ l.cache
private theorem take_bound (xs : List α) (n : Nat) : (xs.take n).length ≤ n := by
  induction n generalizing xs with
  | zero => simp
  | succ n ih => cases xs with
    | nil => simp
    | cons x xs => exact Nat.succ_le_succ (ih xs)

theorem preserve (l : Limits) (s : Session) (h : Bounded l s) (input a out live) :
    Bounded l (finish l s input a out live).session := by
  cases a <;> cases live <;> cases out <;> simp_all [finish, Bounded, take_bound]

structure Observation where
  turn : Turn
  adapter : Option String
  live : Bool

def run (l : Limits) : Session → List Observation → Session
  | s, [] => s
  | s, o :: os => run l (step l s o.turn o.adapter o.live).session os

theorem bounded_session (l : Limits) (os : List Observation) : Bounded l (run l {} os) := by
  have general (s : Session) (h : Bounded l s) : Bounded l (run l s os) := by
    induction os generalizing s with
    | nil => exact h
    | cons _ _ ih => exact ih _ (preserve _ _ h _ _ _ _)
  exact general {} (by simp [Bounded])

-- A hit is a successful history event but never refreshes FIFO insertion order.
theorem hit_commit (l : Limits) (s : Session) (t : Turn) (v : String) (a : Option String)
    (h : plan l s t = .cached v) : step l s t a true =
      ⟨⟨(⟨t.input,v⟩ :: s.history).take l.history, s.cache⟩, some v⟩ := by
  simp [step, h, finish]

theorem inspect_commit (l : Limits) (s : Session) (t : Turn) (v : String)
    (h : plan l s t = .inspect) : step l s t (some v) true =
      ⟨⟨(⟨t.input,v⟩ :: s.history).take l.history,
         (⟨t.input,v⟩ :: s.cache).take l.cache⟩, some v⟩ := by
  simp [step, h, finish]

-- Non-vacuity: a reachable warm cache does not authorize a later denied repeat.
private def probe : Turn := ⟨"aaaa", true, true, .answered .allow,
  ⟨4,4,by decide,true,true,true,true,true⟩, true⟩
theorem repeat_witness :
    let l := Limits.mk 2 1
    let warm := (step l {} probe (some "output") true).session
    plan l {} probe = .inspect ∧ plan l warm probe = .cached "output" ∧
    step l warm {probe with reply := .answered .deny} (some "ignored") true = ⟨warm, none⟩ := by decide

end VRE.Phase4
