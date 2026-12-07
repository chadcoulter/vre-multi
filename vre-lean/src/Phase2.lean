/- Kernel-checked reference laws, not an extraction or verification of Rust.
   Quantifier bodies are Lean functions: binder renaming cannot capture free variables.
   Atoms abstract predicates and terms; interpretations are arbitrary. -/
namespace VRE.Phase2

inductive Formula (D A : Type) where
  | atom : A → Formula D A
  | lit : Bool → Formula D A
  | neg : Formula D A → Formula D A
  | conj : Formula D A → Formula D A → Formula D A
  | disj : Formula D A → Formula D A → Formula D A
  | impl : Formula D A → Formula D A → Formula D A
  | all : (D → Formula D A) → Formula D A
  | ex : (D → Formula D A) → Formula D A

variable {D A : Type}
abbrev F := Formula D A

def eval (v : A → Prop) : Formula D A → Prop
  | .atom a => v a
  | .lit b => b = true
  | .neg p => ¬ eval v p
  | .conj p q => eval v p ∧ eval v q
  | .disj p q => eval v p ∨ eval v q
  | .impl p q => eval v p → eval v q
  | .all b => ∀ x, eval v (b x)
  | .ex b => ∃ x, eval v (b x)

def Equiv (p q : Formula D A) := ∀ v, eval v p ↔ eval v q

/-- Polarity traversal eliminates implication and puts negations only at atoms. -/
def nnf : Formula D A → Bool → Formula D A
  | .atom a, n => if n then .neg (.atom a) else .atom a
  | .lit b, n => .lit (if n then !b else b)
  | .neg p, n => nnf p (!n)
  | .conj p q, n => if n then .disj (nnf p true) (nnf q true) else .conj (nnf p false) (nnf q false)
  | .disj p q, n => if n then .conj (nnf p true) (nnf q true) else .disj (nnf p false) (nnf q false)
  | .impl p q, n => if n then .conj (nnf p false) (nnf q true) else .disj (nnf p true) (nnf q false)
  | .all b, n => if n then .ex (fun x => nnf (b x) true) else .all (fun x => nnf (b x) false)
  | .ex b, n => if n then .all (fun x => nnf (b x) true) else .ex (fun x => nnf (b x) false)

theorem nnf_correct (v : A → Prop) (p : Formula D A) (n : Bool) :
    eval v (nnf p n) ↔ (if n then ¬ eval v p else eval v p) := by
  induction p generalizing n with
  | lit b => cases n <;> cases b <;> simp [nnf, eval]
  | _ => cases n <;> simp_all [nnf, eval, Classical.not_and_iff_or_not_not, Classical.not_imp, Classical.not_forall, Classical.or_iff_not_imp_left]

/-- The checked rewrite relation permits arbitrary subformulas and contextual rewriting. -/
inductive Rewrite : Formula D A → Formula D A → Prop where
  | andComm : Rewrite (.conj p q) (.conj q p)
  | orComm : Rewrite (.disj p q) (.disj q p)
  | andAssoc : Rewrite (.conj (.conj p q) r) (.conj p (.conj q r))
  | orAssoc : Rewrite (.disj (.disj p q) r) (.disj p (.disj q r))
  | andIdem : Rewrite (.conj p p) (p)
  | orIdem : Rewrite (.disj p p) (p)
  | deMorganAnd : Rewrite (.neg (.conj p q)) (.disj (.neg p) (.neg q))
  | deMorganOr : Rewrite (.neg (.disj p q)) (.conj (.neg p) (.neg q))
  | doubleNeg : Rewrite (.neg (.neg p)) (p)
  | impTrue : Rewrite (.impl p (.lit true)) (.lit true)
  | impFalse : Rewrite (.impl p (.lit false)) (.neg p)
  | negAll : Rewrite (.neg (.all b)) (.ex (fun x => .neg (b x)))
  | negEx : Rewrite (.neg (.ex b)) (.all (fun x => .neg (b x)))
  | normalize (p) : Rewrite p (nnf p false)
  | refl (p) : Rewrite p p
  | sym : Rewrite p q → Rewrite q p
  | trans : Rewrite p q → Rewrite q r → Rewrite p r
  | underNeg : Rewrite p q → Rewrite (.neg p) (.neg q)
  | underAnd : Rewrite p q → Rewrite r s → Rewrite (.conj p r) (.conj q s)
  | underOr : Rewrite p q → Rewrite r s → Rewrite (.disj p r) (.disj q s)
  | underImp : Rewrite p q → Rewrite r s → Rewrite (.impl p r) (.impl q s)
  | underAll : (∀ x, Rewrite (b x) (c x)) → Rewrite (.all b) (.all c)
  | underEx : (∀ x, Rewrite (b x) (c x)) → Rewrite (.ex b) (.ex c)

theorem rewrite_sound {p q : Formula D A} (h : Rewrite p q) : Equiv p q := by
  intro v
  induction h with
  | andComm => simp [eval, and_comm]
  | orComm => simp [eval, or_comm]
  | andAssoc => simp [eval, and_assoc]
  | orAssoc => simp [eval, or_assoc]
  | andIdem => simp [eval, and_self]
  | orIdem => simp [eval, or_self]
  | deMorganAnd => exact Classical.not_and_iff_or_not_not
  | deMorganOr => simp [eval, not_or]
  | doubleNeg => simp [eval, Classical.not_not]
  | impTrue => simp [eval]
  | impFalse => simp [eval]
  | negAll => simp [eval, Classical.not_forall]
  | negEx => simp [eval, not_exists]
  | normalize p => simpa using (nnf_correct v p false).symm
  | refl => exact Iff.rfl
  | sym _ ih => exact ih.symm
  | trans _ _ h₁ h₂ => exact h₁.trans h₂
  | underNeg _ ih => exact not_congr ih
  | underAnd _ _ h₁ h₂ => exact and_congr h₁ h₂
  | underOr _ _ h₁ h₂ => exact or_congr h₁ h₂
  | underImp _ _ h₁ h₂ => exact imp_congr h₁ h₂
  | underAll _ ih => exact forall_congr' ih
  | underEx _ ih => exact exists_congr ih

-- In this representation alpha-renaming is definitional, not string substitution.
theorem alphaAll (b : D → Formula D A) : Rewrite (.all (fun x => b x)) (.all (fun y => b y)) := .refl _
theorem alphaEx (b : D → Formula D A) : Rewrite (.ex (fun x => b x)) (.ex (fun y => b y)) := .refl _

end VRE.Phase2
