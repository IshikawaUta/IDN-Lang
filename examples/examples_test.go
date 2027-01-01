package examples

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/paket"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
	"github.com/IshikawaUta/IDN-Lang/vm"
)

var updateGolden = flag.Bool("update-golden", false, "perbarui berkas golden konformansi")

const (
	fixedRandValue = 0.5
	fixedUnixTime  = int64(1700000000)
)

type runConfig struct {
	entry          string
	input          string
	maxDepth       int
	packageModules map[string]string
}

type runResult struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

type goldenFile struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

type conformanceCase struct {
	id             string
	source         string
	input          string
	maxDepth       int
	packageProject bool
}

var conformanceCases = []conformanceCase{
	{id: "halo.idn", source: "halo.idn"},
	{id: "faktorial.idn", source: "faktorial.idn"},
	{id: "fibonacci.idn", source: "fibonacci.idn"},
	{id: "fizzbuzz.idn", source: "fizzbuzz.idn"},
	{id: "kelas_dasar.idn", source: "kelas_dasar.idn"},
	{id: "pewarisan.idn", source: "pewarisan.idn"},
	{id: "polimorfisme.idn", source: "polimorfisme.idn"},
	{id: "closure.idn", source: "closure.idn"},
	{id: "daftar_peta.idn", source: "daftar_peta.idn"},
	{id: "penanganan_error.idn", source: "penanganan_error.idn"},
	{id: "stack.idn", source: "stack.idn"},
	{id: "urutkan.idn", source: "urutkan.idn"},
	{id: "kalkulator.idn", source: "kalkulator.idn", input: "12\n4\n+\n"},
	{id: "kalkulator_matematika.idn", source: "kalkulator_matematika.idn"},
	{id: "tebak_angka.idn", source: "tebak_angka.idn", input: "3\n8\n6\n"},
	{id: "lingkaran.idn", source: "lingkaran.idn"},
	{id: "kendaraan.idn", source: "kendaraan.idn"},
	{id: "bank.idn", source: "bank.idn"},
	{id: "json_sederhana.idn", source: "json_sederhana.idn"},
	{id: "mixin.idn", source: "mixin.idn"},
	{id: "refleksi.idn", source: "refleksi.idn"},
	{id: "kompatibel_v2.idn", source: "kompatibel_v2.idn"},
	{id: "kenyamanan_sintaks.idn", source: "kenyamanan_sintaks.idn"},
	{id: "pustaka_standar.idn", source: "pustaka_standar.idn"},
	{id: "tipe_oop.idn", source: "tipe_oop.idn"},
	{id: "modul/main.idn", source: "modul/main.idn"},
	{id: "modul/bantu.idn", source: "modul/bantu.idn"},
	{id: "paket/main.idn", source: "paket", packageProject: true},
	{id: "paket/pustaka/index.idn", source: "paket/pustaka/index.idn"},
	{id: "kasus/kalkulator-bagi-nol", source: "kalkulator.idn", input: "10\n0\n/\n"},
	{id: "kasus/kalkulator-modulus", source: "kalkulator.idn", input: "7\n3\n%\n"},
	{id: "kasus/tebak-angka-eof", source: "tebak_angka.idn"},
	{id: "kasus/deterministik", source: "testdata/kasus/deterministik.idn"},
	{id: "kasus/sintaks", source: "testdata/kasus/sintaks.idn"},
	{id: "kasus/runtime", source: "testdata/kasus/runtime.idn"},
	{id: "kasus/lempar", source: "testdata/kasus/lempar.idn"},
	{id: "kasus/rekursi", source: "testdata/kasus/rekursi.idn", maxDepth: 5},
	{id: "kasus/siklus", source: "testdata/kasus/siklus_a.idn"},
	{id: "kasus/modul-error", source: "testdata/kasus/modul_error.idn"},
}

func deterministicConfig(in string, out *bytes.Buffer, call stdlib.CallFunc) stdlib.Config {
	return stdlib.Config{
		In:        strings.NewReader(in),
		Out:       out,
		Call:      call,
		RandFloat: func() float64 { return fixedRandValue },
		Now:       func() time.Time { return time.Unix(fixedUnixTime, 0).UTC() },
		Sleep:     func(time.Duration) {},
	}
}

func runEvaluator(cfg runConfig) runResult {
	data, err := os.ReadFile(cfg.entry)
	if err != nil {
		return runResult{ExitCode: 1, Stderr: fmt.Sprintf("Kesalahan: tidak dapat membaca berkas '%s': %v\n", cfg.entry, err)}
	}
	var out, errOut bytes.Buffer
	ev := evaluator.New()
	ev.SetFilename(cfg.entry)
	if cfg.maxDepth > 0 {
		ev.SetMaxDepth(cfg.maxDepth)
	}
	stdConfig := deterministicConfig(cfg.input, &out, ev.CallFromBuiltin)
	builtins := stdlib.NewEnvironment(stdConfig)
	ev.RegisterModules(stdlib.NewModules(stdConfig))
	for name, path := range cfg.packageModules {
		ev.RegisterPackageModule(name, path)
	}
	ev.SetGlobalEnvironment(builtins)
	env := object.NewEnclosedEnvironment(builtins)

	p := parser.New(lexer.New(string(data)))
	p.SetFilename(cfg.entry)
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		fmt.Fprintln(&errOut, errs[0].Error())
		return runResult{ExitCode: 1, Stdout: out.String(), Stderr: errOut.String()}
	}
	value := ev.Eval(program, env)
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		fmt.Fprintln(&errOut, runtimeErr.Error())
		return runResult{ExitCode: 1, Stdout: out.String(), Stderr: errOut.String()}
	}
	return runResult{ExitCode: 0, Stdout: out.String(), Stderr: errOut.String()}
}

