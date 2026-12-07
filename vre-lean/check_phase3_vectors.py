"""Check Go fixture routes and reasons against the compiled Lean model."""
import json
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent
rows = json.loads((ROOT.parent / "vre-test-suite/phase3_vectors.json").read_text())
reasons = dict(input_limit="inputLimit", cancelled="cancelled", classifier_missing="missing",
               classifier_cancelled="late", classifier_error="failed", safety_denied="denied",
               safety_unknown="unknown", all_checks_passed="native", insufficient_confidence="fallback")
replies = dict(allow="(.answered .allow)", deny="(.answered .deny)", unknown="(.answered .unknown)",
               missing=".missing", error=".failed", cancelled="(.answered .unknown)")
lines = ["import Phase3", "open VRE.Phase3"]
for row in rows:
    q = row["Confidence"]
    c = q["Coverage"]
    stability = q["Stability"]
    assert stability in (0, 0.5, 1)
    flags = [q["TypeCoherent"], stability >= 0.5, stability == 1, q["WithinBudget"], q["SupportedInput"]]
    m = "⟨%d, %d, by decide, %s⟩" % (c["Consumed"], c["Total"], ", ".join(str(b).lower() for b in flags))
    size = len(row["Text"].encode()) * row["Repeat"]
    mode = row["Classifier"]
    gate = f"gate {size} {str(mode != 'cancelled').lower()} true {replies[mode]} {m}"
    lines.append(f"example : {gate} = .{reasons[row['Reason']]} ∧ ({gate}).route = .{row['Route']} := by decide")
assert rows, "empty parity fixture"
subprocess.run(["lake", "env", "lean", "-DwarningAsError=true", "--stdin"], cwd=ROOT,
               input="\n".join(lines), text=True, check=True)
print(f"Lean matched route and reason for {len(rows)} Go fixture rows.")
