#!/usr/bin/env ruby
# frozen_string_literal: true

# VRE Test Suite - Ruby Validator
# Validates VRE Ruby implementation against test vectors

require 'json'
require 'pathname'
require_relative '../lib/vre'

class VREValidator
  def initialize(test_vectors_path)
    @test_data = JSON.parse(File.read(test_vectors_path))
    @all_passed = true
    @total_tests = 0
    @passed_tests = 0
  end

  def run
    puts '=' * 60
    puts 'VRE Test Suite - Ruby Validator'
    puts '=' * 60

    # Test basic tokenization and semantic axis
    @test_data['test_vectors'].each do |tc|
      @total_tests += 4
      puts "\nTesting: #{tc['name']}"

      # Tokenize
      test_tokenize(tc)

      # Semantic axis
      test_semantic_axis(tc)

      # Cache key
      test_cache_key(tc)

      # Proactive
      test_proactive(tc)
    end

    # Test Q-Minsky params
    @test_data['qminsky_params_tests'].each do |tc|
      @total_tests += 1
      puts "\nTesting Q-Minsky: #{tc['name']}"
      test_qminsky_params(tc)
    end

    puts "\n#{'=' * 60}"
    puts "Results: #{@passed_tests}/#{@total_tests} tests passed"
    puts '=' * 60

    exit(1) unless @all_passed
  end

  private

  def test_tokenize(tc)
    result = VRE.tokenize(tc['input'])
    expected = tc['expected']
    errors = []

    errors << "tokens mismatch: got #{result.tokens}, expected #{expected['tokens']}" unless result.tokens == expected['tokens']
    errors << "count mismatch: got #{result.count}, expected #{expected['count']}" unless result.count == expected['count']
    errors << "reduced mismatch: got #{result.reduced}, expected #{expected['reduced_mod5']}" unless result.reduced == expected['reduced_mod5']

    if errors.empty?
      puts '  ✅ tokenize'
      @passed_tests += 1
    else
      puts "  ❌ tokenize: #{errors.join('; ')}"
      @all_passed = false
    end
  end

  def test_semantic_axis(tc)
    axis = VRE.semantic_axis(tc['input'])
    expected = tc['expected']
    errors = []

    errors << "dominant_axis mismatch: got #{axis.dominant_axis}, expected #{expected['dominant_axis']}" unless axis.dominant_axis == expected['dominant_axis']
    errors << "dominant_axis_name mismatch: got #{axis.dominant_axis_name}, expected #{expected['dominant_axis_name']}" unless axis.dominant_axis_name == expected['dominant_axis_name']
    errors << "mod3_tokens mismatch: got #{axis.mod3_tokens}, expected #{expected['mod3']}" unless axis.mod3_tokens == expected['mod3']

    # Compare counts for each axis (0, 1, 2)
    %w[0 1 2].each do |axis_key|
      expected_count = expected['counts'][axis_key] || 0
      actual_count = axis.bucket_counts[axis_key.to_i] || 0
      next if expected_count == actual_count

      errors << "bucket_counts[#{axis_key}] mismatch: got #{actual_count}, expected #{expected_count}"
    end

    if errors.empty?
      puts '  ✅ semantic_axis'
      @passed_tests += 1
    else
      puts "  ❌ semantic_axis: #{errors.join('; ')}"
      @all_passed = false
    end
  end

  def test_cache_key(tc)
    cache = VRE.cache_key(tc['input'])
    expected = tc['expected']['cache_key']

    if cache == expected
      puts '  ✅ cache_key'
      @passed_tests += 1
    else
      puts "  ❌ cache_key: got '#{cache}', expected '#{expected}'"
      @all_passed = false
    end
  end

  def test_proactive(tc)
    proactive = VRE.proactive_tokenize(tc['input'])
    expected = tc['expected']
    errors = []

    errors << "concept mismatch: got '#{proactive.concept}', expected '#{tc['input']}'" unless proactive.concept == tc['input']
    errors << "provenance mismatch: got '#{proactive.provenance}', expected 'FALLBACK'" unless proactive.provenance == 'FALLBACK'
    errors << 'semantic axis mismatch in proactive' unless proactive.semantic_axis.dominant_axis == expected['dominant_axis']
    errors << "cache_key mismatch in proactive: got '#{proactive.cache_key}', expected '#{expected['cache_key']}'" unless proactive.cache_key == expected['cache_key']

    if errors.empty?
      puts '  ✅ proactive'
      @passed_tests += 1
    else
      puts "  ❌ proactive: #{errors.join('; ')}"
      @all_passed = false
    end
  end

  def test_qminsky_params(tc)
    params = VRE.qminsky_params(tc['input'], tc['n_levels'])
    expected = tc['expected']
    errors = []

    errors << "k mismatch: got #{params.k}, expected #{expected['k']}" unless params.k == expected['k']
    errors << "m mismatch: got #{params.m}, expected #{expected['m']}" unless params.m == expected['m']

    if errors.empty?
      puts '  ✅ qminsky_params'
      @passed_tests += 1
    else
      puts "  ❌ qminsky_params: #{errors.join('; ')}"
      @all_passed = false
    end
  end
end

# Find test_vectors.json
test_vectors_paths = [
  Pathname.new(__FILE__).dirname.join('..', '..', 'vre-test-suite', 'test_vectors.json'),
  Pathname.new('/home/ccoulter/.hermes/cache/scratch/vre-test-suite/test_vectors.json')
]

test_vectors_path = test_vectors_paths.find { |p| p.exist? }

unless test_vectors_path
  puts 'Error: test_vectors.json not found'
  exit 1
end

VREValidator.new(test_vectors_path).run