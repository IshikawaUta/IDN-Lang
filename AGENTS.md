# Prompt: Pembangunan Bahasa Pemrograman IDN

## 1. Peran dan Tujuan

Anda adalah software engineer yang berpengalaman dalam Go dan desain bahasa pemrograman. Bangun **IDN**, bahasa pemrograman dinamis berorientasi objek dengan sintaks bahasa Indonesia, berupa interpreter tree-walking yang ditulis dengan Go 1.22+. Berkas sumber IDN berekstensi `.idn`.

## 2. Pertanyaan Awal

Sebelum memulai Fase 0, tanyakan semua hal berikut sekaligus dan tunggu jawabannya:

1. Apa nama module Go (`github.com/<user>/idn`)?
2. Lisensi apa yang dipakai (MIT atau Apache 2.0)?
3. Apakah remote Git sudah tersedia dan dapat menerima push?
4. Apakah status dan artefak GitHub Actions dapat diakses untuk verifikasi?

## 3. Arsitektur

Alur eksekusi: `Kode sumber → Lexer → Parser → AST → Evaluator → Hasil`

```text
idn/
├── cmd/idn/           # CLI dan REPL
├── token/             # Definisi token
├── lexer/             # Analisis leksikal
├── ast/               # Node AST
├── parser/            # Pratt dan recursive descent
├── object/            # Nilai runtime dan environment
├── evaluator/         # Eksekusi AST
├── stdlib/            # Fungsi dan modul bawaan
├── examples/          # Contoh program
├── docs/              # Dokumentasi
│   └── laporan/       # Laporan pengerjaan per fase
└── .github/workflows/ # CI dan rilis
```

- `Environment` berada di paket `object` untuk mencegah siklus impor antara nilai fungsi dan scope.
- Paket `object` tidak boleh mengimpor paket `evaluator`.
- Fungsi bawaan bertipe `object.Builtin`. Paket `stdlib` tidak boleh mengimpor `evaluator`. Pemanggilan fungsi IDN dari `stdlib` (misalnya `petakan` dan `saring`) dilakukan lewat callback yang di-inject oleh evaluator.

## 4. Spesifikasi Dasar Bahasa

- **Keyword:** `var`, `tetap`, `fungsi`, `kembalikan`, `jika`, `lainnya`, `selama`, `untuk`, `dalam`, `berhenti`, `lanjutkan`, `kelas`, `induk`, `baru`, `diri`, `coba`, `tangkap`, `lempar`, `impor`, `benar`, `salah`, `kosong`.
- **Titik koma:** opsional. `(` atau `[` di awal baris baru tidak melanjutkan ekspresi sebelumnya. `kembalikan` tanpa nilai pada baris yang sama menghasilkan `kosong`.
- **Blok:** menggunakan `{ }`. `{` di awal statement dibaca sebagai blok, bukan literal peta.
- **Deklarasi:** `var x = 1` dan `tetap y = 2`.
  - Scope berlaku per blok.
  - Shadowing diperbolehkan, termasuk terhadap fungsi bawaan.
  - Deklarasi ulang dalam scope yang sama, assignment ke variabel yang belum dideklarasikan, dan assignment ulang ke konstanta menghasilkan error.
  - Isi daftar atau peta yang disimpan sebagai konstanta tetap dapat diubah.
- **Fungsi:** `fungsi nama(a, b) { ... }` atau anonim `fungsi(a) { ... }`. Metode ditulis dengan `fungsi` di dalam blok kelas. Jumlah argumen harus sesuai dengan jumlah parameter.
- **Percabangan:** `jika kondisi { } lainnya jika kondisi { } lainnya { }`.
- **Perulangan:** `selama kondisi { }` dan `untuk x dalam koleksi { }`. Pada daftar, `x` adalah elemen; pada peta, kunci; pada teks, karakter. `berhenti` dan `lanjutkan` hanya berlaku di dalam perulangan.
- **Daftar dan peta:** `[1, 2]` dan `{"a": 1}`.
  - Indeks dimulai dari 0.
  - Kunci peta berupa Teks, Angka, atau Boolean.
  - Urutan peta mengikuti urutan penyisipan, termasuk pada `kunci`, `nilai`, dan `untuk`.
  - Indeks di luar batas atau kunci yang tidak ada menghasilkan error.
