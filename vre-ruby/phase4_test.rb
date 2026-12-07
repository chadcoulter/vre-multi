# frozen_string_literal: true
require 'minitest/autorun'
require 'open3'
require 'stringio'
require_relative 'lib/vre/provider'

class Phase4Test < Minitest::Test
  P4 = VRE::Phase4
  CTX = -> { VRE::GateContext.new }
  ALLOW = ->(*) { VRE::SAFETY_ALLOW }
  INSPECT = '{"tokens":[1,1,1,1],"axis":1,"axis_name":"Flux"}'

  def cli(env, input, *args)
    cleared = ENV.keys.grep(/\AHERMES_GO_/).to_h { |k| [k, nil] }
    out, err, status = Open3.capture3(cleared.merge(env), RbConfig.ruby, File.join(__dir__, 'bin/hermes-vre'), *args, stdin_data: input)
    assert status.success?, err
    out.lines.map { |s| JSON.parse(s, symbolize_names: true) }
  end

  def with_server(handler)
    srv = TCPServer.new('127.0.0.1', 0)
    url = "http://127.0.0.1:#{srv.addr[1]}"
    server = Thread.new do
      loop do
        sock = srv.accept
        begin
          request = sock.gets
          headers = {}
          until (line = sock.gets).nil? || line == "\r\n"
            key, value = line.chomp.split(': ', 2)
            headers[key.downcase] = value
          end
          payload = JSON.parse(sock.read(headers.fetch('content-length').to_i), symbolize_names: true)
          body = handler.call(request, headers, payload)
          sock.write("HTTP/1.1 200 OK\r\nContent-Type: application/json; charset=utf-8\r\nContent-Length: #{body.bytesize}\r\n\r\n#{body}")
        ensure
          sock.close
        end
      end
    end
    yield url
  ensure
    server&.kill
    server&.value
    srv&.close
  end

  def test_cli_wire_transcript
    requests = []
    responder = lambda do |req, h, body|
      requests << [req, h['authorization'], body]
      assert_equal ['application/json'] * 2, h.values_at('accept', 'content-type')
      if req.start_with?('POST /safe ')
        JSON.generate(verdict: requests.size == 3 ? 'deny' : 'allow')
      else
        JSON.generate(output: '<&> reply')
      end
    end
    with_server(responder) do |url|
      env = {'HERMES_GO_SAFETY_URL'=>url+'/safe', 'HERMES_GO_REASONING_URL'=>url+'/model',
             'HERMES_GO_SAFETY_TOKENS'=>'alpha,beta', 'HERMES_GO_REASONING_TOKENS'=>'other', 'http_proxy'=>'http://127.0.0.1:1'}
      records = cli(env, "aaaa\naaaa\naaaa\na\n", '-tool', 'inspect')
      assert_equal %w[vre vre block llm], records.map { |s| s[:route] }
      assert_equal [false, true, false, false], records.map { |s| s[:cache_hit] }
      assert_equal [INSPECT, INSPECT, '', '<&> reply'], records.map { |s| s[:output] }
      assert_equal %w[alpha beta alpha beta other].map { |v| "Bearer #{v}" }, requests.map { |x| x[1] }
      assert_equal({input:'a', history:[{input:'aaaa', output:INSPECT, axis:1}]*2}, requests.last.last)
      assert_equal ['tool_error'], cli(env, 'aaaa', '-tool=not-registered').map { |s| s[:reason] }
    end
  end

  def test_cli_limits_and_no_classifier
    got = cli({}, 'a'*8192+"\r\n"+'é'*4097+"\n"+'X'*80000+"\naaaa")
    assert_equal %w[classifier_missing input_limit input_limit classifier_missing], got.map { |s| s[:reason] }
    assert_equal({reason:'input_limit',route:'block'},got[1])
  end

  def test_fifo_and_trusted_tool
    rt = P4::Runtime.new(classifier: ALLOW, cache_limit: 2)
    flags = %w[aaaa bbbb aaaa cccc aaaa].map { |s| rt.turn(CTX.call,s)[:cache_hit] }
    assert_equal [false,false,true,false,false], flags
    calls = 0
    reg = P4::Registry.new.register('inspect') { |_,_| (calls += 1).to_s }
    assert_raises(ArgumentError) { reg.register_inspect }
    assert_raises(ArgumentError) { reg.register('../x', ALLOW) }
    rt = P4::Runtime.new(classifier: ALLOW, registry: reg)
    assert_equal %w[1 2], 2.times.map { rt.turn(CTX.call,'aaaa')[:output] }
  end

  def test_history_and_cancelled_output
    seen = []
    model = lambda do |ctx,h,s|
      seen << h.map { |m| m[:input] }
      ctx.cancel if s == 'abort!'
      raise IOError if s == 'fail!'
      'answer'
    end
    rt = P4::Runtime.new(classifier: ALLOW, provider: model, history_limit: 3, context_limit: 2)
    %w[dddd aaaa bbbb cccc].each { |s| rt.turn(CTX.call,s) }
    assert_equal 'cancelled', rt.turn(CTX.call,'abort!')[:reason]
    assert_equal 'provider_error', rt.turn(CTX.call,'fail!')[:reason]
    assert_equal 'answer', rt.turn(CTX.call,'a')[:output]
    assert_equal %w[aaaa cccc], seen.last
    assert_equal 'answer', rt.turn(CTX.call,'a')[:output]
    assert_equal %w[cccc a], seen.last
  end

  def test_protocol_failures
    read = lambda do |body, status='200 OK', type='application/json', length=body.bytesize|
      io = StringIO.new("HTTP/1.1 #{status}\r\nContent-Type: #{type}\r\nContent-Length: #{length}\r\n\r\n".b+body.b)
      P4::Reply.new(io).value('verdict')
    end
    good = '{"verdict":"allow"}'
    assert_equal 'allow', read.call(good)
    ['{"verdict":"deny","verdict":"allow"}', '{"Verdict":"allow"}', good+'{}',
     '{"verdict":1}', '{"verdict":"allow","x":1}', '{/* hi */"verdict":"allow"}', "\xff".b,
     ' '*P4::Reply::MAX_BODY+good].each { |s| assert_raises(P4::Rejected) { read.call(s) } }
    assert_raises(P4::Rejected) { read.call(good,'302 Found') }
    assert_raises(P4::Rejected) { read.call(good,'200','text/plain') }
    assert_raises(P4::Rejected) { read.call(good,'200','application/json;broken') }
    assert_raises(P4::Rejected) { read.call(good,'200','application/json;'+' '*33000) }
    assert_raises(EOFError) { read.call(good,'200','application/json',999) }
    wire = "HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\nContent-Type: application/json\r\n\r\n#{good.bytesize.to_s(16)}\r\n#{good}\r\n0\r\n\r\n"
    assert_equal 'allow', P4::Reply.new(StringIO.new(wire)).value('verdict')
  end

  def test_config_and_deadline
    %w[http://localhost http://192.0.2.1/a https://name:secret@example.com https://example.com/a? https://example.com/#].each do |url|
      assert_raises(P4::ConfigError) { P4::Endpoint.new(url,'',1) }
    end
    %w[foo, x=y secret!].each { |token| assert_raises(P4::ConfigError) { P4::Endpoint.new('https://example.com',token,1) } }
    assert_equal 60.001, P4::Config.duration('1m1ms')
    %w[0 121s -.1s 1nan].each { |s| assert_raises(P4::ConfigError) { P4::Config.duration(s) } }
    with_server(->(*) { sleep 1; '{"verdict":"allow"}' }) do |url|
      rt = P4::Config.runtime({'HERMES_GO_SAFETY_URL'=>url, 'HERMES_GO_TIMEOUT'=>'30ms'})
      start = VRE::GateContext.now
      assert_equal 'classifier_error', rt.turn(CTX.call,'aaaa')[:reason]
      assert_operator VRE::GateContext.now-start, :<, 0.8
    end
  end
end
