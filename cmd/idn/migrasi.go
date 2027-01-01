package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/paket"
	"github.com/IshikawaUta/IDN-Lang/parser"
)

const migrasiUsage = `Penggunaan: idn migrasi [--check] [path...]
Memeriksa dan memigrasikan berkas .idn, idn.toml, dan idn.lock ke IDN v3
(dengan peringatan potensi perubahan breaking dari v2).
Tanpa path, direktori kerja saat ini diperiksa secara rekursif.
Opsi:
  --check   periksa tanpa mengubah berkas
  --help    tampilkan bantuan`

func migrasiCommand(args []string, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	checkOnly := false
	var inputs []string
	for _, arg := range args {
		switch arg {
		case "--check", "-c":
			checkOnly = true
		case "--help", "-h":
			fmt.Fprintln(out, migrasiUsage)
			return 0
		default:
			if strings.HasPrefix(arg, "-") {
				writeError(errOut, fmt.Sprintf("opsi tidak dikenal: %s", arg), lookupEnv, tty)
				fmt.Fprintln(errOut, migrasiUsage)
				return 1
			}
			inputs = append(inputs, arg)
		}
	}
	if len(inputs) == 0 {
		inputs = []string{"."}
	}

	files, err := collectMigrasiFiles(inputs)
	if err != nil {
		writeError(errOut, fmt.Sprintf("gagal mengumpulkan berkas migrasi: %v", err), lookupEnv, tty)
		return 1
	}
	if len(files) == 0 {
		fmt.Fprintln(out, "Tidak ada berkas yang perlu diperiksa.")
		return 0
	}

	failed := false
	warnings := 0
	for _, path := range files {
		if err := validateMigrasiFile(path); err != nil {
			writeError(errOut, fmt.Sprintf("Kesalahan migrasi pada %s: %v", path, err), lookupEnv, tty)
			failed = true
			continue
		}
		fmt.Fprintf(out, "kompatibel: %s\n", path)
		for _, warning := range migrasiV3Warnings(path) {
			fmt.Fprintf(out, "potensi v3: %s: %s\n", path, warning)
			warnings++
		}
	}
	if failed {
		return 1
	}
	if checkOnly {
		fmt.Fprintf(out, "Selesai: %d berkas kompatibel dengan IDN v2 (mode --check, tidak ada perubahan; potensi v3: %d).\n", len(files), warnings)
		return 0
	}
	fmt.Fprintf(out, "Selesai: %d berkas kompatibel dengan IDN v2; 0 diubah (potensi v3: %d).\n", len(files), warnings)
	return 0
}

func collectMigrasiFiles(inputs []string) ([]string, error) {
	seen := make(map[string]struct{})
	var files []string
	add := func(path string) error {
		if !isMigrasiFile(path) {
			return fmt.Errorf("berkas tidak didukung untuk migrasi: %s", path)
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		if _, exists := seen[abs]; exists {
			return nil
		}
		seen[abs] = struct{}{}
		files = append(files, path)
		return nil
	}

	for _, input := range inputs {
		info, err := os.Stat(input)
		if err != nil {
			return nil, fmt.Errorf("tidak dapat membaca '%s': %w", input, err)
		}
		if !info.IsDir() {
			if err := add(input); err != nil {
				return nil, err
			}
			continue
		}
		err = filepath.WalkDir(input, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				if path != input {
					switch entry.Name() {
					case ".git", ".idn", "vendor":
						return filepath.SkipDir
					}
				}
				return nil
			}
			if !entry.Type().IsRegular() || !isMigrasiFile(path) {
				return nil
			}
			return add(path)
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(files)
	return files, nil
}

func isMigrasiFile(path string) bool {
	base := filepath.Base(path)
	return strings.EqualFold(filepath.Ext(path), ".idn") ||
		base == paket.ManifestName ||
		base == paket.LockName
}

func validateMigrasiFile(path string) error {
	data, err := os.ReadFile(path) //nolint:gosec // path diberikan pengguna
	if err != nil {
		return err
	}
	switch {
	case strings.EqualFold(filepath.Ext(path), ".idn"):
		p := parser.New(lexer.New(string(data)))
		p.SetFilename(path)
		p.ParseProgram()
		if errs := p.Errors(); len(errs) > 0 {
			return errs[0]
		}
		return nil
	case filepath.Base(path) == paket.ManifestName:
		_, err := paket.ParseManifest(data)
		return err
	case filepath.Base(path) == paket.LockName:
		_, err := paket.ParseLock(data)
		return err
	default:
		return fmt.Errorf("berkas tidak didukung untuk migrasi: %s", path)
	}
}

func migrasiV3Warnings(path string) []string {
	if !strings.EqualFold(filepath.Ext(path), ".idn") {
		return nil
	}
	data, err := os.ReadFile(path) //nolint:gosec // path diberikan pengguna
	if err != nil {
		return nil
	}
	var warnings []string
	seen := make(map[string]bool)
	add := func(warning string) {
		if !seen[warning] {
			seen[warning] = true
			warnings = append(warnings, warning)
		}
	}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
			continue
		}
		if strings.Contains(trimmed, "%") {
			add("operator '%' v3 hanya untuk Bulat; periksa pemakaian Angka")
		}
		if strings.Contains(trimmed, "tipe(") && strings.Contains(trimmed, "\"angka\"") {
			add("tipe literal integer kini \"bulat\"; perbarui perbandingan \"angka\"")
		}
		if strings.Contains(trimmed, "ke_angka(") {
			add("ke_angka selalu menghasilkan Angka; pertimbangkan ke_bulat")
		}
		if strings.Contains(trimmed, "matematika.bulat(") {
			add("matematika.bulat kini menghasilkan Bulat")
		}
	}
	return warnings
}