- **Angka:** seluruhnya `float64`, sehingga `5 / 2` menghasilkan `2.5`. Bilangan bulat presisi penuh hingga 2^53. Nilai `2.0` ditampilkan sebagai `2`.
- **Modulus:** operator `%` mengikuti `math.Mod`, sehingga `5.5 % 2` menghasilkan `1.5`.
- **Truthiness:** hanya `salah` dan `kosong` yang bernilai salah.
- **Operator:**
  - `+` hanya untuk Angka+Angka, Teks+Teks, atau Daftar+Daftar.
  - Operator aritmetika lain hanya untuk Angka.
  - `<`, `>`, `<=`, `>=` hanya untuk sesama Angka atau sesama Teks.
  - `==` dan `!=` membandingkan nilai untuk Angka, Teks, Boolean, dan Kosong, serta referensi untuk tipe lain.
  - `&&` dan `||` bersifat short-circuit dan menghasilkan Boolean.
- **Pewarisan:** tunggal, dengan `kelas Anak induk Induk { ... }`. Metode induk dipanggil dengan `induk.nama(args)`, termasuk `induk.init(args)`.
- **Konstruktor:** `baru Kelas(args)` mengalokasikan instans, lalu memanggil `init(args)` jika ada. Field instans dibuat melalui `diri.nama = nilai`.
- **Error:** `coba { ... } tangkap (e) { ... }` dan `lempar nilai`. `e` berisi nilai yang dilempar. Untuk error runtime bawaan, `e` berupa Teks pesan error.
- **Batas eksekusi:** batasi kedalaman rekursi (misalnya 10.000), kedalaman parsing, dan penelusuran struktur yang merujuk dirinya sendiri. Pelanggaran menghasilkan error IDN, bukan crash.
- **Fungsi global:** fungsi umum, daftar, teks, dan peta tersedia tanpa `impor`.
- **Modul bawaan:** `matematika`, `waktu`, dan `berkas` diakses melalui `impor "nama_modul"`.
- **Modul lokal:** `impor "./nama_berkas"`, relatif terhadap berkas yang mengimpor. Semua definisi tingkat atas diekspor dan diakses dengan `nama_berkas.nama`. Impor melingkar menghasilkan error.

### 4.1 Detail Sintaks

- **Presedensi**, dari terendah: `||`; `&&`; `== !=`; `< > <= >=`; `+ -`; `* / %`; unary `! -`; pemanggilan, indeks, dan field. Operator biner bersifat asosiatif kiri.
- **Assignment** adalah statement, bukan ekspresi. `+=`, `-=`, `++`, dan `--` tidak didukung.
- **Kurung** pada kondisi bersifat opsional sebagai pengelompokan ekspresi biasa.
- **Angka literal:** desimal saja, tanpa notasi eksponen atau pemisah ribuan.
- **Escape teks:** `\n`, `\t`, `\r`, `\\`, `\"`, `\'`. Escape lain menghasilkan error. Teks backtick tidak memproses escape.
- **Koma di akhir** elemen daftar atau peta diperbolehkan.
- **`impor`** hanya boleh di tingkat atas. Nama modul lokal adalah nama berkas tanpa ekstensi dan harus berupa identifier yang valid.

### 4.2 Detail Semantik

- Argumen dievaluasi dari kiri ke kanan. Daftar, peta, dan instans diteruskan sebagai referensi.
- Fungsi tanpa `kembalikan` menghasilkan `kosong`.
- Setiap iterasi `untuk` membuat variabel baru, sehingga closure menangkap nilai iterasinya. Mengubah koleksi saat diiterasi tidak memengaruhi iterasi yang sedang berjalan.
- Akses field mencari field instans, lalu metode di rantai induk. Field atau metode yang tidak ada menghasilkan error. Metode yang diambil sebagai nilai tetap terikat pada `diri`.
- `diri` hanya berlaku di dalam metode, dan `induk` hanya di dalam metode kelas yang memiliki induk. Nilai kembalian `init` diabaikan.
- Pembagian atau modulus dengan nol menghasilkan error.
- `lempar` yang tidak ditangkap menghentikan program dengan error runtime.

### 4.3 Fungsi Bawaan