func runVM(cfg runConfig) runResult {
	data, err := os.ReadFile(cfg.entry)
	if err != nil {
		return runResult{ExitCode: 1, Stderr: fmt.Sprintf("Kesalahan: tidak dapat membaca berkas '%s': %v\n", cfg.entry, err)}
	}
	var out, errOut bytes.Buffer
	machine := vm.New()
	machine.SetFilename(cfg.entry)
	if cfg.maxDepth > 0 {
		machine.SetMaxDepth(cfg.maxDepth)
	}
	stdConfig := deterministicConfig(cfg.input, &out, machine.CallFromBuiltin)
	builtins := stdlib.NewEnvironment(stdConfig)
	machine.RegisterModules(stdlib.NewModules(stdConfig))
	for name, path := range cfg.packageModules {
		machine.RegisterPackageModule(name, path)
	}
	machine.SetGlobalEnvironment(builtins)
	env := object.NewEnclosedEnvironment(builtins)

	p := parser.New(lexer.New(string(data)))
	p.SetFilename(cfg.entry)
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		fmt.Fprintln(&errOut, errs[0].Error())
		return runResult{ExitCode: 1, Stdout: out.String(), Stderr: errOut.String()}
	}
	value := machine.Eval(program, env)
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		fmt.Fprintln(&errOut, runtimeErr.Error())
		return runResult{ExitCode: 1, Stdout: out.String(), Stderr: errOut.String()}
	}
	return runResult{ExitCode: 0, Stdout: out.String(), Stderr: errOut.String()}
}

func normalizeResult(res runResult, tempRoot string) runResult {
	res.Stdout = strings.ReplaceAll(strings.ReplaceAll(res.Stdout, "\r\n", "\n"), "\r", "\n")
	stderr := strings.ReplaceAll(strings.ReplaceAll(res.Stderr, "\r\n", "\n"), "\r", "\n")
	if tempRoot != "" {
		stderr = strings.ReplaceAll(stderr, tempRoot, "<root>")
		stderr = strings.ReplaceAll(stderr, filepath.ToSlash(tempRoot), "<root>")
	}
	stderr = strings.ReplaceAll(stderr, "\\", "/")
	res.Stderr = stderr
	return res
}

func goldenPath(id string) string {
	return filepath.Join("testdata", "golden", filepath.FromSlash(id)+".json")
}

func readGolden(t *testing.T, path string) goldenFile {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("golden %s tidak dapat dibaca: %v (jalankan go test ./examples -run TestConformance -update-golden)", path, err)
	}
	var golden goldenFile
	if err := json.Unmarshal(data, &golden); err != nil {
		t.Fatalf("golden %s tidak valid: %v", path, err)
	}
	return golden
}

func writeGolden(t *testing.T, path string, res runResult) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := json.MarshalIndent(goldenFile(res), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestConformance(t *testing.T) {
	for _, tc := range conformanceCases {
		t.Run(tc.id, func(t *testing.T) {
			cfg := runConfig{
				entry:    tc.source,
				input:    tc.input,
				maxDepth: tc.maxDepth,
			}
			tempRoot := ""
			if tc.packageProject {
				tempRoot = t.TempDir()
				copyExampleTree(t, tc.source, tempRoot)
				if _, err := paket.Install(tempRoot); err != nil {
					t.Fatal(err)
				}
				modules, err := paket.ModulePaths(tempRoot)
				if err != nil {
					t.Fatal(err)
				}
				cfg.entry = filepath.Join(tempRoot, "main.idn")
				cfg.packageModules = modules
			}

			want := normalizeResult(runEvaluator(cfg), tempRoot)
			got := normalizeResult(runVM(cfg), tempRoot)
			path := goldenPath(tc.id)
			if *updateGolden {
				writeGolden(t, path, want)
			}
			if want != got {
				t.Fatalf("evaluator dan VM berbeda:\nevaluator: exit=%d stdout=%q stderr=%q\nVM: exit=%d stdout=%q stderr=%q",
					want.ExitCode, want.Stdout, want.Stderr,
					got.ExitCode, got.Stdout, got.Stderr)
			}
			golden := readGolden(t, path)
			if want.ExitCode != golden.ExitCode || want.Stdout != golden.Stdout || want.Stderr != golden.Stderr {
				t.Fatalf("hasil berbeda dari golden %s:\ngot:  exit=%d stdout=%q stderr=%q\nwant: exit=%d stdout=%q stderr=%q",
					path,
					want.ExitCode, want.Stdout, want.Stderr,
					golden.ExitCode, golden.Stdout, golden.Stderr)
			}
		})
	}
}

func TestExampleCoverage(t *testing.T) {
	covered := make(map[string]bool)
	for _, tc := range conformanceCases {
		if tc.packageProject {
			covered[filepath.ToSlash(filepath.Join(tc.source, "main.idn"))] = true
			continue
		}
		covered[filepath.ToSlash(filepath.Clean(tc.source))] = true
	}
	err := filepath.Walk(".", func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative := filepath.ToSlash(path)
		if info.IsDir() {
			if relative == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".idn" {
			return nil
		}
		if !covered[filepath.ToSlash(filepath.Clean(relative))] {
			t.Errorf("contoh %s belum memiliki kasus konformansi dan berkas golden", relative)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func copyExampleTree(t *testing.T, source, target string) {
	t.Helper()
	if err := filepath.Walk(source, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if info.IsDir() {
			return os.MkdirAll(filepath.Join(target, relative), 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(target, relative), data, info.Mode().Perm())
	}); err != nil {
		t.Fatal(err)
	}
}
