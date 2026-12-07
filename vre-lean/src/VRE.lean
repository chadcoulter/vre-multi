def gematriaMap : Char → UInt32 := fun ch =>
  match ch.toLower with
  | 'a' => 1 | 'b' => 2 | 'c' => 3 | 'd' => 4 | 'e' => 5 | 'f' => 6 | 'g' => 7 | 'h' => 8 | 'i' => 9 | 'j' => 10
  | 'k' => 20 | 'l' => 30 | 'm' => 40 | 'n' => 50 | 'o' => 60 | 'p' => 70 | 'q' => 80 | 'r' => 90 | 's' => 100
  | 't' => 200 | 'u' => 21 | 'v' => 22 | 'w' => 23 | 'x' => 24 | 'y' => 25 | 'z' => 26
  | ' ' => 0 | '\n' => 0 | '\t' => 0
  | _ => 0

def mod3AxisName (axis : UInt8) : String :=
  match axis with
  | 0 => "Stasis"
  | 1 => "Flux"
  | 2 => "Synthesis"
  | _ => "Unknown"

structure TokenizeResult where
  tokens : List UInt32
  reduced : List UInt8
  count : Nat
  deriving Repr

structure SemanticAxisResult where
  text : String
  rawTokens : List UInt32
  mod3Tokens : List UInt8
  bucketCounts : List (UInt8 × Nat)
  dominantAxis : UInt8
  dominantAxisName : String
  stasisCount : Nat
  fluxCount : Nat
  synthesisCount : Nat
  deriving Repr

structure QMinskyParamsResult where
  text : String
  nLevels : Nat
  k : UInt32
  m : UInt32
  firstTokens : List UInt32
  deriving Repr

structure ProactiveTokenization where
  concept : String
  timestamp : String
  semanticAxis : SemanticAxisResult
  cacheKey : String
  qminskyParams : QMinskyParamsResult
  provenance : String
  tokenizeResult : TokenizeResult
  deriving Repr

def gematriaValue (ch : Char) : UInt32 := gematriaMap ch

def tokenize (text : String) : TokenizeResult :=
  let tokens : List UInt32 := text.toList.map gematriaValue
  let reduced : List UInt8 := tokens.map (fun t : UInt32 => (t % 5 : UInt32).toUInt8)
  ⟨tokens, reduced, tokens.length⟩

def mod3Axis (tokens : List UInt32) : List UInt8 :=
  tokens.map (fun t : UInt32 => (t % 3 : UInt32).toUInt8)

def countAxes (mod3Tokens : List UInt8) : List (UInt8 × Nat) :=
  let count0 := (mod3Tokens.filter (fun x => x = 0)).length
  let count1 := (mod3Tokens.filter (fun x => x = 1)).length
  let count2 := (mod3Tokens.filter (fun x => x = 2)).length
  [((0 : UInt8), count0), ((1 : UInt8), count1), ((2 : UInt8), count2)]

def getCount (counts : List (UInt8 × Nat)) (axis : UInt8) : Nat :=
  let findFn : UInt8 × Nat → Bool := fun p => p.1 = axis
  let mapFn : UInt8 × Nat → Nat := fun p => p.2
  ((counts.find? findFn).map mapFn).getD 0

def getDominantAxis (counts : List (UInt8 × Nat)) : (UInt8 × String) :=
  let axes : List UInt8 := [(0 : UInt8), (1 : UInt8), (2 : UInt8)]
  let dominant : UInt8 :=
    axes.foldl (fun (best : UInt8) (axis : UInt8) =>
      let count : Nat := getCount counts axis
      let bestCount : Nat := getCount counts best
      if count > bestCount || (count = bestCount && axis < best) then axis else best) (0 : UInt8)
  (dominant, mod3AxisName dominant)

def semanticAxis (text : String) : SemanticAxisResult :=
  let result := tokenize text
  let rawTokens := result.tokens
  let mod3Tokens := mod3Axis rawTokens
  let counts := countAxes mod3Tokens
  let (dominantAxis, dominantAxisName) := getDominantAxis counts
  let stasisCount : Nat := getCount counts (0 : UInt8)
  let fluxCount : Nat := getCount counts (1 : UInt8)
  let synthesisCount : Nat := getCount counts (2 : UInt8)
  ⟨text, rawTokens, mod3Tokens, counts, dominantAxis, dominantAxisName, stasisCount, fluxCount, synthesisCount⟩

def cacheKey (text : String) (prefixLength : Option Nat) : String :=
  let result := tokenize text
  let prefixLen := prefixLength.getD 10
  let prefixLen' := min prefixLen result.tokens.length
  let mapFn : UInt32 → String := fun t => (t.toNat).repr
  let strings : List String := (result.tokens.take prefixLen').map mapFn
  strings.foldl (fun acc s => if acc = "" then s else acc ++ "." ++ s) ""

def qminskyParams (text : String) (nLevels : Nat) : QMinskyParamsResult :=
  let result := tokenize text
  let raw := result.tokens
  let k : UInt32 := if raw.length > 0 then (Nat.mod (raw.head!).toNat nLevels).toUInt32 else 0
  let m : UInt32 := if raw.length > 1 then (Nat.mod (raw.get! 1).toNat nLevels).toUInt32 else 1
  ⟨text, nLevels, k, m, raw.take 5⟩

def proactiveTokenize (concept : String) : ProactiveTokenization :=
  let nl : Nat := 256
  let timestamp : String := "2024-01-01T00:00:00.000Z"
  ⟨concept, timestamp, semanticAxis concept, cacheKey concept none, qminskyParams concept nl, "FALLBACK", tokenize concept⟩