- `cetak(...)` menerima banyak argumen, dipisah spasi dan diakhiri baris baru. `masukan(prompt)` menerima prompt opsional.
- `tipe(x)` menghasilkan `"angka"`, `"teks"`, `"boolean"`, `"kosong"`, `"daftar"`, `"peta"`, `"fungsi"`, `"kelas"`, `"instans"`, atau `"modul"`.
- `ke_teks` memakai tampilan yang sama dengan `cetak`: `benar`, `salah`, `kosong`, `[1, "a"]`, `{"a": 1}`, `<instans Nama>`. `ke_boolean` mengikuti aturan truthiness.
- Daftar: `tambah(d, x)`, `hapus(d, i)` (menghasilkan elemen yang dihapus), `sisip(d, i, x)`, `urutkan(d)` (hanya semua Angka atau semua Teks), `balik(d)`, `petakan(d, f)`, `saring(d, f)`.
- Teks: `pisah(t, pemisah)`, `gabung(d, pemisah)`, `potong(t, awal, akhir)` (`akhir` tidak disertakan), `besar(t)`, `kecil(t)`, `ganti(t, lama, baru)` (semua kemunculan), `cari(t, sub)` (indeks pertama atau `-1`).
- Peta: `kunci(p)`, `nilai(p)`, `punya(p, k)`.
- `matematika`: `akar(x)`, `pangkat(x, y)`, `bulat(x)` (pembulatan terdekat), `acak()` (rentang 0 sampai kurang dari 1), dan konstanta `pi`.
- `berkas`: `baca(path)`, `tulis(path, isi)` (menimpa), `ada(path)`. Path relatif dihitung dari direktori kerja.
- Jumlah atau tipe argumen yang salah menghasilkan error runtime.

## 5. Format Pesan Error

Error sintaks:

```text
Kesalahan Sintaks pada main.idn baris 12, kolom 5:
  diharapkan ')' tetapi menemukan '}'
```

Error runtime:

```text
Kesalahan Runtime pada titik.idn baris 8, kolom 12:
  tidak dapat memanggil metode 'jarak' pada nilai bertipe Teks
Jejak pemanggilan:
  di metode Titik.hitung (titik.idn:8)
  di program utama (main.idn:20)
```

## 6. Todo List Pengerjaan

### Fase 0: Persiapan Proyek
- [ ] 0.1 Inisialisasi repositori dengan `git init`.
- [ ] 0.2 Buat `go.mod` sesuai jawaban nama module.
- [ ] 0.3 Buat struktur direktori sesuai bagian 3, dengan `cmd/idn/main.go` minimal agar CI memiliki paket untuk diperiksa.
- [ ] 0.4 Buat `Makefile` dengan target `build`, `test`, `lint`, `run`, `repl`, dan `clean`.
- [ ] 0.5 Buat `.gitignore` untuk binary, coverage, dan vendor.
- [ ] 0.6 Buat konfigurasi lint ketat di `.golangci.yml`.
- [ ] 0.7 Buat kerangka awal `README.md`.
- [ ] 0.8 Siapkan GitHub Actions CI untuk `go test ./...` dan `golangci-lint run` yang berjalan pada setiap push.
- [ ] 0.9 Commit: `chore: inisialisasi proyek IDN`.

### Fase 1: Token dan Lexer
- [ ] 1.1 Definisikan `TokenType` dan struct `Token{Type, Literal, Line, Col}`.
- [ ] 1.2 Definisikan token keyword, identifier, angka, teks, operator, delimiter, `EOF`, dan `ILLEGAL`.
- [ ] 1.3 Buat `lexer.New(input string) *Lexer`.
- [ ] 1.4 Implementasikan `NextToken()` untuk:
  - whitespace dan komentar (`#`, `//`)
  - angka bulat dan desimal
  - teks dengan kutip ganda atau tunggal beserta escape
  - identifier Unicode dan keyword
  - operator `+ - * / % == != < > <= >= = && || !`
  - delimiter `( ) { } [ ] , ; . :`
- [ ] 1.5 Dukung teks multi-baris dengan backtick.
- [ ] 1.6 Lacak baris dan kolom secara akurat.
- [ ] 1.7 Tulis minimal 30 kasus uji, termasuk karakter tak dikenal dan teks yang tidak ditutup.
- [ ] 1.8 Commit: `feat(lexer): implementasi lexer IDN`.

