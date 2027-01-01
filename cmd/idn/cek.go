package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/parser"
)

type staticIssue struct {
	file string
	line int
	col  int
	msg  string
}

func cekCommand(args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(out, "Penggunaan: idn cek [berkas.idn|direktori...]")
		return 0
	}
	paths := args
	if len(paths) == 0 {
		paths = []string{"."}
	}
	files, err := collectCheckIDNFiles(paths)
	if err != nil {
		writeError(errOut, err.Error(), lookupEnv, tty)
		return 1
	}
	if len(files) == 0 {
		fmt.Fprintln(errOut, "tidak ada berkas .idn ditemukan")
		return 1
	}
	known := map[string]bool{
		"Angka": true, "Bulat": true, "Teks": true, "Boolean": true, "Kosong": true,
		"Daftar": true, "Peta": true, "Fungsi": true, "Kelas": true,
		"Instans": true, "Modul": true, "Rentang": true, "Enum": true, "Antarmuka": true,
	}
	for _, name := range object.BuiltinErrorClassNames() {
		known[name] = true
	}
	var issues []staticIssue
	programs := make(map[string]*ast.Program)
	loading := make(map[string]bool)
	loaded := make(map[string]bool)
	declsByFile := make(map[string]map[string]bool)
	var loadFile func(path string) bool
	loadFile = func(path string) bool {
		abs, err := filepath.Abs(path)
		if err != nil {
			abs = path
		}
		if loaded[abs] {
			return true
		}
		if loading[abs] {
			issues = append(issues, staticIssue{file: path, line: 1, col: 1, msg: "impor melingkar terdeteksi: " + path})
			return false
		}
		loading[abs] = true
		defer func() {
			delete(loading, abs)
			loaded[abs] = true
		}()
		data, err := os.ReadFile(path) //nolint:gosec // path ditentukan pengguna CLI
		if err != nil {
			issues = append(issues, staticIssue{file: path, line: 1, col: 1, msg: fmt.Sprintf("tidak dapat membaca berkas: %v", err)})
			return false
		}
		p := parser.New(lexer.New(string(data)))
		p.SetFilename(path)
		program := p.ParseProgram()
		if errs := p.Errors(); len(errs) > 0 {
			for _, syntaxErr := range errs {
				issues = append(issues, staticIssue{file: path, line: syntaxErr.Line, col: syntaxErr.Col, msg: syntaxErr.Error()})
			}
			return false
		}
		programs[abs] = program
		decls := make(map[string]bool)
		declsByFile[abs] = decls
		for _, stmt := range program.Statements {
			switch node := stmt.(type) {
			case *ast.ClassStmt:
				decls[node.Name.Value] = true
				known[node.Name.Value] = true
			case *ast.InterfaceStmt:
				decls[node.Name.Value] = true
				known[node.Name.Value] = true
			case *ast.EnumStmt:
				decls[node.Name.Value] = true
				known[node.Name.Value] = true
			case *ast.ImportStmt:
				if strings.HasPrefix(node.Path, "./") || strings.HasPrefix(node.Path, "../") {
					candidate := node.Path
					if !strings.HasSuffix(candidate, ".idn") {
						candidate += ".idn"
					}
					resolved := filepath.Clean(filepath.Join(filepath.Dir(path), candidate))
					loadFile(resolved)
				}
			}
		}
		return true
	}
	for _, file := range files {
		loadFile(file)
	}
	// Two-pass annotation check after imports collected.
	for abs, program := range programs {
		issues = append(issues, checkProgramAnnotations(abs, program, known)...)
	}
	issues = sortIssues(issues)
	for _, issue := range issues {
		fmt.Fprintf(out, "Kesalahan Statis pada %s baris %d, kolom %d:\n  %s\n", issue.file, issue.line, issue.col, issue.msg)
	}
	fmt.Fprintf(out, "Diperiksa: %d berkas, Kesalahan: %d\n", len(programs), len(issues))
	if len(issues) > 0 {
		return 1
	}
	return 0
}

func sortIssues(issues []staticIssue) []staticIssue {
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].file != issues[j].file {
			return issues[i].file < issues[j].file
		}
		if issues[i].line != issues[j].line {
			return issues[i].line < issues[j].line
		}
		return issues[i].col < issues[j].col
	})
	return issues
}

