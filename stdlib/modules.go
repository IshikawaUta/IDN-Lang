package stdlib

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/IshikawaUta/IDN-Lang/object"
)

func NewModules(cfg Config) map[string]*object.Modul { //nolint:gocritic // API publik menerima nilai Config
	cfg = normalizeConfig(cfg)
	return map[string]*object.Modul{
		"matematika": newMatematikaModule(cfg),
		"waktu":      newWaktuModule(cfg),
		"berkas":     newBerkasModule(cfg),
		"refleksi":   newRefleksiModule(cfg),
		"json":       newJSONModule(),
		"sistem":     newSistemModule(cfg),
		"path":       newPathModule(),
		"regex":      newRegexModule(),
		"http":       newHTTPModule(cfg),
		"uji":        newUjiModule(),
		"kripto":     newKriptoModule(),
	}
}

func newMatematikaModule(cfg Config) *object.Modul { //nolint:gocritic // nilai Config digunakan modul
	randFloat := cfg.RandFloat
	if randFloat == nil {
		randFloat = rand.Float64 //nolint:gosec // bukan untuk keperluan keamanan
	}
	exports := map[string]object.Value{
		"pi": object.Angka(math.Pi),
		"akar": builtin("akar", func(args []object.Value) (object.Value, error) {
			if err := arity("akar", args, 1); err != nil {
				return nil, err
			}
			number, err := angkaArg("akar", args, 0)
			if err != nil {
				return nil, err
			}
			if number < 0 {
				return nil, errors.New("akar dari bilangan negatif tidak terdefinisi")
			}
			return object.Angka(math.Sqrt(number)), nil
		}),
		"pangkat": builtin("pangkat", func(args []object.Value) (object.Value, error) {
			if err := arity("pangkat", args, 2); err != nil {
				return nil, err
			}
			base, err := angkaArg("pangkat", args, 0)
			if err != nil {
				return nil, err
			}
			exponent, err := angkaArg("pangkat", args, 1)
			if err != nil {
				return nil, err
			}
			return object.Angka(math.Pow(base, exponent)), nil
		}),
		"bulat": builtin("bulat", func(args []object.Value) (object.Value, error) {
			if err := arity("bulat", args, 1); err != nil {
				return nil, err
			}
			number, err := angkaArg("bulat", args, 0)
			if err != nil {
				return nil, err
			}
			rounded := math.Round(number)
			if rounded > 9223372036854775807 || rounded < -9223372036854775808 {
				return nil, errors.New("nilai bulat di luar jangkauan")
			}
			return object.Bulat(int64(rounded)), nil
		}),
		"acak": builtin("acak", func(args []object.Value) (object.Value, error) {
			if err := arity("acak", args, 0); err != nil {
				return nil, err
			}
			return object.Angka(randFloat()), nil
		}),
	}
	return object.NewModul("matematika", exports)
}

func newWaktuModule(cfg Config) *object.Modul { //nolint:gocritic // nilai Config digunakan modul
	exports := map[string]object.Value{
		"sekarang": builtin("sekarang", func(args []object.Value) (object.Value, error) {
			if err := arity("sekarang", args, 0); err != nil {
				return nil, err
			}
			return object.Bulat(cfg.Now().Unix()), nil
		}),
		"tidur": builtin("tidur", func(args []object.Value) (object.Value, error) {
			if err := arity("tidur", args, 1); err != nil {
				return nil, err
			}
			seconds, err := angkaArg("tidur", args, 0)
			if err != nil {
				return nil, err
			}
			if math.IsNaN(seconds) || math.IsInf(seconds, 0) || seconds < 0 {
				return nil, errors.New("durasi tidur harus berupa Angka tidak negatif")
			}
			if err := unlocked(cfg, func() error {
				cfg.Sleep(time.Duration(seconds * float64(time.Second)))
				return nil
			}); err != nil {
				return nil, err
			}
			return object.Kosong{}, nil
		}),
		"format": builtin("format", func(args []object.Value) (object.Value, error) {
			if err := arity("format", args, 2); err != nil {
				return nil, err
			}
			timestamp, err := angkaArg("format", args, 0)
			if err != nil {
				return nil, err
			}
			pattern, err := teksArg("format", args, 1)
			if err != nil {
				return nil, err
			}
			if math.IsNaN(timestamp) || math.IsInf(timestamp, 0) {
				return nil, errors.New("timestamp tidak valid")
			}
			moment := time.Unix(int64(timestamp), 0).In(time.Local)
			replacer := strings.NewReplacer(
				"YYYY", moment.Format("2006"),
				"MM", moment.Format("01"),
				"DD", moment.Format("02"),
				"HH", moment.Format("15"),
				"mm", moment.Format("04"),
				"ss", moment.Format("05"),
			)
			return object.Teks(replacer.Replace(pattern)), nil
		}),
	}
	return object.NewModul("waktu", exports)
}