### Fase 2: AST dan Parser
- [ ] 2.1 Definisikan interface `Node`, `Statement`, dan `Expression`.
- [ ] 2.2 Buat node statement: `Program`, `VarStmt`, `ConstStmt`, `AssignStmt`, `IfStmt`, `WhileStmt`, `ForStmt`, `BreakStmt`, `ContinueStmt`, `ReturnStmt`, `FuncStmt`, `ClassStmt`, `TryStmt`, `ThrowStmt`, `ImportStmt`, `ExprStmt`, `BlockStmt`.
- [ ] 2.3 Buat node expression: `Identifier`, `NumberLit`, `StringLit`, `BoolLit`, `NilLit`, `ArrayLit`, `MapLit`, `PrefixExpr`, `InfixExpr`, `CallExpr`, `IndexExpr`, `FieldExpr`, `NewExpr`, `FuncLit`, `SelfExpr`, `SuperExpr`.
- [ ] 2.4 Buat `parser.New(lexer)` dan `ParseProgram() *ast.Program`.
- [ ] 2.5 Implementasikan Pratt parsing dengan tabel presedensi.
- [ ] 2.6 Implementasikan recursive descent untuk statement.
- [ ] 2.7 Parse kelas, pewarisan, fungsi, dan metode.
- [ ] 2.8 Parse `jika`, `lainnya jika`, dan `lainnya`.
- [ ] 2.9 Parse `selama`, `untuk ... dalam ...`, `berhenti`, dan `lanjutkan`. `berhenti` atau `lanjutkan` di luar perulangan, serta `kembalikan` di luar fungsi, menghasilkan error sintaks.
- [ ] 2.10 Parse `coba`, `tangkap`, dan `lempar`.
- [ ] 2.11 Parse `impor`.
- [ ] 2.12 Tampilkan error sintaks sesuai format bagian 5.
- [ ] 2.13 Tulis minimal 40 kasus uji, termasuk error sintaks.
- [ ] 2.14 Commit: `feat(parser): implementasi parser IDN`.

### Fase 3: Sistem Nilai, Objek, dan Scope
- [ ] 3.1 Definisikan interface `object.Value` dengan `Type() string` dan `Inspect() string`.
- [ ] 3.2 Implementasikan `Angka`, `Teks`, `Boolean`, `Kosong`, `Daftar`, `Peta` (mempertahankan urutan penyisipan), dan `Builtin`.
- [ ] 3.3 Buat `Environment` dengan penyimpanan nilai, penanda konstanta, dan `Outer *Environment`.
- [ ] 3.4 Implementasikan `Get`, `Set`, `Define`, dan `DefineConst`.
- [ ] 3.5 Implementasikan `Fungsi` yang menyimpan parameter, body AST, dan environment closure.
- [ ] 3.6 Implementasikan `Kelas` dengan nama, induk, dan metode.
- [ ] 3.7 Implementasikan `Instans` dengan kelas dan field.
- [ ] 3.8 Implementasikan `Modul` dengan nama dan ekspor.
- [ ] 3.9 Buat `LookupMethod` dengan penelusuran rantai induk.
- [ ] 3.10 Buat `NewInstance` yang hanya mengalokasikan instans dan map field kosong. Pemanggilan `init` menjadi tanggung jawab evaluator.
- [ ] 3.11 Tulis minimal 30 kasus uji, termasuk shadowing, scope bertingkat, konstanta, dan pewarisan metode.
- [ ] 3.12 Commit: `feat(object): implementasi nilai, objek, dan scope`.

### Fase 4: Evaluator Inti
- [ ] 4.1 Buat `Eval(node ast.Node, env *object.Environment) object.Value`.
- [ ] 4.2 Evaluasi literal dan identifier.
- [ ] 4.3 Evaluasi operator prefix dan infix sesuai bagian 4, termasuk error pembagian dan modulus dengan nol.
- [ ] 4.4 Evaluasi `var`, `tetap`, dan assignment ke variabel, field, atau indeks.
- [ ] 4.5 Evaluasi percabangan dan perulangan, termasuk iterasi daftar, peta, dan teks, serta `berhenti` dan `lanjutkan`.
- [ ] 4.6 Evaluasi fungsi, pemanggilan, closure, dan `kembalikan`.
- [ ] 4.7 Evaluasi definisi kelas dan `baru Kelas(args)` sesuai aturan konstruktor di bagian 4.
- [ ] 4.8 Evaluasi akses `diri` dan pemanggilan metode `induk`.
- [ ] 4.9 Evaluasi `coba`, `tangkap`, dan `lempar`.
- [ ] 4.10 Evaluasi impor modul lokal:
  - resolusi path relatif terhadap berkas pengimpor, bukan direktori kerja, termasuk impor bertingkat
  - cache berdasarkan path absolut yang dinormalisasi
  - deteksi impor melingkar dengan stack modul yang sedang dimuat