func collectCheckIDNFiles(paths []string) ([]string, error) {
	var files []string
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("tidak dapat membaca path '%s': %w", path, err)
		}
		if !info.IsDir() {
			if strings.HasSuffix(path, ".idn") {
				files = append(files, path)
			}
			continue
		}
		err = filepath.WalkDir(path, func(current string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				name := entry.Name()
				if current != path && (name == ".git" || name == ".idn" || name == "vendor") {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(entry.Name(), ".idn") {
				files = append(files, current)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("tidak dapat memindai direktori '%s': %w", path, err)
		}
	}
	sort.Strings(files)
	return files, nil
}

func checkProgramAnnotations(file string, program *ast.Program, known map[string]bool) []staticIssue {
	var issues []staticIssue
	checkType := func(node ast.Node, typeName string) {
		if typeName == "" || known[typeName] {
			return
		}
		line, col := nodePos(node)
		issues = append(issues, staticIssue{file: file, line: line, col: col, msg: fmt.Sprintf("tipe anotasi '%s' tidak dikenal", typeName)})
	}
	checkParams := func(specs []*ast.Param) {
		seen := make(map[string]bool)
		for _, spec := range specs {
			if spec == nil || spec.Name == nil {
				continue
			}
			checkType(spec.Name, spec.TypeName)
			if seen[spec.Name.Value] {
				line, col := spec.Name.Pos()
				issues = append(issues, staticIssue{file: file, line: line, col: col, msg: fmt.Sprintf("parameter '%s' duplikat", spec.Name.Value)})
			}
			seen[spec.Name.Value] = true
		}
	}
	var walkExpr func(ast.Expression)
	var walkStmt func(ast.Statement)
	walkStmt = func(statement ast.Statement) {
		if statement == nil || (reflect.ValueOf(statement).Kind() == reflect.Pointer && reflect.ValueOf(statement).IsNil()) {
			return
		}
		switch node := statement.(type) {
		case *ast.VarStmt:
			checkType(node.Name, node.TypeName)
			walkExpr(node.Value)
		case *ast.ConstStmt:
			checkType(node.Name, node.TypeName)
			walkExpr(node.Value)
		case *ast.AssignStmt:
			walkExpr(node.Target)
			walkExpr(node.Value)
		case *ast.CompoundAssignStmt:
			walkExpr(node.Target)
			walkExpr(node.Value)
		case *ast.DestructureStmt:
			walkExpr(node.Value)
		case *ast.AssignDestructureStmt:
			walkExpr(node.Value)
		case *ast.IfStmt:
			walkExpr(node.Condition)
			walkStmt(node.Consequence)
			walkStmt(node.Alternative)
		case *ast.WhileStmt:
			walkExpr(node.Condition)
			walkStmt(node.Body)
		case *ast.ForStmt:
			walkExpr(node.Iterable)
			walkStmt(node.Body)
		case *ast.ReturnStmt:
			walkExpr(node.Value)
		case *ast.FuncStmt:
			checkParams(node.ParamSpecs)
			checkType(node.Name, node.ReturnType)
			walkStmt(node.Body)
		case *ast.ClassStmt:
			if node.Parent != nil {
				checkType(node.Parent, node.Parent.Value)
			}
			for _, field := range node.Fields {
				checkType(field.Name, field.TypeName)
			}
			for _, method := range node.Methods {
				checkParams(method.ParamSpecs)
				checkType(method.Name, method.ReturnType)
				walkStmt(method.Body)
			}
		case *ast.InterfaceStmt:
			for _, method := range node.Methods {
				checkParams(method.ParamSpecs)
				checkType(method.Name, method.ReturnType)
			}
		case *ast.EnumStmt:
		case *ast.TryStmt:
			walkStmt(node.Body)
			for _, clause := range node.Catches {
				if clause.TypeName != "" {
					checkType(clause.Var, clause.TypeName)
				}
				walkStmt(clause.Body)
			}
			if len(node.Catches) == 0 && node.Catch != nil {
				walkStmt(node.Catch)
			}
			walkStmt(node.Finally)
		case *ast.SwitchStmt:
			walkExpr(node.Value)
			for i := range node.Clauses {
				clause := &node.Clauses[i]
				for _, value := range clause.Values {
					walkExpr(value)
				}
				walkStmt(clause.Body)
			}
		case *ast.ThrowStmt:
			walkExpr(node.Value)
		case *ast.ExprStmt:
			walkExpr(node.Expression)
		case *ast.BlockStmt:
			for _, child := range node.Statements {
				walkStmt(child)
			}
		}
	}
	walkExpr = func(expression ast.Expression) {
		if expression == nil || (reflect.ValueOf(expression).Kind() == reflect.Pointer && reflect.ValueOf(expression).IsNil()) {
			return
		}
		switch node := expression.(type) {
		case *ast.ArrayLit:
			for _, element := range node.Elements {
				walkExpr(element)
			}
		case *ast.MapLit:
			for _, pair := range node.Pairs {
				walkExpr(pair.Key)
				walkExpr(pair.Value)
			}
		case *ast.PrefixExpr:
			walkExpr(node.Right)
		case *ast.InfixExpr:
			walkExpr(node.Left)
			walkExpr(node.Right)
		case *ast.CallExpr:
			walkExpr(node.Function)
			for _, arg := range node.Args {
				walkExpr(arg)
			}
		case *ast.IndexExpr:
			walkExpr(node.Left)
			walkExpr(node.Index)
		case *ast.FieldExpr:
			walkExpr(node.Object)
		case *ast.NewExpr:
			walkExpr(node.Class)
			for _, arg := range node.Args {
				walkExpr(arg)
			}
		case *ast.FuncLit:
			checkParams(node.ParamSpecs)
			checkType(node, node.ReturnType)
			walkStmt(node.Body)
		case *ast.InterpString:
			for _, part := range node.Parts {
				walkExpr(part)
			}
		}
	}
	for _, statement := range program.Statements {
		walkStmt(statement)
	}
	return issues
}

func nodePos(node ast.Node) (line, col int) {
	if node == nil {
		return 1, 1
	}
	line, col = node.Pos()
	if line < 1 {
		line = 1
	}
	if col < 1 {
		col = 1
	}
	return line, col
}
