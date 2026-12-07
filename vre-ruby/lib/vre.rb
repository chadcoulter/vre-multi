#!/usr/bin/env ruby
# frozen_string_literal: true

# VRE (Verification & Reasoning Engine) - Ruby Implementation
# Gematria tokenization and semantic analysis for quantum computing

require 'openssl'
require 'time'
require 'unicode_normalize/normalize'

module VRE
  # English gematria mapping
  # A=1..Z=26 with k=20, l=30, m=40, n=50, o=60, p=70, q=80, r=90, s=100, t=200, u=21, v=22, w=23, x=24, y=25, z=26, space=0
  GEMATRIA_MAP = {
    'a' => 1, 'b' => 2, 'c' => 3, 'd' => 4, 'e' => 5, 'f' => 6, 'g' => 7, 'h' => 8, 'i' => 9, 'j' => 10,
    'k' => 20, 'l' => 30, 'm' => 40, 'n' => 50, 'o' => 60, 'p' => 70, 'q' => 80, 'r' => 90, 's' => 100,
    't' => 200, 'u' => 21, 'v' => 22, 'w' => 23, 'x' => 24, 'y' => 25, 'z' => 26,
    ' ' => 0, "\n" => 0, "\t" => 0
  }.freeze

  MOD3_AXIS_NAMES = {
    0 => 'Stasis',
    1 => 'Flux',
    2 => 'Synthesis'
  }.freeze

  # Tokenize result structure
  TokenizeResult = Struct.new(:tokens, :reduced, :count, keyword_init: true)

  # Reduced-only result
  ReducedResult = Struct.new(:reduced, :count, keyword_init: true)

  # Semantic axis result
  SemanticAxisResult = Struct.new(
    :text, :raw_tokens, :mod3_tokens, :bucket_counts,
    :dominant_axis, :dominant_axis_name,
    :stasis_count, :flux_count, :synthesis_count,
    keyword_init: true
  )

  # Q-Minsky parameters
  QMinskyParamsResult = Struct.new(
    :text, :n_levels, :k, :m, :first_tokens,
    keyword_init: true
  )

  # Proactive tokenization result
  ProactiveTokenization = Struct.new(
    :concept, :timestamp, :semantic_axis, :cache_key,
    :hmac_cache_key, :qminsky_params, :qminsky_full,
    :provenance, :tokenize_result,
    keyword_init: true
  )

  module_function

  # Get gematria value for a character (case-insensitive)
  def gematria_value(ch)
    GEMATRIA_MAP[ch.downcase(:ascii)] || 0
  end

  # Tokenize text using English gematria mapping
  def tokenize(text)
    tokens = []
    reduced = []

    text.each_char do |ch|
      val = gematria_value(ch)
      tokens << val
      reduced << (val % 5)
    end

    TokenizeResult.new(
      tokens: tokens,
      reduced: reduced,
      count: tokens.size
    )
  end

  # Quick standalone tokenization (no caching)
  def tokenize_fallback(text)
    text.each_char.map { |ch| gematria_value(ch) }
  end

  # Reduced-only tokenization (mod-5 buckets)
  def tokenize_reduced(text)
    result = tokenize(text)
    ReducedResult.new(
      reduced: result.reduced,
      count: result.count
    )
  end

  # Compute mod-3 semantic axis classification for a concept
  def semantic_axis(text)
    result = tokenize(text)
    raw_tokens = result.tokens

    mod3_tokens = raw_tokens.map { |t| t % 3 }

    counts = Hash.new(0)
    mod3_tokens.each { |m| counts[m] += 1 }

    # Deterministic tie-breaking: Stasis(0) > Flux(1) > Synthesis(2)
    dominant_axis = 0
    max_count = -1
    (0..2).each do |axis|
      count = counts[axis]
      if count > max_count || (count == max_count && axis < dominant_axis)
        max_count = count
        dominant_axis = axis
      end
    end

    SemanticAxisResult.new(
      text: text,
      raw_tokens: raw_tokens,
      mod3_tokens: mod3_tokens,
      bucket_counts: counts,
      dominant_axis: dominant_axis,
      dominant_axis_name: MOD3_AXIS_NAMES[dominant_axis],
      stasis_count: counts[0] || 0,
      flux_count: counts[1] || 0,
      synthesis_count: counts[2] || 0
    )
  end

  # Compute mod-3 axis for a list of tokens
  def mod3_axis(tokens)
    tokens.map { |t| t % 3 }
  end

  # Get dominant axis from tokens
  def dominant_axis(tokens)
    mod3 = mod3_axis(tokens)
    counts = Hash.new(0)
    mod3.each { |m| counts[m] += 1 }

    dominant = 0
    max_count = -1
    (0..2).each do |axis|
      count = counts[axis]
      if count > max_count || (count == max_count && axis < dominant)
        max_count = count
        dominant = axis
      end
    end

    [dominant, MOD3_AXIS_NAMES[dominant]]
  end

  # Generate deterministic cache key from raw tokens (join with '.')
  def cache_key(text, prefix_length = nil)
    result = tokenize(text)
    prefix_len = prefix_length || 10
    prefix_len = [prefix_len, result.tokens.size].min

    result.tokens.first(prefix_len).map(&:to_s).join('.')
  end

  # Generate cache key from token list
  def cache_key_from_tokens(tokens, prefix_length = nil)
    prefix_len = prefix_length || 10
    prefix_len = [prefix_len, tokens.size].min

    tokens.first(prefix_len).map(&:to_s).join('.')
  end

  # Derive Q-Minsky register parameters from gematria tokens
  # k = tokens[0] % n_levels (cinc increment)
  # m = tokens[1] % n_levels (prep state)
  def qminsky_params(text, n_levels)
    result = tokenize(text)
    raw = result.tokens

    k = raw.empty? ? 0 : raw[0] % n_levels
    m = raw.size < 2 ? 1 % n_levels : raw[1] % n_levels

    QMinskyParamsResult.new(
      text: text,
      n_levels: n_levels,
      k: k,
      m: m,
      first_tokens: raw.first(5)
    )
  end

  # Derive Q-Minsky params from pre-computed tokens
  def qminsky_params_from_tokens(tokens, n_levels)
    k = tokens.empty? ? 0 : tokens[0] % n_levels
    m = tokens.size < 2 ? 1 % n_levels : tokens[1] % n_levels

    QMinskyParamsResult.new(
      text: 'from_tokens',
      n_levels: n_levels,
      k: k,
      m: m,
      first_tokens: tokens.first(5)
    )
  end

  # Proactive reasoning tokenization (required at each reasoning step)
  def proactive_tokenize(concept)
    proactive_tokenize_with_options(concept, nil)
  end

  # Proactive tokenization with custom n_levels
  def proactive_tokenize_with_options(concept, n_levels = nil)
    nl = n_levels || 256

    # Generate ISO 8601 timestamp
    timestamp = Time.now.utc.iso8601(3)

    ProactiveTokenization.new(
      concept: concept,
      timestamp: timestamp,
      semantic_axis: semantic_axis(concept),
      cache_key: cache_key(concept),
      qminsky_params: qminsky_params(concept, nl),
      provenance: 'FALLBACK',
      tokenize_result: tokenize(concept)
    )
  end

  # Batch proactive tokenization
  def batch_proactive_tokenize(concepts, n_levels = nil)
    concepts.map { |c| proactive_tokenize_with_options(c, n_levels) }
  end

  # ──────────────────────────────────────────────────────────────────────────────
  # P0 SECURE FOUNDATION
  # ──────────────────────────────────────────────────────────────────────────────

  # Normalize input: NFC normalization + strip control chars (keep \n, \t)
  def normalize_input(text)
    # NFC normalization
    normalized = text.unicode_normalize(:nfc)
    
    # Strip control characters except newline and tab
    result = []
    normalized.each_char do |ch|
      if ch == "\n" || ch == "\t"
        result << ch
      elsif ch.ord >= 32 || ch == "\n" || ch == "\t"  # Keep printable + \n + \t
        result << ch
      end
    end
    result.join
  end

  # SplitMix64 pseudo-random number generator
  # Returns next 64-bit value in sequence
  def splitmix64(seed)
    z = (seed + 0x9e3779b97f4a7c15) & 0xFFFFFFFFFFFFFFFF
    z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9 & 0xFFFFFFFFFFFFFFFF
    z = (z ^ (z >> 27)) * 0x94d049bb133111eb & 0xFFFFFFFFFFFFFFFF
    z = z ^ (z >> 31)
    z & 0xFFFFFFFFFFFFFFFF
  end

  # HMAC-BLAKE2b cache key from FULL token sequence
  def hmac_cache_key(tokens, secret)
    # Serialize tokens as big-endian u32
    data = tokens.map { |t| [t].pack('N') }.join
    
    # HMAC-BLAKE2b
    mac = OpenSSL::HMAC.digest('BLAKE2b512', secret, data)
    mac.unpack1('H*')
  end

  # HMAC cache key from text
  def hmac_cache_key_from_text(text, secret)
    tokens = tokenize_fallback(text)
    hmac_cache_key(tokens, secret)
  end

  # Q-Minsky params using SplitMix64 over ALL tokens
  def qminsky_params_full(text, n_levels = 256)
    result = tokenize(text)
    raw = result.tokens
    
    if raw.empty?
      return [0, 1 % n_levels]
    end
    
    # Seed from all tokens
    seed = raw.sum & 0xFFFFFFFFFFFFFFFF
    
    # First SplitMix64 output
    rng1 = splitmix64(seed)
    k = rng1 % n_levels
    
    # Second SplitMix64 output
    rng2 = splitmix64((seed + 1) & 0xFFFFFFFFFFFFFFFF)
    m = rng2 % n_levels
    
    [k, m]
  end

  # Q-Minsky params full struct
  def qminsky_params_full_struct(text, n_levels = 256)
    result = tokenize(text)
    raw = result.tokens
    k, m = qminsky_params_full_raw(raw, n_levels)
    
    QMinskyParamsResult.new(
      text: text,
      n_levels: n_levels,
      k: k,
      m: m,
      first_tokens: raw.first(5)
    )
  end

  # Q-Minsky params from raw tokens (full sequence)
  def qminsky_params_full_raw(tokens, n_levels = 256)
    if tokens.empty?
      return [0, 1 % n_levels]
    end
    
    # Seed from all tokens
    seed = tokens.sum & 0xFFFFFFFFFFFFFFFF
    
    # First SplitMix64 output
    rng1 = splitmix64(seed)
    k = rng1 % n_levels
    
    # Second SplitMix64 output
    rng2 = splitmix64((seed + 1) & 0xFFFFFFFFFFFFFFFF)
    m = rng2 % n_levels
    
    [k, m]
  end

  # Q-Minsky params from tokens (full sequence)
  def qminsky_params_from_tokens_full(tokens, n_levels = 256)
    k, m = qminsky_params_full_raw(tokens, n_levels)
    
    QMinskyParamsResult.new(
      text: 'from_tokens',
      n_levels: n_levels,
      k: k,
      m: m,
      first_tokens: tokens.first(5)
    )
  end

  # Proactive tokenization with full P0 features
  def proactive_tokenize_with_full(concept, n_levels = nil, secret = nil)
    nl = n_levels || 256
    secret ||= "default-secret-change-in-production".b
    
    # Generate ISO 8601 timestamp
    timestamp = Time.now.utc.iso8601(3)
    
    # Tokenize
    tokenize_result = tokenize(concept)
    
    # Semantic axis
    semantic_axis_result = semantic_axis(concept)
    
    # Legacy cache key
    cache_key_result = cache_key(concept)
    
    # HMAC cache key
    hmac_key = hmac_cache_key_from_text(concept, secret)
    
    # Legacy Q-Minsky params
    qminsky_params_result = qminsky_params(concept, nl)
    
    # Full Q-Minsky params
    k, m = qminsky_params_full_raw(tokenize_result.tokens, nl)
    qminsky_full = QMinskyParamsResult.new(
      text: concept,
      n_levels: nl,
      k: k,
      m: m,
      first_tokens: tokenize_result.tokens.first(5)
    )
    
    ProactiveTokenization.new(
      concept: concept,
      timestamp: timestamp,
      semantic_axis: semantic_axis_result,
      cache_key: cache_key_result,
      hmac_cache_key: hmac_key,
      qminsky_params: qminsky_params_result,
      qminsky_full: qminsky_full,
      provenance: 'FALLBACK',
      tokenize_result: tokenize_result
    )
  end
end

require_relative 'vre/phase3'