// Command hermes-go reads one plain-text turn per line and writes JSON lines.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"unicode/utf8"

	"github.com/chadcoulter/vre-multi/core/config"
	"github.com/chadcoulter/vre-multi/core/provider"
	"github.com/chadcoulter/vre-multi/core/runtime"
	"github.com/chadcoulter/vre-multi/core/skills"
	"github.com/chadcoulter/vre-multi/core/tools"
)

func run(ctx context.Context, args []string, input io.Reader, output, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("hermes-go", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	tool := flags.String("tool", "inspect", "registered native tool (used only for VRE routes)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("supply turns on stdin, one per line")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cl, model, err := provider.New(cfg)
	if err != nil {
		return err
	}
	reg := tools.New()
	if err := skills.Install(reg); err != nil {
		return err
	}
	rt := runtime.New(cfg, cl, model, reg)
	// ReadSlice bounds memory and drains oversized lines without processing a prefix.
	// 8192 content bytes plus an optional CRLF fit in this buffer.
	in := bufio.NewReaderSize(input, 8195)
	enc := json.NewEncoder(output)
	for ctx.Err() == nil {
		line, e := in.ReadSlice('\n')
		oversized := e == bufio.ErrBufferFull
		for e == bufio.ErrBufferFull {
			_, e = in.ReadSlice('\n')
		}
		if e != nil && e != io.EOF {
			return e
		}
		if len(line) == 0 && e == io.EOF && !oversized {
			break
		}
		var record any
		if !oversized && len(line) > 0 && line[len(line)-1] == '\n' {
			line = line[:len(line)-1]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
		}
		if oversized || len(line) > 8192 {
			record = map[string]string{"route": "block", "reason": "input_limit"}
		} else if !utf8.Valid(line) {
			record = runtime.Result{Route: "block", Reason: "invalid_encoding"}
		} else {
			// Turn supplies a safe route and reason even on adapter errors.
			res, _ := rt.Turn(ctx, string(line), *tool)
			record = res
		}
		if err := enc.Encode(record); err != nil {
			return err
		}
		if e == io.EOF {
			break
		}
	}
	return ctx.Err()
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() { <-ctx.Done(); os.Stdin.Close() }()
	if err := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