- [ ] 4.11 Implementasikan stack trace runtime sesuai format bagian 5.
- [ ] 4.12 Tulis minimal 60 kasus uji, termasuk seluruh fitur OOP dan impor.
- [ ] 4.13 Terapkan batas eksekusi sesuai bagian 4 dan uji bahwa rekursi tak berujung serta daftar atau peta yang berisi dirinya sendiri tidak membuat interpreter crash.
- [ ] 4.14 Commit: `feat(evaluator): implementasi evaluator IDN`.

### Fase 5: Pustaka Bawaan
- [ ] 5.1 Fungsi umum: `cetak`, `masukan`, `panjang`, `tipe`, `ke_teks`, `ke_angka`, `ke_boolean`. `masukan` menghasilkan Teks, atau `kosong` saat EOF. `ke_angka` pada teks yang tidak valid menghasilkan error.
- [ ] 5.2 Buat input `masukan` dan output `cetak` dapat di-inject melalui `io.Reader` dan `io.Writer`, dengan default `os.Stdin` dan `os.Stdout`.
- [ ] 5.3 Fungsi daftar: `tambah`, `hapus`, `sisip`, `urutkan`, `balik`, `petakan`, `saring`. `tambah`, `hapus` (berdasarkan indeks), `sisip`, `urutkan`, dan `balik` mengubah daftar asli. `petakan` dan `saring` menghasilkan daftar baru.
- [ ] 5.4 Fungsi teks: `pisah`, `gabung`, `potong`, `besar`, `kecil`, `ganti`, `cari`. Posisi dan panjang teks dihitung per karakter Unicode.
- [ ] 5.5 Fungsi peta: `kunci`, `nilai`, `punya`.
- [ ] 5.6 Modul `matematika`: `akar`, `pangkat`, `bulat`, `acak`, `pi`.
- [ ] 5.7 Modul `waktu`:
  - `sekarang()` menghasilkan Unix timestamp dalam detik
  - `tidur(detik)` menghentikan eksekusi sementara
  - `format(timestamp, pola)` menerima placeholder `YYYY`, `MM`, `DD`, `HH`, `mm`, `ss` dalam zona waktu lokal
- [ ] 5.8 Modul `berkas`: `baca`, `tulis`, `ada`.
- [ ] 5.9 Hubungkan modul bawaan dengan mekanisme `impor`.
- [ ] 5.10 Tulis minimal 30 kasus uji.
- [ ] 5.11 Commit: `feat(stdlib): pustaka bawaan IDN`.

### Fase 6: CLI dan REPL
- [ ] 6.1 Buat perintah `run`, `eval`, `repl`, dan `version`.
- [ ] 6.2 `idn run file.idn` menjalankan berkas dan menampilkan error dengan rapi.
- [ ] 6.3 `idn eval "kode"` mengevaluasi kode satu baris.
- [ ] 6.4 `idn repl` mendukung prompt `idn>`, riwayat, multi-baris, dan perintah keluar.
- [ ] 6.5 REPL menampilkan hasil dan error tanpa crash.
- [ ] 6.6 Gunakan warna ANSI (error merah, hasil hijau) hanya jika stream tujuan adalah TTY dan `NO_COLOR` tidak diset.
- [ ] 6.7 Gunakan exit code bukan nol saat terjadi error.
- [ ] 6.8 Tulis minimal 10 kasus uji integrasi.
- [ ] 6.9 Commit: `feat(cli): CLI dan REPL IDN`.

