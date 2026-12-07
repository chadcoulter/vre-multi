import VRE

/-- VRE Lean 4 Implementation - Test Vector Validator -/

def checkTest (text : String) (expectedTokens : List UInt32) (expectedDominant : UInt8) (expectedCounts : List (UInt8 × Nat)) (expectedCacheKey : String) (expectedFirstTokens : List UInt32) (expectedK : UInt32) (expectedM : UInt32) : Bool :=
  let tokens := tokenize text
  let axis := semanticAxis text
  let cache := cacheKey text none
  let qminsky := qminskyParams text 256
  tokens.tokens = expectedTokens && axis.dominantAxis = expectedDominant && axis.bucketCounts = expectedCounts && cache = expectedCacheKey && qminsky.firstTokens = expectedFirstTokens && qminsky.k = expectedK && qminsky.m = expectedM

def checkTest16 (text : String) (expectedTokens : List UInt32) (expectedDominant : UInt8) (expectedCounts : List (UInt8 × Nat)) (expectedCacheKey : String) (expectedFirstTokens : List UInt32) (expectedK : UInt32) (expectedM : UInt32) : Bool :=
  let tokens := tokenize text
  let axis := semanticAxis text
  let cache := cacheKey text none
  let qminsky := qminskyParams text 16
  tokens.tokens = expectedTokens && axis.dominantAxis = expectedDominant && axis.bucketCounts = expectedCounts && cache = expectedCacheKey && qminsky.firstTokens = expectedFirstTokens && qminsky.k = expectedK && qminsky.m = expectedM

def runTest (name : String) (test : Bool) : IO Unit := do
  if test then IO.println s!"✅ PASS: {name}" else IO.println s!"❌ FAIL: {name}"

def main : IO Unit := do
  IO.println "============================================================"
  IO.println "VRE Lean 4 Implementation - Test Vector Validator"
  IO.println "============================================================"
  
  -- n=256 tests
  let test1 := checkTest "hello world" [8, 5, 30, 30, 60, 0, 23, 60, 90, 30, 4] 0 [(0, 7), (1, 1), (2, 3)] "8.5.30.30.60.0.23.60.90.30" [8, 5, 30, 30, 60] 8 5
  runTest "hello world" test1
  
  let test2 := checkTest "quantum Fourier transform" [80, 21, 1, 50, 200, 21, 40, 0, 6, 60, 21, 90, 9, 5, 90, 0, 200, 90, 1, 50, 100, 6, 60, 90, 40] 0 [(0, 14), (1, 5), (2, 6)] "80.21.1.50.200.21.40.0.6.60" [80, 21, 1, 50, 200] 80 21
  runTest "quantum Fourier transform" test2
  
  let test3 := checkTest "phase estimation" [70, 8, 1, 100, 5, 0, 5, 100, 200, 9, 40, 1, 200, 9, 60, 50] 1 [(0, 4), (1, 6), (2, 6)] "70.8.1.100.5.0.5.100.200.9" [70, 8, 1, 100, 5] 70 8
  runTest "phase estimation" test3
  
  let test4 := checkTest "quantum teleportation" [80, 21, 1, 50, 200, 21, 40, 0, 200, 5, 30, 5, 70, 60, 90, 200, 1, 200, 9, 60, 50] 2 [(0, 8), (1, 4), (2, 9)] "80.21.1.50.200.21.40.0.200.5" [80, 21, 1, 50, 200] 80 21
  runTest "quantum teleportation" test4
  
  let test5 := checkTest "a" [1] 1 [(0, 0), (1, 1), (2, 0)] "1" [1] 1 1
  runTest "a" test5
  
  let test6 := checkTest "A" [1] 1 [(0, 0), (1, 1), (2, 0)] "1" [1] 1 1
  runTest "A" test6
  
  let test7 := checkTest "aa" [1, 1] 1 [(0, 0), (1, 2), (2, 0)] "1.1" [1, 1] 1 1
  runTest "aa" test7
  
  let test8 := checkTest "AbCd" [1, 2, 3, 4] 1 [(0, 1), (1, 2), (2, 1)] "1.2.3.4" [1, 2, 3, 4] 1 2
  runTest "AbCd" test8
  
  let test9 := checkTest "xyz" [24, 25, 26] 0 [(0, 1), (1, 1), (2, 1)] "24.25.26" [24, 25, 26] 24 25
  runTest "xyz" test9
  
  let test10 := checkTest "" [] 0 [(0, 0), (1, 0), (2, 0)] "" [] 0 1
  runTest "empty" test10
  
  let test11 := checkTest " " [0] 0 [(0, 1), (1, 0), (2, 0)] "0" [0] 0 1
  runTest "space" test11
  
  let test12 := checkTest "  " [0, 0] 0 [(0, 2), (1, 0), (2, 0)] "0.0" [0, 0] 0 0
  runTest "double space" test12
  
  -- n=16 test
  let test13 := checkTest "hello world" [8, 5, 30, 30, 60, 0, 23, 60, 90, 30, 4] 0 [(0, 7), (1, 1), (2, 3)] "8.5.30.30.60.0.23.60.90.30" [8, 5, 30, 30, 60] 8 5
  runTest "hello world (n=16)" test13
  
  IO.println "\n============================================================"
  IO.println "VRE Lean 4 Implementation - Test Vector Validator Complete"
  IO.println "============================================================"