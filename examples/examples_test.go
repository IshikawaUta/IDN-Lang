package examples

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/lexer"
	"github.com/IshikawaUta/IDN-Lang/object"
	"github.com/IshikawaUta/IDN-Lang/paket"
	"github.com/IshikawaUta/IDN-Lang/parser"
	"github.com/IshikawaUta/IDN-Lang/stdlib"
)

func runExample(t *testing.T, filename, input string, randFloat func() float64) string {
	t.Helper()
	data, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	ev := evaluator.New()
	ev.SetFilename(filename)
	var out bytes.Buffer
	cfg := stdlib.Config{
		In:        strings.NewReader(input),
		Out:       &out,
		RandFloat: randFloat,
	}
	cfg.Call = ev.CallFromBuiltin
	builtins := stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	ev.SetGlobalEnvironment(builtins)
	env := object.NewEnclosedEnvironment(builtins)

	p := parser.New(lexer.New(string(data)))
	p.SetFilename(filename)
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse error in %s: %s", filename, errs[0].Error())
	}
	value := ev.Eval(program, env)
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatalf("runtime error in %s: %s", filename, runtimeErr.Error())
	}
	return out.String()
}

func expectedFizzBuzz() string {
	var b strings.Builder
	for i := 1; i <= 30; i++ {
		switch {
		case i%15 == 0:
			b.WriteString("FizzBuzz\n")
		case i%3 == 0:
			b.WriteString("Fizz\n")
		case i%5 == 0:
			b.WriteString("Buzz\n")
		default:
			b.WriteString(strconv.Itoa(i) + "\n")
		}
	}
	return b.String()
}

