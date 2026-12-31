package evaluator

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/token"
)

func (e *Evaluator) evalImportStmt(stmt *ast.ImportStmt, env *object.Environment) object.Value {
	if isLocalImportPath(stmt.Path) {
		return e.loadLocalModule(stmt, env)
	}
	if packagePath, ok := e.packageModules[stmt.Path]; ok {
		return e.loadPackageModule(stmt, packagePath, env)
	}
	modul, ok := e.builtinModules[stmt.Path]
	if !ok {
		return e.newError(stmt, "modul '%s' tidak ditemukan", stmt.Path)
	}
	if err := env.Define(stmt.Path, modul); err != nil {
		return e.newError(stmt, "%s", err.Error())
	}
	return nil
}

func isLocalImportPath(path string) bool {
	return strings.HasPrefix(path, "./") || strings.HasPrefix(path, "../")
}

func (e *Evaluator) loadLocalModule(stmt *ast.ImportStmt, env *object.Environment) object.Value {
	moduleName, err := localModuleName(stmt.Path)
	if err != nil {
		return e.newError(stmt, "%s", err.Error())
	}
	importerFile := e.currentFile()
	candidate := stmt.Path
	if !strings.HasSuffix(candidate, ".idn") {
		candidate += ".idn"
	}
	resolved := filepath.Clean(filepath.Join(filepath.Dir(importerFile), candidate))
	return e.loadModule(stmt, moduleName, resolved, importerFile, env)
}

func (e *Evaluator) loadPackageModule(stmt *ast.ImportStmt, packagePath string, env *object.Environment) object.Value {
	importerFile := e.currentFile()
	resolved := packagePath
	if !filepath.IsAbs(resolved) {
		resolved = filepath.Clean(filepath.Join(filepath.Dir(importerFile), resolved))
	}
	return e.loadModule(stmt, stmt.Path, resolved, importerFile, env)
}

func (e *Evaluator) loadModule(stmt *ast.ImportStmt, moduleName, resolved, importerFile string, env *object.Environment) object.Value {
	absolute, err := filepath.Abs(resolved)
	if err != nil {
		return e.newError(stmt, "tidak dapat menyelesaikan path modul '%s': %v", stmt.Path, err)
	}

	if cycleIndex := e.moduleStackIndex(absolute); cycleIndex >= 0 {
		chain := append([]string{}, e.moduleNames[cycleIndex:]...)
		chain = append(chain, moduleName)
		return e.newError(stmt, "impor melingkar terdeteksi: %s", strings.Join(chain, " -> "))
	}

	if cached, ok := e.moduleCache[absolute]; ok {
		if defineErr := env.Define(moduleName, cached); defineErr != nil {
			return e.newError(stmt, "%s", defineErr.Error())
		}
		return nil
	}

	data, readErr := os.ReadFile(resolved) //nolint:gosec // path modul ditentukan oleh program IDN
	if readErr != nil {
		return e.newError(stmt, "tidak dapat membaca modul '%s': %v", stmt.Path, readErr)
	}

	l := lexer.New(string(data))
	p := parser.New(l)
	p.SetFilename(resolved)
	program := p.ParseProgram()
	if parseErrors := p.Errors(); len(parseErrors) > 0 {
		first := parseErrors[0]
		return e.newError(stmt, "kesalahan sintaks pada modul '%s' baris %d, kolom %d: %s",
			stmt.Path, first.Line, first.Col, first.Message)
	}

	e.moduleStack = append(e.moduleStack, absolute)
	e.moduleNames = append(e.moduleNames, moduleName)
	defer func() {
		e.moduleStack = e.moduleStack[:len(e.moduleStack)-1]
		e.moduleNames = e.moduleNames[:len(e.moduleNames)-1]
	}()

	e.pushFrame(callFrame{
		kind:     "modul",
		name:     moduleName,
		file:     resolved,
		callFile: importerFile,
		callLine: stmt.Token.Line,
	})
	defer e.popFrame()

	moduleEnv := object.NewEnvironment()
	if e.globalEnv != nil {
		moduleEnv = object.NewEnclosedEnvironment(e.globalEnv)
	}
	result := e.evalProgram(program, moduleEnv)
	if runtimeErr := runtimeErrorOf(result); runtimeErr != nil {
		return runtimeErr
	}
	if isControlFlow(result) {
		return e.newError(stmt, "alur kontrol tidak valid di tingkat atas modul '%s'", moduleName)
	}

	exports := make(map[string]object.Value, len(moduleEnv.Names()))
	for _, name := range moduleEnv.Names() {
		if value, ok := moduleEnv.Get(name); ok {
			exports[name] = value
		}
	}
	modul := object.NewModul(moduleName, exports)
	e.moduleCache[absolute] = modul
	if defineErr := env.Define(moduleName, modul); defineErr != nil {
		return e.newError(stmt, "%s", defineErr.Error())
	}
	return nil
}

func (e *Evaluator) moduleStackIndex(absolute string) int {
	for i, path := range e.moduleStack {
		if path == absolute {
			return i
		}
	}
	return -1
}

func localModuleName(path string) (string, error) {
	base := filepath.Base(path)
	base = strings.TrimSuffix(base, ".idn")
	if !isValidModuleIdentifier(base) {
		return "", &moduleNameError{name: base}
	}
	return base, nil
}

type moduleNameError struct {
	name string
}

func (e *moduleNameError) Error() string {
	return "nama modul lokal '" + e.name + "' bukan identifier yang valid"
}

func isValidModuleIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		if i == 0 {
			if r != '_' && !unicode.IsLetter(r) {
				return false
			}
			continue
		}
		if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) {
			return false
		}
	}
	return token.LookupIdent(name) == token.IDENT
}
