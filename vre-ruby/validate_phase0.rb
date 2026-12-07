#!/usr/bin/env ruby
# frozen_string_literal: true

# Phase 0 Validator for Ruby VRE - runs test vectors from test_vectors.json

require 'json'
require_relative 'lib/vre'
require_relative 'lib/vre/phase1'

include VRE

def load_test_vectors
  path = ENV.fetch('VRE_TEST_VECTORS') { File.join(__dir__, '..', 'vre-test-suite', 'test_vectors.json') }
  JSON.parse(File.read(path))
end

def equal_array(a, b)
  return false if a.length != b.length
  a.each_with_index.all? { |v, i| v == b[i] }
end

def equal_hash_counts(h1, h2)
  return false if h1.keys != h2.keys
  h1.all? { |k, v| v == h2[k] }
end

def run_tokenize_test(input, expected)
  result = tokenize(input)
  errors = []
  
  errors << "tokens mismatch: got #{result.tokens}, expected #{expected['tokens']}" unless equal_array(result.tokens, expected['tokens'])
  errors << "count mismatch: got #{result.count}, expected #{expected['count']}" unless result.count == expected['count']
  errors << "reduced mismatch: got #{result.reduced}, expected #{expected['reduced_mod5']}" unless equal_array(result.reduced, expected['reduced_mod5'])
  
  errors
end

def run_semantic_axis_test(input, expected)
  axis = semantic_axis(input)
  errors = []
  
  errors << "dominant_axis mismatch: got #{axis.dominant_axis}, expected #{expected['dominant_axis']}" unless axis.dominant_axis == expected['dominant_axis']
  errors << "dominant_axis_name mismatch: got #{axis.dominant_axis_name}, expected #{expected['dominant_axis_name']}" unless axis.dominant_axis_name == expected['dominant_axis_name']
  errors << "mod3_tokens mismatch: got #{axis.mod3_tokens}, expected #{expected['mod3']}" unless equal_array(axis.mod3_tokens, expected['mod3'])
  
  # Compare counts for each axis (0, 1, 2)
  %w[0 1 2].each do |axis_key|
    expected_count = expected['counts'][axis_key]
    actual_count = axis.bucket_counts[axis_key.to_i]
    errors << "bucket_counts[#{axis_key}] mismatch: got #{actual_count}, expected #{expected_count}" unless expected_count == actual_count
  end
  
  errors
end

def run_cache_key_test(input, expected)
  cache = cache_key(input)
  if cache == expected['cache_key']
    []
  else
    ["cache_key: got '#{cache}', expected '#{expected['cache_key']}'"]
  end
end

def run_proactive_test(input, expected)
  proactive = proactive_tokenize(input)
  errors = []
  
  errors << "concept mismatch: got '#{proactive.concept}', expected '#{input}'" unless proactive.concept == input
  errors << "provenance mismatch: got '#{proactive.provenance}', expected 'FALLBACK'" unless proactive.provenance == 'FALLBACK'
  errors << "semantic axis mismatch in proactive" unless proactive.semantic_axis.dominant_axis == expected['dominant_axis']
  errors << "cache_key mismatch in proactive: got '#{proactive.cache_key}', expected '#{expected['cache_key']}'" unless proactive.cache_key == expected['cache_key']
  
  errors
end

def run_qminsky_test(input, n_levels, expected)
  params = qminsky_params(input, n_levels)
  errors = []
  
  errors << "k mismatch: got #{params.k}, expected #{expected['k']}" unless params.k == expected['k']
  errors << "m mismatch: got #{params.m}, expected #{expected['m']}" unless params.m == expected['m']
  
  errors
end

def main
  test_data = load_test_vectors
  
  puts "============================================================"
  puts "VRE Test Suite - Ruby Validator (Phase 0)"
  puts "============================================================"
  
  all_passed = true
  total_tests = 0
  passed_tests = 0
  
  # Test basic tokenization and semantic axis
  test_data['test_vectors'].each do |tc|
    total_tests += 4
    puts "\nTesting: #{tc['name']}"
    
    expected = tc['expected']
    
    # Tokenize
    errors = run_tokenize_test(tc['input'], expected)
    if errors.empty?
      puts "  ✅ tokenize"
      passed_tests += 1
    else
      puts "  ❌ tokenize: #{errors.join('; ')}"
      all_passed = false
    end
    
    # Semantic axis
    errors = run_semantic_axis_test(tc['input'], expected)
    if errors.empty?
      puts "  ✅ semantic_axis"
      passed_tests += 1
    else
      puts "  ❌ semantic_axis: #{errors.join('; ')}"
      all_passed = false
    end
    
    # Cache key
    errors = run_cache_key_test(tc['input'], expected)
    if errors.empty?
      puts "  ✅ cache_key"
      passed_tests += 1
    else
      puts "  ❌ cache_key: #{errors.join('; ')}"
      all_passed = false
    end
    
    # Proactive tokenize
    errors = run_proactive_test(tc['input'], expected)
    if errors.empty?
      puts "  ✅ proactive"
      passed_tests += 1
    else
      puts "  ❌ proactive: #{errors.join('; ')}"
      all_passed = false
    end
  end
  
  # Test Q-Minsky params
  test_data['qminsky_params_tests'].each do |tc|
    total_tests += 1
    puts "\nTesting Q-Minsky: #{tc['name']}"
    
    errors = run_qminsky_test(tc['input'], tc['n_levels'], tc['expected'])
    if errors.empty?
      puts "  ✅ qminsky_params"
      passed_tests += 1
    else
      puts "  ❌ qminsky_params: #{errors.join('; ')}"
      all_passed = false
    end
  end
  
  puts "\n============================================================"
  puts "Results: #{passed_tests}/#{total_tests} tests passed"
  puts "============================================================"
  
  exit(all_passed ? 0 : 1)
end

main