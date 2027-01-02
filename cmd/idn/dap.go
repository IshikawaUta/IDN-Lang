package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

type dapMessage struct {
	Seq        int            `json:"seq"`
	Type       string         `json:"type"`
	Command    string         `json:"command"`
	RequestSeq int            `json:"request_seq"`
	Success    bool           `json:"success"`
	Arguments  map[string]any `json:"arguments"`
	Body       any            `json:"body,omitempty"`
	Event      string         `json:"event"`
}

type dapServer struct {
	in          *bufio.Reader
	out         io.Writer
	seq         int
	breakpoints map[int]bool
	program     string
	source      string
	step        bool
	variables   map[string]any
	frames      []evaluator.StackFrame
	terminated  bool
}

func dapCommand(in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	server := &dapServer{in: bufio.NewReader(in), out: out, breakpoints: make(map[int]bool), variables: make(map[string]any)}
	if err := server.serve(); err != nil && !errors.Is(err, io.EOF) {
		writeError(errOut, fmt.Sprintf("kesalahan server DAP: %v", err), lookupEnv, tty)
		return 1
	}
	return 0
}

func (d *dapServer) nextSeq() int {
	d.seq++
	return d.seq
}

func (d *dapServer) send(message map[string]any) error {
	message["seq"] = d.nextSeq()
	payload, err := json.Marshal(message)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(d.out, "Content-Length: %d\r\n\r\n%s", len(payload), payload); err != nil {
		return err
	}
	return nil
}

func (d *dapServer) respond(req dapMessage, body any) error { //nolint:gocritic // pesan DAP kecil dan diteruskan nilai
	return d.send(map[string]any{
		"type": "response", "request_seq": req.Seq, "success": true, "command": req.Command, "body": body,
	})
}

func (d *dapServer) event(name string, body any) error {
	return d.send(map[string]any{"type": "event", "event": name, "body": body})
}

func (d *dapServer) read() (dapMessage, error) {
	var message dapMessage
	length := -1
	for {
		line, err := d.in.ReadString('\n')
		if err != nil {
			return message, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if key, value, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(key), "Content-Length") {
			length, err = strconv.Atoi(strings.TrimSpace(value))
			if err != nil || length < 0 {
				return message, fmt.Errorf("Content-Length tidak valid")
			}
		}
	}
	if length < 0 {
		return message, fmt.Errorf("Content-Length tidak ada")
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(d.in, payload); err != nil {
		return message, err
	}
	if err := json.Unmarshal(payload, &message); err != nil {
		return message, err
	}
	return message, nil
}

func (d *dapServer) serve() error {
	for {
		message, err := d.read()
		if err != nil {
			return err
		}
		if message.Type != "request" {
			continue
		}
		if err := d.handle(message); err != nil {
			return err
		}
		if d.terminated {
			return nil
		}
	}
}

func (d *dapServer) handle(req dapMessage) error { //nolint:gocritic // pesan DAP kecil dan diteruskan nilai
	switch req.Command {
	case "initialize":
		return d.respond(req, map[string]any{
			"supportsConfigurationDoneRequest": true,
			"supportsTerminateRequest":         true,
		})
	case "launch":
		if program, ok := req.Arguments["program"].(string); ok {
			d.program = program
		}
		return d.respond(req, map[string]any{})
	case "setBreakpoints":
		d.breakpoints = make(map[int]bool)
		var result []map[string]any
		if raw, ok := req.Arguments["breakpoints"].([]any); ok {
			for _, item := range raw {
				if entry, ok := item.(map[string]any); ok {
					if line, ok := entry["line"].(float64); ok {
						d.breakpoints[int(line)] = true
						result = append(result, map[string]any{"verified": true, "line": int(line)})
					}
				}
			}
		}
		return d.respond(req, map[string]any{"breakpoints": result})
	case "configurationDone":
		if err := d.respond(req, map[string]any{}); err != nil {
			return err
		}
		return d.runProgram()
	case "threads":
		return d.respond(req, map[string]any{"threads": []map[string]any{{"id": 1, "name": "utama"}}})
	case "stackTrace":
		frames := make([]map[string]any, 0, len(d.frames))
		for i, frame := range d.frames {
			frames = append(frames, map[string]any{"id": i + 1, "name": frame.Name, "line": frame.Line, "column": 1, "source": map[string]any{"name": frame.File}})
		}
		return d.respond(req, map[string]any{"stackFrames": frames, "totalFrames": len(frames)})
	case "scopes":
		return d.respond(req, map[string]any{"scopes": []map[string]any{{"name": "Lokal", "variablesReference": 1, "expensive": false}}})
	case "variables":
		variables := make([]map[string]any, 0, len(d.variables))
		for name, value := range d.variables {
			text, _ := object.Format(value.(object.Value))
			variables = append(variables, map[string]any{"name": name, "value": text, "variablesReference": 0})
		}
		return d.respond(req, map[string]any{"variables": variables})
	case "continue", "next", "stepIn", "stepOut":
		d.step = req.Command != "continue"
		if err := d.respond(req, map[string]any{"allThreadsContinued": true}); err != nil {
			return err
		}
		return d.runProgram()
	case "disconnect", "terminate":
		d.terminated = true
		return d.respond(req, map[string]any{})
	default:
		return d.respond(req, map[string]any{})
	}
}

func (d *dapServer) runProgram() error {
	if d.program == "" {
		return d.event("terminated", map[string]any{})
	}
	data, err := os.ReadFile(d.program) //nolint:gosec // path dari klien debug
	if err != nil {
		_ = d.event("output", map[string]any{"category": "stderr", "output": err.Error() + "\n"})
		return d.event("terminated", map[string]any{})
	}
	d.source = string(data)
	ev := evaluator.New()
	ev.SetFilename(d.program)
	cfg := stdlib.Config{In: strings.NewReader(""), Out: io.Discard, Call: ev.CallFromBuiltin, Handler: ev.CallHandler, ExecLock: ev.Lock, ExecUnlock: ev.Unlock}
	builtins := stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	ev.SetStepHook(func(node ast.Node, env *object.Environment) bool {
		line, _ := node.Pos()
		if d.breakpoints[line] || d.step {
			d.step = false
			d.frames = ev.Frames()
			d.variables = make(map[string]any)
			for name, value := range env.Snapshot() {
				d.variables[name] = value
			}
			_ = d.event("stopped", map[string]any{"reason": "breakpoint", "threadId": 1, "allThreadsStopped": true})
			for {
				next, err := d.read()
				if err != nil || next.Command == "disconnect" || next.Command == "terminate" {
					d.terminated = true
					return false
				}
				if next.Command == "continue" || next.Command == "next" || next.Command == "stepIn" || next.Command == "stepOut" {
					d.step = next.Command != "continue"
					_ = d.respond(next, map[string]any{"allThreadsContinued": true})
					return true
				}
				if err := d.handle(next); err != nil {
					return false
				}
			}
		}
		return true
	})
	p := parser.New(lexer.New(d.source))
	p.SetFilename(d.program)
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		_ = d.event("output", map[string]any{"category": "stderr", "output": errs[0].Error() + "\n"})
		return d.event("terminated", map[string]any{})
	}
	ev.Eval(program, object.NewEnclosedEnvironment(builtins))
	return d.event("terminated", map[string]any{})
}