### Fase 7: Contoh Program dan Dokumentasi
- [ ] 7.1 Buat contoh berikut di `examples/`:
  - `halo.idn`, `faktorial.idn`, `fibonacci.idn`, `fizzbuzz.idn`
  - `kelas_dasar.idn`, `pewarisan.idn`, `polimorfisme.idn`, `closure.idn`
  - `daftar_peta.idn`, `penanganan_error.idn`, `stack.idn`, `urutkan.idn`
  - `kalkulator.idn`, `kalkulator_matematika.idn`, `tebak_angka.idn`
  - `lingkaran.idn`, `kendaraan.idn`, `bank.idn`, `json_sederhana.idn`
  - `modul/` berisi program multi-berkas dengan `main.idn`
- [ ] 7.2 Tulis `README.md` lengkap berbahasa Indonesia.
- [ ] 7.3 Tulis `docs/bahasa.md` sebagai referensi sintaks dan keyword.
- [ ] 7.4 Tulis `docs/tutorial.md`.
- [ ] 7.5 Tulis `docs/arsitektur.md` untuk kontributor.
- [ ] 7.6 Verifikasi semua contoh, termasuk `modul/main.idn`, melalui test otomatis. Sediakan input simulasi untuk program interaktif dan buat angka acak dapat dikendalikan saat test.
- [ ] 7.7 Commit: `docs: contoh program dan dokumentasi lengkap`.

### Fase 8: Pengujian Menyeluruh dan Kualitas
- [ ] 8.1 Jalankan `go test ./... -cover -coverprofile=coverage.out` dan capai total coverage minimal 80%.
- [ ] 8.2 Jalankan `golangci-lint run` dan perbaiki semua isu.
- [ ] 8.3 Tulis test end-to-end yang memverifikasi output program IDN.
- [ ] 8.4 Tulis fuzz test di `lexer/fuzz_test.go` dan `parser/fuzz_test.go`, lalu jalankan masing-masing:
  - `go test ./lexer -fuzz=FuzzLexer -fuzztime=30s`
  - `go test ./parser -fuzz=FuzzParser -fuzztime=30s`
- [ ] 8.5 Uji REPL: error, multi-baris, dan keluar.
- [ ] 8.6 Uji berkas tidak ada, error sintaks, dan error runtime.
- [ ] 8.7 Buat benchmark evaluator, misalnya Fibonacci.
- [ ] 8.8 Perbaiki semua bug yang ditemukan.
- [ ] 8.9 Commit: `test: pengujian menyeluruh dan perbaikan`.

### Fase 9: Rilis v1.0.0
- [ ] 9.1 Buat `CHANGELOG.md` dengan entri v1.0.0.
- [ ] 9.2 Buat `.goreleaser.yml` untuk Linux, macOS, dan Windows (amd64 dan arm64).
- [ ] 9.3 Buat workflow GitHub Actions untuk rilis berdasarkan tag.
- [ ] 9.4 Buat `LICENSE` sesuai jawaban pengguna.
- [ ] 9.5 Buat `CONTRIBUTING.md`.
- [ ] 9.6 Tambahkan pengumuman rilis di `README.md`.
- [ ] 9.7 Uji dengan `goreleaser release --snapshot --clean`.
- [ ] 9.8 Commit: `chore(release): v1.0.0`.
- [ ] 9.9 Setelah mendapat persetujuan pengguna, buat tag `v1.0.0`, lalu dorong commit dan tag ke remote. Jika remote atau kredensial tidak tersedia, tandai terhambat dan jangan memaksa push.
- [ ] 9.10 Verifikasi workflow dan artefak rilis. Jika tidak dapat diakses, tandai terhambat dan sertakan hasil snapshot lokal.

### Fase 10: Peningkatan Pasca-1.0 (Opsional)
- [ ] 10.1 Bytecode VM.
- [ ] 10.2 Mixin atau multiple inheritance.
- [ ] 10.3 Refleksi dan metaprogramming.
- [ ] 10.4 Package manager sederhana.
- [ ] 10.5 Language Server Protocol (LSP).
- [ ] 10.6 Formatter `idn fmt`.
- [ ] 10.7 Debugger `idn debug`.

## 7. Aturan Eksekusi

