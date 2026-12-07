#!/usr/bin/env python3
"""
VRE Test Suite - Python Validator
Validates photonic-vre Python package against test vectors.
"""
import json
import sys
from pathlib import Path

# Add the photonic-vre package to path
sys.path.insert(0, str(Path(__file__).parent.parent / "photonic-vre"))

from photonic_vre import VREGematriaInterface

def load_test_vectors():
    import os
    with open(os.environ.get("VRE_TEST_VECTORS", Path(__file__).parent / "test_vectors.json")) as f:
        return json.load(f)

def test_tokenize(vre, test_case):
    """Test basic tokenization"""
    result = vre.tokenize(test_case["input"])
    expected = test_case["expected"]
    
    errors = []
    if result["tokens"] != expected["tokens"]:
        errors.append(f"tokens mismatch: got {result['tokens']}, expected {expected['tokens']}")
    if result["count"] != expected["count"]:
        errors.append(f"count mismatch: got {result['count']}, expected {expected['count']}")
    if result["reduced"] != expected.get("reduced_mod5", []):
        errors.append(f"reduced mismatch: got {result['reduced']}, expected {expected.get('reduced_mod5', [])}")
    
    return errors

def test_semantic_axis(vre, test_case):
    """Test semantic axis classification"""
    axis = vre.semantic_axis(test_case["input"])
    expected = test_case["expected"]
    
    errors = []
    if axis["dominant_axis"] != expected["dominant_axis"]:
        errors.append(f"dominant_axis mismatch: got {axis['dominant_axis']}, expected {expected['dominant_axis']}")
    if axis["dominant_axis_name"] != expected["dominant_axis_name"]:
        errors.append(f"dominant_axis_name mismatch: got {axis['dominant_axis_name']}, expected {expected['dominant_axis_name']}")
    if axis["mod3_tokens"] != expected["mod3"]:
        errors.append(f"mod3_tokens mismatch: got {axis['mod3_tokens']}, expected {expected['mod3']}")
    # Compare counts - Python uses int keys, JSON has string keys
    for axis_key in ["0", "1", "2"]:
        expected_count = expected["counts"].get(axis_key, 0)
        actual_count = axis["bucket_counts"].get(int(axis_key), 0)
        if expected_count != actual_count:
            errors.append(f"bucket_counts[{axis_key}] mismatch: got {actual_count}, expected {expected_count}")
    
    return errors

def test_cache_key(vre, test_case):
    """Test cache key generation"""
    cache = vre.cache_key(test_case["input"])
    expected = test_case["expected"]["cache_key"]
    
    errors = []
    if cache != expected:
        errors.append(f"cache_key mismatch: got '{cache}', expected '{expected}'")
    
    return errors

def test_qminsky_params(vre, test_case):
    """Test Q-Minsky parameter derivation"""
    params = vre.qminsky_params(test_case["input"], test_case["n_levels"])
    expected = test_case["expected"]
    
    errors = []
    if params["k"] != expected["k"]:
        errors.append(f"k mismatch: got {params['k']}, expected {expected['k']}")
    if params["m"] != expected["m"]:
        errors.append(f"m mismatch: got {params['m']}, expected {expected['m']}")
    
    return errors

def test_proactive_tokenize(vre, test_case):
    """Test proactive tokenization (structure only, not timestamp)"""
    proactive = vre.proactive_tokenize(test_case["input"])
    
    errors = []
    if proactive["concept"] != test_case["input"]:
        errors.append(f"concept mismatch: got '{proactive['concept']}', expected '{test_case['input']}'")
    if proactive["provenance"] != "FALLBACK":
        errors.append(f"provenance mismatch: got '{proactive['provenance']}', expected 'FALLBACK'")
    if proactive["semantic_axis"]["dominant_axis"] != test_case["expected"]["dominant_axis"]:
        errors.append(f"semantic axis mismatch in proactive")
    if proactive["cache_key"] != test_case["expected"]["cache_key"]:
        errors.append(f"cache_key mismatch in proactive: got '{proactive['cache_key']}', expected '{test_case['expected']['cache_key']}'")
    
    return errors

def run_tests():
    test_data = load_test_vectors()
    vre = VREGematriaInterface(use_mcp=False)
    
    all_passed = True
    total_tests = 0
    passed_tests = 0
    
    print("=" * 60)
    print("VRE Test Suite - Python Validator")
    print("=" * 60)
    
    # Test basic tokenization and semantic axis
    for tc in test_data["test_vectors"]:
        total_tests += 4
        name = tc["name"]
        
        print(f"\nTesting: {name}")
        
        # Tokenize
        errors = test_tokenize(vre, tc)
        if errors:
            print(f"  ❌ tokenize: {'; '.join(errors)}")
            all_passed = False
        else:
            print(f"  ✅ tokenize")
            passed_tests += 1
        
        # Semantic axis
        errors = test_semantic_axis(vre, tc)
        if errors:
            print(f"  ❌ semantic_axis: {'; '.join(errors)}")
            all_passed = False
        else:
            print(f"  ✅ semantic_axis")
            passed_tests += 1
        
        # Cache key
        errors = test_cache_key(vre, tc)
        if errors:
            print(f"  ❌ cache_key: {'; '.join(errors)}")
            all_passed = False
        else:
            print(f"  ✅ cache_key")
            passed_tests += 1
        
        # Proactive
        errors = test_proactive_tokenize(vre, tc)
        if errors:
            print(f"  ❌ proactive: {'; '.join(errors)}")
            all_passed = False
        else:
            print(f"  ✅ proactive")
            passed_tests += 1
    
    # Test Q-Minsky params
    for tc in test_data.get("qminsky_params_tests", []):
        total_tests += 1
        name = tc["name"]
        
        print(f"\nTesting Q-Minsky: {name}")
        errors = test_qminsky_params(vre, tc)
        if errors:
            print(f"  ❌ qminsky_params: {'; '.join(errors)}")
            all_passed = False
        else:
            print(f"  ✅ qminsky_params")
            passed_tests += 1
    
    print("\n" + "=" * 60)
    print(f"Results: {passed_tests}/{total_tests} tests passed")
    print("=" * 60)
    
    return all_passed

if __name__ == "__main__":
    success = run_tests()
    sys.exit(0 if success else 1)