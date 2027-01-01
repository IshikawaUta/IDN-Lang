package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/ast"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/parser"
)

type docEntry struct {
	kind    string
	name    string
	comment []string
}

func docCommand(args []string, in io.Reader, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(out, "Penggunaan: idn doc [berkas.idn|direktori...]")
		return 0
	}
	paths := args
	if len(paths) == 0 {
		paths = []string{"."}
	}
	files, err := collectDocFiles(paths)
	if err != nil {
		writeError(errOut, err.Error(), lookupEnv, tty)
		return 1
	}
	if len(files) == 0 {
		fmt.Fprintln(errOut, "tidak ada berkas .idn ditemukan")
		return 1
	}
	failed := false
	for _, file := range files {
		data, readErr := os.ReadFile(file) //nolint:gosec // path ditentukan pengguna
		if readErr != nil {
			writeError(errOut, fmt.Sprintf("tidak dapat membaca '%s': %v", file, readErr), lookupEnv, tty)
			failed = true
			continue
		}
		source := string(data)
		p := parser.New(lexer.New(source))
		p.SetFilename(file)
		program := p.ParseProgram()
		if errs := p.Errors(); len(errs) > 0 {
			writeError(errOut, errs[0].Error(), lookupEnv, tty)
			failed = true
			continue
		}
		entries := docEntries(source, program)
		fmt.Fprintf(out, "# Dokumentasi %s\n", filepath.Base(file))
		for _, entry := range entries {
			fmt.Fprintf(out, "\n## %s %s\n", entry.kind, entry.name)
			for _, line := range entry.comment {
				fmt.Fprintf(out, "\n%s", line)
			}
			if len(entry.comment) > 0 {
				fmt.Fprintln(out)
			}
		}
	}
	if failed {
		return 1
	}
	return 0
}

func collectDocFiles(paths []string) ([]string, error) {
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
				if current != path {
					switch entry.Name() {
					case ".git", ".idn", "vendor":
						return filepath.SkipDir
					}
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

func commentBefore(source string, line int) []string {
	lines := strings.Split(source, "\n")
	var comment []string
	for i := line - 2; i >= 0; i-- {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			if len(comment) == 0 {
				continue
			}
			break
		}
		if strings.HasPrefix(trimmed, "#") {
			comment = append([]string{strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))}, comment...)
			continue
		}
		if strings.HasPrefix(trimmed, "//") {
			comment = append([]string{strings.TrimSpace(strings.TrimPrefix(trimmed, "//"))}, comment...)
			continue
		}
		break
	}
	return comment
}

func docEntries(source string, program *ast.Program) []docEntry {
	var entries []docEntry
	add := func(kind string, node *ast.Identifier) {
		if node == nil {
			return
		}
		line, _ := node.Pos()
		entries = append(entries, docEntry{kind: kind, name: node.Value, comment: commentBefore(source, line)})
	}
	for _, statement := range program.Statements {
		switch node := statement.(type) {
		case *ast.FuncStmt:
			add("fungsi", node.Name)
		case *ast.ClassStmt:
			add("kelas", node.Name)
			for _, method := range node.Methods {
				add("metode", method.Name)
			}
		case *ast.VarStmt:
			add("variabel", node.Name) //nolint:misspell // istilah bahasa Indonesia
		case *ast.ConstStmt:
			add("konstanta", node.Name)
		case *ast.InterfaceStmt:
			add("antarmuka", node.Name)
		case *ast.EnumStmt:
			add("enum", node.Name)
		}
	}
	return entries
}