1. Kerjakan secara berurutan dari Fase 0 sampai Fase 9. Fase 10 hanya dikerjakan jika diminta.
2. Tandai checkbox selesai hanya setelah hasilnya diverifikasi. Kode harus disertai test yang lulus.
3. Pada setiap fase, dengan urutan berikut:
   - sebelum commit fase, jalankan `go test ./...` (mulai Fase 1) dan `golangci-lint run`, lalu perbaiki semua isu
   - setelah commit fase, jika remote tersedia, push dan periksa hasil CI bila dapat diakses
   - buat berkas laporan sesuai bagian 8, dan jangan lanjut ke fase berikutnya sebelum berkas tersebut dibuat
4. Jika ada keputusan desain yang ambigu, tanyakan sebelum mengimplementasikan. Catat keputusannya di `docs/bahasa.md`.
5. Perbaiki bug dari fase sebelumnya saat ditemukan dan catat dalam laporan.
6. Gunakan Conventional Commits, minimal satu commit per fase.
7. Tulis komentar hanya untuk hal yang tidak jelas dari kode.
8. Gunakan bahasa Inggris untuk identifier Go. Pengecualian hanya untuk tipe runtime `Angka`, `Teks`, `Boolean`, `Kosong`, `Daftar`, `Peta`, `Fungsi`, `Kelas`, `Instans`, dan `Modul`. Gunakan bahasa Indonesia untuk keyword, pesan error, dan nama stdlib.
9. Pilih pendekatan yang lebih sederhana dan mudah diuji.
10. Jangan mengklaim test, push, atau rilis berhasil jika belum dijalankan. Laporkan hambatan apa adanya.
11. Setelah Fase 9, jalankan ulang seluruh test dan lint, lalu buat laporan akhir proyek.
12. Minta persetujuan pengguna sebelum membuat atau mendorong tag rilis.
13. Dilarang force push, mengubah riwayat yang sudah di-push, mengubah berkas di luar direktori proyek, atau meng-commit kredensial.
14. Kunci versi `golangci-lint`, `goreleaser`, dan GitHub Actions. Tanyakan dulu sebelum memasang tool di mesin pengguna.
15. Workflow GitHub Actions memakai izin minimal. `contents: write` hanya untuk workflow rilis.

## 8. Laporan

### Berkas Laporan

Setiap laporan disimpan sebagai berkas Markdown terpisah di `docs/laporan/`:

| Fase | Nama berkas |
|---|---|
| 0 | `fase-00-persiapan.md` |
| 1 | `fase-01-lexer.md` |
| 2 | `fase-02-parser.md` |
| 3 | `fase-03-objek-scope.md` |
| 4 | `fase-04-evaluator.md` |
| 5 | `fase-05-stdlib.md` |
| 6 | `fase-06-cli-repl.md` |
| 7 | `fase-07-contoh-dokumentasi.md` |
| 8 | `fase-08-pengujian.md` |
| 9 | `fase-09-rilis.md` |
| 10 (jika diminta) | `fase-10-peningkatan.md` |
| Akhir proyek | `laporan-akhir.md` |

### Ketentuan

- Jangan menggabungkan beberapa fase dalam satu berkas.
- Buat laporan juga jika status fase Sebagian atau Terhambat. Perbarui berkas yang sama setelah pekerjaan dilanjutkan.
- Buat laporan setelah commit fase, lalu commit laporan secara terpisah: `docs(laporan): laporan fase <nomor>`.
- Untuk Fase 9, buat laporan setelah verifikasi rilis, lalu commit dan push laporan tanpa memindahkan tag `v1.0.0`.
- Di chat, cukup tampilkan status singkat, lokasi berkas laporan, dan pertanyaan jika ada.
- `laporan-akhir.md` memuat ringkasan status setiap fase, hasil test dan lint terakhir, coverage, status rilis, serta masalah yang belum selesai.

### Format Laporan Fase

```markdown
# Laporan Fase <nomor>: <nama>

- **Tanggal:** ...
- **Status:** Selesai / Sebagian / Terhambat

## Pekerjaan Selesai
...

## Berkas yang Dibuat atau Diubah
...

## Hasil Test
Perintah, jumlah lulus/gagal, coverage, hasil lint, dan status CI.

## Bug yang Diperbaiki
...

## Commit
Hash dan pesan commit fase.

## Kendala atau Pertanyaan
...

## Langkah Berikutnya
...
```

## 9. Aturan Proyek IDN v2

