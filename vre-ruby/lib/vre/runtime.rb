# frozen_string_literal: true
require_relative '../vre'
require 'json'

module VRE
  module Phase4
    def self.json(value)
      # Go's encoding/json escapes HTML and the two JavaScript line separators.
      JSON.generate(value).gsub(/[<>&\u2028\u2029]/) { |ch| '\\u%04x' % ch.ord }
    end

    class Registry
      INSPECT = lambda do |_ctx, input|
        raise ArgumentError if input.bytesize > 8192
        tokens = VRE.tokenize(Phase3.rune_text(input)).tokens
        axis, name = VRE.dominant_axis(tokens)
        Phase4.json(tokens: tokens, axis: axis, axis_name: name)
      end
      def initialize
        @entries = {}
        @lock = Mutex.new
      end

      def register(name, callable = nil, &block)
        install(name, callable || block, false)
      end

      def register_inspect
        install('inspect', INSPECT, true)
      end

      def cacheable?(name)
        @lock.synchronize { @entries[name]&.last == true }
      end

      def run(ctx, name, input)
        tool = @lock.synchronize { @entries.fetch(name).first }
        child = GateContext.new(parent: ctx, deadline: GateContext.now + 5)
        raise IOError if child.cancelled?
        output = tool.call(child, input)
        raise IOError if child.cancelled?
        output
      ensure
        child&.cancel
      end

      private

      def install(name, tool, builtin)
        raise ArgumentError unless /\A[a-z][a-z0-9_-]{0,63}\z/.match?(name) && tool.respond_to?(:call)
        @lock.synchronize do
          old = @entries[name]
          raise ArgumentError, 'tool already registered' if old && !(old.first.equal?(tool) && old.last == builtin)
          @entries[name] = [tool, builtin].freeze
        end
        self
      end
    end

    class Runtime
      def initialize(classifier: nil, provider: nil, registry: Registry.new.register_inspect,
                     history_limit: 64, context_limit: 16, cache_limit: 256)
        @classifier, @provider, @registry = classifier, provider, registry
        @history_limit, @context_limit, @cache_limit = history_limit, context_limit, cache_limit
        @history, @cache = [], {}
        @lock = Mutex.new
      end

      def self.select(history, axis, limit)
        return [] unless limit.positive?
        matching, other = history.each_index.partition { |i| history[i][:axis] == axis }
        chosen = matching.last(limit)
        history.values_at(*(chosen + other.last(limit - chosen.size)).sort)
      end

      def turn(ctx, input, tool = 'inspect')
        input = String.new(input).freeze
        tool = String.new(tool).freeze
        gate = VRE.proactive_tokenize_gated(ctx, input, @classifier)
        return blocked('cancelled') if !ctx || ctx.cancelled?
        return blocked(gate.reason) if gate.route == 'block'
        return blocked('invalid_gate') unless %w[vre llm].include?(gate.route) && gate.safety == SAFETY_ALLOW && gate.record
        until (locked = @lock.try_lock)
          return blocked('cancelled') if ctx.cancelled?
          sleep 0.005
        end
        return blocked('cancelled') if ctx.cancelled?
        axis = gate.record.semantic_axis.dominant_axis
        hit = false
        if gate.route == 'vre'
          return blocked('registry_missing') unless @registry
          tool = 'inspect' if tool.empty?
          cacheable = tool == 'inspect' && @cache_limit.positive? && @registry.cacheable?(tool)
          hit = cacheable && @cache.key?(input)
          output = hit ? @cache.fetch(input) : @registry.run(ctx, tool, input)
        else
          return blocked('provider_missing') unless @provider
          history = Runtime.select(@history, axis, @context_limit)
          output = @provider.call(ctx, history, input)
        end
        return blocked('cancelled') if ctx.cancelled?
        raise TypeError unless output.is_a?(String)
        output = String.new(output).freeze
        if cacheable && !hit
          @cache.shift if @cache.size >= @cache_limit
          @cache[input] = output
        end
        if @history_limit.positive?
          @history.shift if @history.size == @history_limit
          @history << {input: input, output: output, axis: axis}.freeze
        end
        {route: gate.route, reason: gate.reason, output: output, cache_hit: hit}
      rescue StandardError
        return blocked('cancelled') if !ctx || ctx.cancelled?
        blocked(gate&.route == 'llm' ? 'provider_error' : gate&.route == 'vre' ? 'tool_error' : 'invalid_gate')
      ensure
        @lock.unlock if locked
      end

      private

      def blocked(reason)
        {route: 'block', reason: reason, output: '', cache_hit: false}
      end
    end
  end
end