func newBerkasModule(cfg Config) *object.Modul { //nolint:gocritic // nilai Config digunakan modul
	check := func() error {
		if !cfg.allowBerkas() {
			return deny("berkas")
		}
		return nil
	}
	exports := map[string]object.Value{
		"baca": builtin("baca", func(args []object.Value) (object.Value, error) {
			if err := arity("baca", args, 1); err != nil {
				return nil, err
			}
			path, err := teksArg("baca", args, 0)
			if err != nil {
				return nil, err
			}
			if err := check(); err != nil {
				return nil, err
			}
			var data []byte
			var readErr error
			_ = unlocked(cfg, func() error {
				data, readErr = os.ReadFile(path) //nolint:gosec // path berasal dari program IDN
				return nil
			})
			if readErr != nil {
				return nil, fmt.Errorf("tidak dapat membaca berkas '%s': %w", path, readErr)
			}
			return object.Teks(string(data)), nil
		}),
		"tulis": builtin("tulis", func(args []object.Value) (object.Value, error) {
			if err := arity("tulis", args, 2); err != nil {
				return nil, err
			}
			path, err := teksArg("tulis", args, 0)
			if err != nil {
				return nil, err
			}
			content, err := teksArg("tulis", args, 1)
			if err != nil {
				return nil, err
			}
			if err := check(); err != nil {
				return nil, err
			}
			var writeErr error
			_ = unlocked(cfg, func() error {
				writeErr = os.WriteFile(path, []byte(content), 0o644) //nolint:gosec // path berasal dari program IDN
				return nil
			})
			if writeErr != nil {
				return nil, fmt.Errorf("tidak dapat menulis berkas '%s': %w", path, writeErr)
			}
			return object.Kosong{}, nil
		}),
		"ada": builtin("ada", func(args []object.Value) (object.Value, error) {
			if err := arity("ada", args, 1); err != nil {
				return nil, err
			}
			path, err := teksArg("ada", args, 0)
			if err != nil {
				return nil, err
			}
			if err := check(); err != nil {
				return nil, err
			}
			var statErr error
			_ = unlocked(cfg, func() error {
				_, statErr = os.Stat(path)
				return nil
			})
			if statErr == nil {
				return object.Boolean(true), nil
			}
			if errors.Is(statErr, os.ErrNotExist) {
				return object.Boolean(false), nil
			}
			return nil, fmt.Errorf("tidak dapat memeriksa berkas '%s': %w", path, statErr)
		}),
		"tambah": builtin("tambah", func(args []object.Value) (object.Value, error) {
			if err := arity("tambah", args, 2); err != nil {
				return nil, err
			}
			path, err := teksArg("tambah", args, 0)
			if err != nil {
				return nil, err
			}
			content, err := teksArg("tambah", args, 1)
			if err != nil {
				return nil, err
			}
			if err := check(); err != nil {
				return nil, err
			}
			var openErr, writeErr, closeErr error
			_ = unlocked(cfg, func() error {
				var file *os.File
				file, openErr = os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644) //nolint:gosec // path berasal dari program IDN
				if openErr != nil {
					return nil
				}
				_, writeErr = file.WriteString(content)
				closeErr = file.Close()
				return nil
			})
			if openErr != nil {
				return nil, fmt.Errorf("tidak dapat membuka berkas '%s': %w", path, openErr)
			}
			if writeErr != nil {
				return nil, fmt.Errorf("tidak dapat menambah isi berkas '%s': %w", path, writeErr)
			}
			if closeErr != nil {
				return nil, fmt.Errorf("tidak dapat menutup berkas '%s': %w", path, closeErr)
			}
			return object.Kosong{}, nil
		}),
		"hapus": builtin("hapus", func(args []object.Value) (object.Value, error) {
			if err := arity("hapus", args, 1); err != nil {
				return nil, err
			}
			path, err := teksArg("hapus", args, 0)
			if err != nil {
				return nil, err
			}
			if err := check(); err != nil {
				return nil, err
			}
			var removeErr error
			_ = unlocked(cfg, func() error {
				removeErr = os.Remove(path)
				return nil
			})
			if removeErr != nil {
				return nil, fmt.Errorf("tidak dapat menghapus berkas '%s': %w", path, removeErr)
			}
			return object.Kosong{}, nil
		}),
		"baris": builtin("baris", func(args []object.Value) (object.Value, error) {
			if err := arity("baris", args, 1); err != nil {
				return nil, err
			}
			path, err := teksArg("baris", args, 0)
			if err != nil {
				return nil, err
			}
			if err := check(); err != nil {
				return nil, err
			}
			var data []byte
			var readErr error
			_ = unlocked(cfg, func() error {
				data, readErr = os.ReadFile(path) //nolint:gosec // path berasal dari program IDN
				return nil
			})
			if readErr != nil {
				return nil, fmt.Errorf("tidak dapat membaca berkas '%s': %w", path, readErr)
			}
			content := strings.ReplaceAll(string(data), "\r\n", "\n")
			var lines []object.Value
			if content != "" {
				parts := strings.Split(content, "\n")
				if len(parts) > 0 && parts[len(parts)-1] == "" {
					parts = parts[:len(parts)-1]
				}
				for _, part := range parts {
					lines = append(lines, object.Teks(part))
				}
			}
			return object.NewDaftar(lines...), nil
		}),
		"direktori": builtin("direktori", func(args []object.Value) (object.Value, error) {
			if err := arity("direktori", args, 1); err != nil {
				return nil, err
			}
			path, err := teksArg("direktori", args, 0)
			if err != nil {
				return nil, err
			}
			if err := check(); err != nil {
				return nil, err
			}
			var entries []os.DirEntry
			var readErr error
			_ = unlocked(cfg, func() error {
				entries, readErr = os.ReadDir(path)
				return nil
			})
			if readErr != nil {
				return nil, fmt.Errorf("tidak dapat membaca direktori '%s': %w", path, readErr)
			}
			names := make([]object.Value, len(entries))
			for i, entry := range entries {
				names[i] = object.Teks(entry.Name())
			}
			return object.NewDaftar(names...), nil
		}),
	}
	return object.NewModul("berkas", exports)
}
