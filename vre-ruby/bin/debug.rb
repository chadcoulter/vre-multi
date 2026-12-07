#!/usr/bin/env ruby
# frozen_string_literal: true

# VRE Ruby - Debug Output Example

require_relative '../lib/vre'

test_cases = [
  'hello world',
  'quantum Fourier transform',
  'phase estimation',
  'quantum teleportation'
]

puts 'RUBY IMPLEMENTATION OUTPUT'
puts '=' * 60

test_cases.each do |tc|
  result = VRE.tokenize(tc)
  axis = VRE.semantic_axis(tc)
  cache = VRE.cache_key(tc)
  proactive = VRE.proactive_tokenize(tc)

  puts "\n--- #{tc} ---"
  puts "  tokens: #{result.tokens}"
  puts "  reduced: #{result.reduced}"
  puts "  mod3: #{axis.mod3_tokens}"
  puts "  dominant: #{axis.dominant_axis} (#{axis.dominant_axis_name})"
  puts "  counts: #{axis.bucket_counts}"
  puts "  cache: #{cache}"
  puts "  proactive axis: #{proactive.semantic_axis.dominant_axis_name}"
  puts "  proactive cache: #{proactive.cache_key}"
end