package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
)

type lineReader struct {
	reader  *bufio.Reader
	pending []byte
}

func newLineReader(r io.Reader) *lineReader {
	return &lineReader{reader: bufio.NewReader(r)}
}

func (l *lineReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if len(l.pending) == 0 {
		line, err := l.reader.ReadBytes('\n')
		if len(line) == 0 && err != nil {
			return 0, err
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return 0, err
		}
		l.pending = line
	}
	n := copy(p, l.pending)
	l.pending = l.pending[n:]
	return n, nil
}

type debugController struct {
	in          *bufio.Reader
	out         io.Writer
	errOut      io.Writer
	ev          *evaluator.Evaluator
	mainFile    string
	sourceLines []string
	breakpoints map[int]bool
	step        bool
	started     bool
	quit        bool
	lastCommand string
}

func debugCommand(args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	if len(args) != 1 {
		fmt.Fprintln(errOut, "Penggunaan: idn debug <berkas.idn>")
		return 1
	}
	path := args[0]
	data, err := os.ReadFile(path) //nolint:gosec // path ditentukan pengguna CLI
	if err != nil {
		writeError(errOut, fmt.Sprintf("Kesalahan: tidak dapat membaca berkas '%s': %v", path, err), lookupEnv, tty)
		return 1
	}
	shared := newLineReader(in)
	ev, env, runtimeErr := newRuntime(shared, out, path, nil, lookupEnv)
	if runtimeErr != nil {
		writeError(errOut, runtimeErr.Error(), lookupEnv, tty)
		return 1
	}
	p := parser.New(lexer.New(string(data)))
	p.SetFilename(path)
	program := p.ParseProgram()
	if parseErrors := p.Errors(); len(parseErrors) > 0 {
		writeError(errOut, parseErrors[0].Error(), lookupEnv, tty)
		return 1
	}
	controller := &debugController{
		in:          bufio.NewReader(shared),
		out:         out,
		errOut:      errOut,
		ev:          ev,
		mainFile:    path,
		sourceLines: strings.Split(string(data), "\n"),
		breakpoints: make(map[int]bool),
	}
	ev.SetStepHook(controller.onStep)
	value := ev.Eval(program, env)
	if controller.quit {
		return 0
	}
	if errValue, ok := value.(*evaluator.RuntimeError); ok {
		if errValue.IsExit {
			return errValue.ExitCode
		}
		writeError(errOut, errValue.Error(), lookupEnv, tty)
		return 1
	}
	fmt.Fprintln(out, "Program selesai.")
	return 0
}

func (d *debugController) onStep(node ast.Node, _ *object.Environment) bool {
	if d.quit {
		return false
	}
	line, col := node.Pos()
	if !d.started {
		d.started = true
		return d.pause(line, col)
	}
	if d.step || d.breakpoints[line] {
		return d.pause(line, col)
	}
	return true
}

func (d *debugController) pause(line, col int) bool {
	d.printStop(line, col)
	for {
		fmt.Fprint(d.out, "(idn-debug) ")
		input, err := d.in.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) && input == "" {
				d.quit = true
				return false
			}
			if !errors.Is(err, io.EOF) {
				fmt.Fprintf(d.errOut, "Kesalahan membaca perintah debugger: %v\n", err)
				d.quit = true
				return false
			}
		}
		command := strings.TrimSpace(input)
		if command == "" {
			command = d.lastCommand
			if command == "" {
				command = "langkah"
			}
		}
		d.lastCommand = command
		fields := strings.Fields(command)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "s", "langkah", "n", "next":
			d.step = true
			return true
		case "c", "lanjut", "continue":
			d.step = false
			return true
		case "b", "break", "breakpoint":
			d.setBreakpoint(fields)
		case "hapus", "delete":
			d.removeBreakpoint(fields)
		case "info", "i":
			d.printFrames(line)
			d.printBreakpoints()
		case "h", "bantuan", "help":
			printDebugHelp(d.out)
		case "q", "keluar", "quit":
			d.quit = true
			return false
		default:
			fmt.Fprintf(d.out, "Perintah tidak dikenal: %s\n", fields[0])
		}
	}
}

func (d *debugController) printStop(line, col int) {
	currentFile := d.mainFile
	frames := d.ev.FramesAt(line)
	if len(frames) > 0 && frames[0].File != "" {
		currentFile = frames[0].File
	}
	fmt.Fprintf(d.out, "Berhenti di %s:%d:%d\n", currentFile, line, col)
	if currentFile == d.mainFile && line >= 1 && line <= len(d.sourceLines) {
		fmt.Fprintf(d.out, "  %d | %s\n", line, d.sourceLines[line-1])
	}
	d.printFrames(line)
}

func (d *debugController) printFrames(line int) {
	fmt.Fprintln(d.out, "Jejak:")
	for _, frame := range d.ev.FramesAt(line) {
		fmt.Fprintf(d.out, "  %s\n", formatDebugFrame(frame))
	}
}

func formatDebugFrame(frame evaluator.StackFrame) string {
	switch frame.Kind {
	case "program":
		return fmt.Sprintf("di program utama (%s:%d)", frame.File, frame.Line)
	case "metode":
		return fmt.Sprintf("di metode %s (%s:%d)", frame.Name, frame.File, frame.Line)
	case "modul":
		return fmt.Sprintf("di modul %s (%s:%d)", frame.Name, frame.File, frame.Line)
	default:
		return fmt.Sprintf("di fungsi %s (%s:%d)", frame.Name, frame.File, frame.Line)
	}
}

func (d *debugController) setBreakpoint(fields []string) {
	if len(fields) != 2 {
		fmt.Fprintln(d.out, "Penggunaan: b <baris>")
		return
	}
	line, err := strconv.Atoi(fields[1])
	if err != nil || line < 1 {
		fmt.Fprintf(d.out, "Nomor baris tidak valid: %s\n", fields[1])
		return
	}
	d.breakpoints[line] = true
	fmt.Fprintf(d.out, "Breakpoint dipasang di baris %d\n", line)
}

func (d *debugController) removeBreakpoint(fields []string) {
	if len(fields) != 2 {
		fmt.Fprintln(d.out, "Penggunaan: hapus <baris>")
		return
	}
	line, err := strconv.Atoi(fields[1])
	if err != nil || line < 1 {
		fmt.Fprintf(d.out, "Nomor baris tidak valid: %s\n", fields[1])
		return
	}
	delete(d.breakpoints, line)
	fmt.Fprintf(d.out, "Breakpoint dihapus dari baris %d\n", line)
}

func (d *debugController) printBreakpoints() {
	if len(d.breakpoints) == 0 {
		fmt.Fprintln(d.out, "Tidak ada breakpoint")
		return
	}
	lines := make([]int, 0, len(d.breakpoints))
	for line := range d.breakpoints {
		lines = append(lines, line)
	}
	sort.Ints(lines)
	for _, line := range lines {
		fmt.Fprintf(d.out, "Breakpoint: baris %d\n", line)
	}
}

func printDebugHelp(w io.Writer) {
	fmt.Fprintln(w, "Perintah debugger:")
	fmt.Fprintln(w, "  langkah, s     lanjut ke pernyataan berikutnya")
	fmt.Fprintln(w, "  lanjut, c      lanjutkan sampai breakpoint atau selesai")
	fmt.Fprintln(w, "  b <baris>      pasang breakpoint")
	fmt.Fprintln(w, "  hapus <baris>  hapus breakpoint")
	fmt.Fprintln(w, "  info, i        tampilkan jejak pemanggilan dan breakpoint")
	fmt.Fprintln(w, "  keluar, q      hentikan sesi debug")
}
