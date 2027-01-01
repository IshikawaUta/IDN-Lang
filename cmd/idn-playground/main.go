//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/IshikawaUta/IDN-Lang/playground"
)

func main() {
	js.Global().Set("idnRun", js.FuncOf(func(this js.Value, args []js.Value) any {
		source := ""
		input := ""
		if len(args) > 0 {
			source = args[0].String()
		}
		if len(args) > 1 {
			input = args[1].String()
		}
		result := playground.Run(source, input)
		obj := js.Global().Get("Object").New()
		obj.Set("stdout", result.Stdout)
		obj.Set("stderr", result.Stderr)
		obj.Set("exit_code", result.ExitCode)
		return obj
	}))
	select {}
}