func TestExamples(t *testing.T) {
	fixedRand := func() float64 { return 0.5 }
	cases := []struct {
		name      string
		input     string
		randFloat func() float64
		want      string
	}{
		{"halo.idn", "", nil, "Halo, dunia!\n"},
		{"faktorial.idn", "", nil, "5! = 120\n10! = 3628800\n"},
		{"fibonacci.idn", "", nil, "Fibonacci: 0, 1, 1, 2, 3, 5, 8, 13, 21, 34\n"},
		{"fizzbuzz.idn", "", nil, expectedFizzBuzz()},
		{"kelas_dasar.idn", "", nil, "Belajar IDN (120 halaman)\nBelajar IDN (130 halaman)\n"},
		{"pewarisan.idn", "", nil, "Milo bersuara meong\nRex bersuara guk\n"},
		{"polimorfisme.idn", "", nil, "persegi: 16\nlingkaran: 28.26\n"},
		{"closure.idn", "", nil, "11\n12\n1\n"},
		{"daftar_peta.idn", "", nil,
			"Daftar: [\"jeruk\", \"anggur\", \"apel\", \"mangga\", \"pisang\"]\n" +
				"Jumlah: 5\n" +
				"Dihapus: apel\n" +
				"Sekarang: [\"jeruk\", \"anggur\", \"mangga\", \"pisang\"]\n" +
				"Kunci: [\"budi\", \"ani\", \"citra\"]\n" +
				"Nilai: [85, 95, 70]\n" +
				"Punya ani? benar\n"},
		{"penanganan_error.idn", "", nil,
			"5\nDitangkap: tidak bisa dibagi nol\nError runtime: pembagian dengan nol\nData error: tidak ditemukan\n"},
		{"stack.idn", "", nil,
			"Atas: 3\nAmbil: 3\nAmbil: 2\nKosong? salah\nSisa: [1]\nGagal: tumpukan kosong\n"},
		{"urutkan.idn", "", nil, "Angka: [1, 2, 5, 7, 9]\nNama: [\"ani\", \"budi\", \"zaki\"]\n"},
		{"kalkulator.idn", "12\n4\n+\n", nil, "Angka pertama: Angka kedua: Operasi (+, -, *, /): Hasil: 16\n"},
		{"kalkulator_matematika.idn", "", nil,
			"Akar 144: 12\n2 pangkat 10: 1024\nBulat 3.7: 4\nLuas lingkaran r=5: 78.54\n"},
		{"tebak_angka.idn", "3\n8\n6\n", fixedRand,
			"Tebak angka 1-10: Terlalu kecil\nTebak angka 1-10: Terlalu besar\nTebak angka 1-10: Benar dalam 3 percobaan\n"},
		{"lingkaran.idn", "", nil, "Luas: 153.94\nKeliling: 43.98\n"},
		{"kendaraan.idn", "", nil,
			"Avanza (120 km/jam)\nAvanza bergerak di jalan raya\nSupra (80 km/jam)\nSupra bergerak di gang\n"},
		{"bank.idn", "", nil, "Ani: 150000\nGagal: saldo tidak cukup\nAni: 120000\n"},
		{"json_sederhana.idn", "", nil,
			"{\"nama\":\"IDN\",\"versi\":1,\"aktif\":true,\"fitur\":[\"oop\",\"closure\",\"modul\"],\"meta\":{\"kunci\":\"nilai\",\"kosong\":null}}\n"},
		{"mixin.idn", "", nil,
			"Boni terbang tinggi\nBoni berenang cepat\nBoni terbang tinggi dan Boni berenang cepat\n"},
		{"refleksi.idn", "", nil,
			"Produk\n[\"harga\", \"nama\"]\n[\"diskon\", \"init\", \"label\"]\nbenar\nBuku: 80000\n60000\nBuku: 100000\n"},
		{"modul/main.idn", "", nil, "Halo, IDN!\nKuadrat 7: 49\nVersi modul: 1.0\n"},
		{"kompatibel_v2.idn", "", nil, "IDN v2 kompatibel: program, modul, paket\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := runExample(t, tc.name, tc.input, tc.randFloat)
			if got != tc.want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestKalkulatorSpecialInputs(t *testing.T) {
	got := runExample(t, "kalkulator.idn", "10\n0\n/\n", nil)
	want := "Angka pertama: Angka kedua: Operasi (+, -, *, /): Tidak dapat membagi dengan nol\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	got = runExample(t, "kalkulator.idn", "7\n3\n%\n", nil)
	want = "Angka pertama: Angka kedua: Operasi (+, -, *, /): Operasi tidak dikenal\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestTebakAngkaEOF(t *testing.T) {
	got := runExample(t, "tebak_angka.idn", "", func() float64 { return 0.5 })
	want := "Tebak angka 1-10: Permainan selesai.\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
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

func TestPaketExample(t *testing.T) {
	root := t.TempDir()
	copyExampleTree(t, "paket", root)
	if _, err := paket.Install(root); err != nil {
		t.Fatal(err)
	}
	modules, err := paket.ModulePaths(root)
	if err != nil {
		t.Fatal(err)
	}
	mainPath := filepath.Join(root, "main.idn")
	data, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatal(err)
	}
	ev := evaluator.New()
	ev.SetFilename(mainPath)
	var out bytes.Buffer
	cfg := stdlib.Config{
		In:        strings.NewReader(""),
		Out:       &out,
		RandFloat: func() float64 { return 0.5 },
	}
	cfg.Call = ev.CallFromBuiltin
	builtins := stdlib.NewEnvironment(cfg)
	ev.RegisterModules(stdlib.NewModules(cfg))
	for name, path := range modules {
		ev.RegisterPackageModule(name, path)
	}
	ev.SetGlobalEnvironment(builtins)
	env := object.NewEnclosedEnvironment(builtins)
	p := parser.New(lexer.New(string(data)))
	p.SetFilename(mainPath)
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("parse error: %s", errs[0].Error())
	}
	value := ev.Eval(program, env)
	if runtimeErr, ok := value.(*evaluator.RuntimeError); ok {
		t.Fatal(runtimeErr.Error())
	}
	want := "Halo dari paket, IDN!\nHasil 6 * 7: 42\n"
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}
