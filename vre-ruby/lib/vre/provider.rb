# frozen_string_literal: true
require_relative 'runtime'
require 'socket'
require 'ipaddr'
require 'uri'
require 'strscan'

module VRE
  module Phase4
    class ConfigError < StandardError; end
    class Rejected < StandardError; end

    # HTTP/1.1, one direct connection per request. Bound lines before parsing,
    # including an unterminated header or chunk extension from a broken peer.
    class Reply
      MAX_BODY = 1 << 20
      MAX_HEADER = 32 << 10
      STRING = /"(?:[^"\\\x00-\x1f]++|\\(?:["\\\/bfnrt]|u[0-9a-fA-F]{4}))*+"/
      OBJECT = /\A[ \r\t\n]*\{[ \r\t\n]*(#{STRING})[ \r\t\n]*:[ \r\t\n]*(#{STRING})[ \r\t\n]*\}[ \r\t\n]*\z/
      TOKEN = /[!#$%&'*+.^_`|~A-Za-z0-9-]+/
      MEDIA = /\Aapplication\/json(?:[ \t]*;[ \t]*#{TOKEN}=(?:#{TOKEN}|"(?:[^"\\\r\n]|\\[^\r\n])*"))*[ \t]*;?\z/i

      def initialize(io)
        @io, @buf, @budget = io, ''.b, MAX_HEADER
      end

      def value(field)
        status = line
        raise Rejected unless /\AHTTP\/1\.[01] 200(?: |\z)/.match?(status)
        h = headers
        raise Rejected unless MEDIA.match?(h.fetch('content-type'))
        if h.key?('transfer-encoding')
          raise Rejected unless !h.key?('content-length') && h['transfer-encoding'].downcase == 'chunked'
          data = chunks
        elsif h.key?('content-length')
          length = h['content-length']
          raise Rejected unless /\A[0-9]+\z/.match?(length) && length.to_i <= MAX_BODY
          data = take(length.to_i)
        else
          data = @buf
          begin
            loop do
              data << @io.readpartial(16384)
              raise Rejected if data.bytesize > MAX_BODY
            end
          rescue EOFError
            # A close-delimited response is complete at EOF.
          end
        end
        data.force_encoding(Encoding::UTF_8)
        m = OBJECT.match(data) if data.valid_encoding?
        raise Rejected unless m && JSON.parse(m[1]) == field
        JSON.parse(m[2])
      end

      private

      def line
        until (i = @buf.index("\r\n"))
          raise Rejected if @buf.bytesize >= @budget
          @buf << @io.readpartial(16384)
        end
        @budget -= i + 2
        raise Rejected if @budget.negative?
        @buf.slice!(0, i + 2).byteslice(0, i)
      end

      def headers
        out = {}
        until (s = line).empty?
          m = /\A(#{TOKEN}):[ \t]*([^\r\n\x00]*)\z/.match(s) or raise Rejected
          k = m[1].downcase
          raise Rejected if out.key?(k) && %w[content-length transfer-encoding content-type].include?(k)
          out[k] = m[2].rstrip
        end
        out
      end

      def take(n)
        out = @buf.slice!(0, n)
        out << @io.readpartial([16384, n - out.bytesize].min) while out.bytesize < n
        out
      end

      def chunks
        out = ''.b
        loop do
          @budget = MAX_HEADER
          m = /\A([0-9a-fA-F]+)(?:;[^\r\n]*)?\z/.match(line) or raise Rejected
          n = m[1].hex
          break if n.zero?
          raise Rejected if n > MAX_BODY - out.bytesize
          out << take(n)
          raise Rejected unless take(2) == "\r\n"
        end
        headers
        out
      end
    end

    class Endpoint
      def initialize(raw, tokens, timeout)
        uri = URI.parse(raw)
        raise ConfigError unless uri.is_a?(URI::HTTP) && uri.hostname && !uri.hostname.empty? && !uri.userinfo && !raw.match?(/[?#]/) && !raw.split('/',4)[2].to_s.include?('@')
        unless uri.scheme == 'https'
          ip = IPAddr.new(uri.hostname)
          raise ConfigError unless ip.native.loopback?
        end
        raise ConfigError unless (1..65535).cover?(uri.port)
        @uri = uri
        @tokens = tokens.split(',', -1)
        raise ConfigError unless @tokens.all? { |t| /\A[A-Za-z0-9._~+\/-]+=*\z/.match?(t) }
        @cursor, @lock, @timeout = 0, Mutex.new, timeout
      rescue URI::Error, IPAddr::Error, ArgumentError, ConfigError
        raise ConfigError, 'invalid provider endpoint or credential pool', cause: nil
      end

      def inspect = '#<Endpoint [redacted]>'

      def classify(ctx, input)
        case post(ctx, {input: Phase3.rune_text(input)}, 'verdict')
        when 'allow' then SAFETY_ALLOW
        when 'deny' then SAFETY_DENY
        else raise Rejected
        end
      end

      def call(ctx, history, input)
        turns = history.map { |m| {input: Phase3.rune_text(m[:input]), output: Phase3.rune_text(m[:output]), axis: m[:axis]} }
        output = post(ctx, {input: Phase3.rune_text(input), history: turns}, 'output')
        raise Rejected unless /[^[:space:]]/.match?(output)
        output
      end

      private

      def post(ctx, payload, field)
        raise Rejected if !ctx || ctx.cancelled?
        deadline = [GateContext.now + @timeout, ctx.deadline].compact.min
        token = @lock.synchronize do
          unless @tokens.empty?
            t = @tokens[@cursor]
            @cursor = (@cursor + 1) % @tokens.size
            t
          end
        end
        worker = Thread.new do
          Thread.current.report_on_exception = false
          raise Rejected if ctx.cancelled? || GateContext.now >= deadline
          exchange(Phase4.json(payload), token, field, deadline)
        end
        until worker.join([[deadline - GateContext.now, 0].max, 0.01].min)
          raise Rejected if ctx.cancelled? || GateContext.now >= deadline
        end
        raise Rejected if ctx.cancelled? || GateContext.now >= deadline
        worker.value
      rescue StandardError
        raise Rejected, 'provider request failed', cause: nil
      ensure
        worker&.kill
        worker&.join rescue nil
      end

      def exchange(data, token, field, deadline)
        tcp = Socket.tcp(@uri.hostname, @uri.port, connect_timeout: [5, deadline - GateContext.now].min)
        io = tcp
        if @uri.scheme == 'https'
          tls = OpenSSL::SSL::SSLContext.new
          tls.set_params(verify_mode: OpenSSL::SSL::VERIFY_PEER, verify_hostname: true)
          io = OpenSSL::SSL::SSLSocket.new(tcp, tls)
          io.hostname = @uri.hostname
          io.connect
          io.post_connection_check(@uri.hostname)
        end
        path = @uri.request_uri
        host = @uri.host
        host += ":#{@uri.port}" if @uri.port != @uri.default_port
        io.write("POST #{path} HTTP/1.1\r\nHost: #{host}\r\nContent-Type: application/json\r\nAccept: application/json\r\nConnection: close\r\nContent-Length: #{data.bytesize}\r\n")
        io.write("Authorization: Bearer #{token}\r\n") if token
        io.write("\r\n")
        io.write(data)
        Reply.new(io).value(field)
      ensure
        tcp&.close
        io&.close unless io.equal?(tcp)
      end
    end

    class Config
      UNITS = {'h' => 3_600_000_000_000, 'm' => 60_000_000_000, 's' => 1_000_000_000,
               'ms' => 1_000_000, 'us' => 1000, 'µs' => 1000, 'μs' => 1000, 'ns' => 1}.freeze
      def self.duration(raw)
        scan = StringScanner.new(raw)
        scan.scan(/\+/)
        ns = 0
        until scan.eos?
          m = scan.scan(/(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:ms|[uµμn]s|[hms])/)
          raise ConfigError, 'invalid HERMES_GO_TIMEOUT' unless m
          number, unit = m.split(/(?=[^0-9.])/, 2)
          ns += (Rational(number) * UNITS.fetch(unit)).floor
        end
        raise ConfigError, 'invalid HERMES_GO_TIMEOUT' unless (1..120_000_000_000).cover?(ns)
        ns.fdiv(1_000_000_000)
      end

      def self.runtime(env = ENV)
        timeout = duration(env.fetch('HERMES_GO_TIMEOUT', '10s'))
        opts = {}
        {history_limit: 64, context_limit: 16, cache_limit: 256}.each do |key, default|
          name = "HERMES_GO_#{key.to_s.upcase}"
          raw = env.fetch(name, default.to_s)
          raise ConfigError, "invalid #{name}" unless /\A\+?[0-9]+\z/.match?(raw) && (1..65536).cover?(raw.to_i)
          opts[key] = raw.to_i
        end
        {classifier: 'SAFETY', provider: 'REASONING'}.each do |key, name|
          prefix = "HERMES_GO_#{name}"
          url = env.fetch(prefix + '_URL', '')
          opts[key] = Endpoint.new(url, env.fetch(prefix + '_TOKENS', ''), timeout) unless url.empty?
        end
        Runtime.new(**opts)
      end
    end
  end
end
