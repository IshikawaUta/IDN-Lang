package playground

import (
	"bytes"
	"strings"
	"time"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

type Result struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exit_code"`
}

func Run(source, input string) Result {
	var out, errOut bytes.Buffer
	ev := evaluator.New()
	ev.SetFilename("playground.idn")
	cfg := stdlib.Config{
		In:          strings.NewReader(input),
		Out:         &out,
		Call:        ev.CallFromBuiltin,
		RandFloat:   func() float64 { return 0.5 },
		Now:         func() time.Time { return time.Unix(1700000000, 0).UTC() },
		Sleep:       func(time.Duration) {},
		Permissions: &stdlib.Permissions{},
	}
	builtins := stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	p := parser.New(lexer.New(source))
	p.SetFilename("playground.idn")
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		return Result{Stdout: out.String(), Stderr: errs[0].Error() + "\n", ExitCode: 1}
	}
	value := ev.Eval(program, object.NewEnclosedEnvironment(builtins))
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		if runtimeErr.IsExit {
			return Result{Stdout: out.String(), Stderr: errOut.String(), ExitCode: runtimeErr.ExitCode}
		}
		return Result{Stdout: out.String(), Stderr: runtimeErr.Error() + "\n", ExitCode: 1}
	}
	return Result{Stdout: out.String(), Stderr: "", ExitCode: 0}
}