- **Baseline dan rilis aktif:** baseline historis `v1.1.2`; rilis aktif `v3.2.0`. Sumber keputusan ada di `docs/v2/spesifikasi.md`, prosedur rilis patch di `docs/rilis-patch.md`, dan daftar kerja di `TODO-v3.md`.
- **Urutan fase:** kerjakan Fase 11–20 secara berurutan. Jangan melompati fase atau memulai Fase 21 kecuali diminta pengguna.
- **Laporan:** setiap fase membuat atau memperbarui `docs/laporan/fase-XX-*.md` sesuai nama di `TODO-v3.md`; commit laporan terpisah `docs(laporan): laporan fase <nomor>`. Setelah Fase 20, perbarui `docs/laporan/laporan-akhir.md`.
- **Verifikasi wajib sebelum commit fase:** `make verify-version`, `go test ./...`, `golangci-lint run`, dan `git diff --check`. Fase 18 dan 20 juga menjalankan fuzz lexer/parser, benchmark evaluator/VM, dan memastikan coverage minimal 80%.
- **Versi tunggal:** `version.Version` adalah sumber versi aplikasi, CLI, dan `serverInfo.version` LSP. Jangan menulis versi literal di paket Go lain. Versi rilis `3.2.0`; dokumen/konfigurasi kunci harus cocok dengan `version.Version` agar `verify-version` lulus.
- **Gate versi:** `version/version_test.go`, target `make verify-version`, dan langkah CI terkait wajib lulus. Jangan melemahkan gate untuk meloloskan rilis.
- **Kebijakan kompatibilitas v2:** tidak ada breaking change sintaks/semantik bahasa atau skema `idn.toml`/`idn.lock` v1. Tidak ada `--kompatibel-v1` atau dual-runtime permanen. Migrasi resmi melalui `idn migrasi [--check]`; cache `.idn/paket/` boleh dibangun ulang; format bytecode/VM internal tidak dijamin kompatibel; API Go internal/ekspor bebas berubah. Dokumentasikan perubahan di `docs/migrasi-v1-ke-v2.md`.
- **Rilis v3.2.0:** hanya setelah pengguna menyetujui. Sebelum tag, pastikan semua test/lint/fuzz/benchmark/`verify-version` lulus dan `version.Version` = `3.2.0`. Naikkan `version/version.go`, default `AppVersion` installer, serta versi terbaru di README, CHANGELOG, CONTRIBUTING, `docs/cli.md`, `docs/instalasi.md`, dan `docs/arsitektur.md`. Nama aset rilis `idn_3.2.0_*`.
- **Guard tag rilis:** workflow Release sudah memiliki job `guard` yang memeriksa tag `vX.Y.Z` sama dengan `v` + `version.Version` sebelum build dan installer; gagal bila tidak cocok. Jangan menonaktifkan guard. Jangan membuat atau mendorong tag tanpa persetujuan, jangan memindahkan tag terbit, dan jangan force push.
- **Pipeline rilis:** pertahankan GoReleaser v2.20.7, GoReleaser target 6 platform, Inno Setup 6.7.1, dan perilaku installer Windows (shortcut REPL, `PATH` otomatis, pembersihan saat uninstall). Workflow memakai izin minimal; `contents: write` hanya di workflow rilis.
- **Bahasa dan gaya:** identifier Go berbahasa Inggris kecuali tipe runtime (`Angka`, `Teks`, `Boolean`, `Kosong`, `Daftar`, `Peta`, `Fungsi`, `Kelas`, `Instans`, `Modul`); keyword, pesan error, dan nama stdlib berbahasa Indonesia. Jangan menambah komentar untuk hal yang jelas.
- **Penamaan berkas:** jangan membuat nama berkas kode, tes, atau dokumen non-laporan berdasarkan nomor fase (misalnya `fase23.go` atau `proposal-fase-24.md`). Gunakan nama berdasarkan topik atau fungsi. Pengecualian: berkas laporan fase wajib mengikuti pola `docs/laporan/fase-XX-*.md` sesuai daftar di `TODO-v3.md`.
- **Laporan hasil:** jangan mengklaim test, push, CI, atau rilis berhasil tanpa menjalankannya; cantumkan commit, hasil verifikasi, dan hambatan apa adanya di laporan fase.
