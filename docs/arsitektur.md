# Arsitektur IDN

Dokumen ini ditujukan untuk kontributor yang ingin memahami dan mengembangkan interpreter IDN.

## 1. Alur Eksekusi

```text
Kode sumber -> Lexer -> Parser -> AST -> Evaluator -> Hasil
```

- `token` mendefinisikan `TokenType` dan `Token{Type, Literal, Raw, Backtick, Line, Col}`.
- `lexer` mengubah teks menjadi token, termasuk `NEWLINE` untuk pemisah pernyataan.
- `parser` membangun AST dengan Pratt parsing untuk ekspresi dan recursive descent untuk statement.
- `ast` berisi node statement dan expression.
- `object` berisi nilai runtime, environment, kelas, instans, fungsi, modul, dan utilitas format.
- `evaluator` mengeksekusi AST, mengelola closure, stack trace, impor modul, dan batas eksekusi.
- `stdlib` menyediakan fungsi bawaan, refleksi privat, dan modul `matematika`, `waktu`, `berkas`, `refleksi`, `json`, `sistem`, `path`, `regex`, `http`, `uji`, `kripto`.
- `cmd/idn` menyediakan CLI, REPL, formatter, package manager, VM, debugger, dan LSP.
- `format` memformat sumber IDN secara kanonik berbasis token.
- `paket` mengelola manifest, lock, cache, dan pemasangan dependensi.
- `vm` mengompilasi AST menjadi instruksi lalu mengeksekusinya pada stack VM, termasuk opcode untuk interpolasi, destrukturisasi, `pilih`, assignment gabungan, parameter default/variadik/bernama, dan `akhirnya`.
- `lsp` menyediakan server Language Server Protocol (JSON-RPC) dengan diagnostik, hover, completion, dan document symbol.
- `version` menyimpan konstanta versi tunggal yang dipakai CLI dan LSP.
- `assets/` berisi ikon resmi; `installer/` berisi skrip Inno Setup untuk installer Windows.

## 2. Aturan Dependensi

- `Environment` berada di paket `object` untuk mencegah siklus impor antara nilai fungsi dan scope.
- `object` tidak mengimpor `evaluator`.
- `stdlib` tidak mengimpor `evaluator`.
- Pemanggilan fungsi IDN dari `stdlib` dilakukan melalui callback `stdlib.Config.Call` yang diisi oleh evaluator melalui `Evaluator.CallFromBuiltin`.
- Modul bawaan didaftarkan ke evaluator melalui `RegisterModules` tanpa evaluator mengimpor `stdlib`.
- `format` hanya bergantung pada pustaka standar Go (`unicode`, `os`, dan sejenisnya).
- `paket` hanya bergantung pada pustaka standar Go.
- `vm` boleh mengimpor `ast`, `object`, `evaluator` (untuk `RuntimeError` dan `StackFrame`), `parser`, `lexer`, dan `token`.
- `lsp` mengimpor `ast`, `lexer`, `parser`, dan `version` untuk diagnostik, hover, completion, document symbol, dan `serverInfo.version`.
- `version` tidak mengimpor paket internal proyek.

Alur ketergantungan utama:

```text
token <- lexer <- parser -> ast
ast <- object
object, ast <- evaluator
object <- stdlib
ast, object, evaluator, lexer, parser, token <- vm
ast, lexer, parser, version <- lsp
evaluator, stdlib, parser, lexer, object, vm, format, paket, lsp, version <- cmd/idn
```

## 3. Lexer

- Input diubah menjadi `[]rune` agar posisi dan identifier Unicode akurat.
- Baris dan kolom dilacak per karakter.
- `NEWLINE` dihasilkan untuk baris baru; parser memakainya untuk memisahkan statement dan menentukan kelanjutan ekspresi.
- Error leksikal dikembalikan sebagai token `ILLEGAL` dengan pesan yang dibaca parser.
- String mendukung escape terbatas dan backtick multi-baris mentah.

## 4. Parser

- `Parser` memuat seluruh token lebih dulu sehingga lookahead melewati baris baru mudah dilakukan.
- Ekspresi memakai tabel presedensi:

```text
|| < && < == != < < > <= >= < + - < * / % < prefix ! - < call/index/field
```

- Newline di dalam ekspresi:
  - Jika token non-newline berikutnya operator biner, ekspresi berlanjut.
  - Jika berikutnya `(` atau `[` atau token lain, ekspresi berhenti.
- Statement memvalidasi konteks: `kembalikan` di fungsi, `berhenti`/`lanjutkan` di perulangan, `impor` di tingkat atas.
- Kedalaman parsing dibatasi `MaxParseDepth = 1000`.
- Error pertama disimpan sebagai `SyntaxError` dan diformat dengan nama berkas, baris, dan kolom.

## 5. Nilai dan Environment

- `Angka`, `Teks`, `Boolean`, dan `Kosong` adalah tipe nilai; `Daftar`, `Peta`, `Rentang`, `Fungsi`, `Kelas`, `Instans`, `Modul`, dan `Builtin` adalah pointer sehingga memiliki semantik referensi. `Rentang` menyimpan batas dan langkah serta menghasilkan elemen secara lazy.
- `Peta` menyimpan `entries` berurutan dan `index` tambahan untuk pencarian berdasarkan kunci Teks/Angka/Boolean.
- `Environment` menyimpan daftar `bindings` berurutan (nama, nilai, penanda konstanta) dan `Outer`; scope besar membangun indeks nama secara lazy agar pencarian tetap cepat.
  - `NewEnclosedEnvironmentWithCapacity` dipakai frame pemanggilan fungsi untuk menghindari alokasi ulang daftar binding.
  - `Define`/`DefineConst` menolak deklarasi ulang di scope yang sama.
  - `Set` mencari ke rantai luar dan menolak assignment ke konstanta atau variabel yang belum dideklarasikan.
  - Builtin ditempatkan di environment akar; program dan REPL memakai environment anak agar dapat melakukan shadowing terhadap builtin.
- `Format` mendeteksi siklus dengan map pointer dan membatasi kedalaman `MaxInspectDepth = 1000`.

## 6. Evaluator

- `Evaluator` menyimpan nama berkas, stack frame, kedalaman panggilan, registry modul bawaan, cache modul, dan stack impor.
- `Eval(node, env)` mengembalikan `object.Value`.
- Error runtime adalah `*evaluator.RuntimeError` yang mengimplementasikan `object.Value` agar dapat dipropagasikan lewat nilai kembali tanpa mengubah signature `Eval`.
- Alur kontrol `kembalikan`, `berhenti`, dan `lanjutkan` memakai nilai sinyal internal.
- Stack trace mencatat frame `program`, `fungsi`, `metode`, dan `modul`; error mengambil snapshot stack saat dibuat sehingga jejak pemanggilan tetap utuh saat error merambat keluar.
- `coba` menangkap `RuntimeError`:
  - `IsThrow` benar -> variabel tangkap berisi nilai yang dilempar.
  - Selain itu -> variabel tangkap berisi `object.Teks` pesan error.
- Batas rekursi default `DefaultMaxDepth = 10000`.
- `Evaluator.SetStepHook` menerima callback per statement; `Evaluator.Frames` dan `FramesAt` mengekspos snapshot stack untuk debugger.
- `Evaluator.SetMaxSteps` dan `VM.SetMaxSteps` membatasi jumlah langkah eksekusi bila diberi nilai positif (dipakai fuzz diferensial) dan melaporkan error `batas langkah eksekusi terlampaui`; default tanpa batas.
- `Evaluator.RegisterPackageModule` mendaftarkan berkas modul dari package manager; impor mencari modul lokal, paket, lalu modul bawaan.
- `Environment.Snapshot` dan `Environment.IsConst` dipakai debugger untuk inspeksi scope.

### Metode dan `induk`

- `object.Fungsi` menyimpan `Owner` kelas tempat metode didefinisikan dan `Self` saat di-bind.
- `Kelas` memiliki `Parent` dan `Mixins`; `LookupMethod` menelusuri metode sendiri, mixin sesuai urutan, lalu rantai induk dengan penjaga siklus.
- `Kelas.MethodNames` dan `HasMethod` dipakai modul `refleksi`.
- Saat metode dipanggil, evaluator mendefinisikan `diri` dan (jika kelas pemilik punya induk) `induk` sebagai `superProxy` di environment pemanggilan.
- `induk.nama(args)` mencari metode pada kelas induk lalu mem-bind ke `diri` yang sama.

### Modul Lokal

- Path lokal dikenali dari awalan `./` atau `../` dan diselesaikan relatif ke direktori berkas yang sedang dieksekusi.
- Cache menggunakan path absolut yang sudah dinormalisasi.
- Stack impor mendeteksi impor melingkar sebelum evaluasi modul.
- Modul dievaluasi di environment baru dengan outer environment global (builtin) bila tersedia, bukan environment lokal pengimpor.
- Setelah evaluasi berhasil, semua nama di environment modul diekspor menjadi `object.Modul` dan di-bind ke nama modul di environment pengimpor.
- Kegagalan baca, sintaks, atau runtime modul dilaporkan sebagai error IDN tanpa merusak cache.

### Callback untuk Stdlib

`Evaluator.CallFromBuiltin` dipakai stdlib untuk memanggil fungsi IDN (misalnya `petakan`/`saring`). Evaluator menyimpan node pemanggilan builtin saat ini agar error dan frame panggilan tetap menunjuk ke lokasi pemanggilan yang benar. `RuntimeError` yang dihasilkan callback dikembalikan sebagai `error` dan dikenali ulang oleh evaluator melalui `errors.As` sehingga stack trace tidak hilang.

## 7. Pustaka Bawaan

- `stdlib.Config` menyediakan injeksi:
  - `In`/`Out` untuk `masukan`/`cetak`
  - `Call` untuk callback fungsi IDN
  - `RandFloat` untuk `matematika.acak`
  - `Now`/`Sleep` untuk `waktu`
  - `Args` untuk `sistem.argumen`
  - `LookupEnv`/`SetEnv` untuk `sistem.lingkungan`/`sistem.atur_lingkungan`
  - `Permissions *Permissions` untuk membatasi akses `Berkas`, `Jaringan`, `Lingkungan`, dan `Keluar`; `nil` berarti semuanya diizinkan.
- Default `In`, `Out`, `Now`, `Sleep`, `LookupEnv`, dan `SetEnv` memakai `os.Stdin`, `os.Stdout`, `time.Now`, `time.Sleep`, `os.LookupEnv`, dan `os.Setenv`.
- Modul `berkas` membaca/menulis path relatif terhadap direktori kerja dan tunduk izin berkas; modul `path` hanya mengolah string path.
- Modul `json` memakai decoder token untuk mempertahankan urutan kunci `Peta`; `susun` hanya menerima kunci Teks dan menolak siklus/nilai tak terdukung.
- Modul `sistem.keluar` mengembalikan `object.ExitError`; evaluator dan VM mengubahnya menjadi `RuntimeError` dengan `IsExit`/`ExitCode`, tidak ditangkap `coba`/`tangkap`, dan diteruskan CLI sebagai exit code.
- Modul `http` memakai `net/http` dengan timeout klien; `server` memanggil handler IDN lewat `Config.Call`.
- Semua argumen divalidasi jumlah dan tipenya; error dikembalikan sebagai `error` biasa atau `*evaluator.RuntimeError` dari callback.

## 8. CLI dan REPL

- `runCLI` menerima argumen, `io.Reader`, dua `io.Writer`, fungsi lookup environment, dan fungsi deteksi TTY agar mudah diuji.
- `run` membaca berkas, mem-parse, mengevaluasi, dan mencetak error ke stderr. Opsi `--vm` memakai VM.
- `eval` mengevaluasi kode dan mencetak hasil non-`kosong`.
- `repl` memakai parser sebagai penentu input lengkap: jika error berisi `akhir berkas`, REPL meminta baris lanjutan. Riwayat disimpan in-memory dan dapat dilihat/diulang dengan `riwayat` dan `ulang N`.
- `vm` menjalankan berkas dengan bytecode VM.
- `fmt` memformat berkas atau stdin; `--check` memeriksa tanpa menulis.
- `debug` menjalankan program dengan prompt debugger interaktif.
- `lsp` menjalankan server LSP melalui stdio.
- `paket` mengelola `idn.toml`, `idn.lock`, dan `.idn/paket/`.
- `migrasi` memeriksa/memigrasikan `.idn`, `idn.toml`, dan `idn.lock`; `--check` tidak menulis berkas.
- `cek` memeriksa sintaks, anotasi tipe, impor lokal, dan parameter duplikat tanpa eksekusi.
- `test` memindai berkas `*_uji.idn`, menjalankan setiap fungsi `uji_*` tanpa argumen di evaluator, mencetak ringkasan `Lulus`/`Gagal`, dan mengembalikan exit code 1 bila ada kegagalan.
- `run`/`vm` meneruskan argumen setelah path berkas ke `sistem.argumen`; `eval`/`repl`/`debug` memakai daftar argumen kosong.
- Warna ANSI hanya aktif jika stream tujuan TTY dan `NO_COLOR` tidak ada.
- Exit code non-nol untuk error pada `run`/`eval`, kesalahan penggunaan, `test`/`cek` yang gagal, dan exit code `sistem.keluar(kode)` diteruskan.

## 9. Fitur Pasca-1.0

### 9.1 Mixin dan Refleksi

- Parser menerima `kelas Anak induk Induk campur MixinA, MixinB { ... }`.
- Mixin disimpan di `Kelas.Mixins` dan dicari sebelum rantai induk.
- Modul `refleksi` menyediakan `nama_kelas`, `metode`, `punya_metode`, `field`, `atur_field`, dan `panggil`.

### 9.2 Package Manager

- `paket.ParseManifest`/`SaveManifest` mengelola `idn.toml`; dependensi mendukung `path:` dan `git:`.
- `paket.Install` menyalin/clone dependensi ke `.idn/paket/<nama>`, mendeteksi siklus, dan menulis `idn.lock`.
- `paket.ModulePaths` memetakan nama paket ke berkas utama; CLI mendaftarkannya ke evaluator/VM melalui `RegisterPackageModule`.

### 9.3 Formatter

- `format.Source` memindai token, menormalkan indentasi empat spasi dan spasi operator, menghapus titik koma, serta mempertahankan komentar dan baris kosong. Token `+=`, `-=`, `*=`, `/=`, `%=`, `...`, interpolasi teks, dan pola destrukturisasi ditangani agar hasil format tetap dapat diparse.
- `format.File` dan `format.Check` dipakai perintah `idn fmt`.

### 9.4 Bytecode VM

- `vm/compiler.go` mengompilasi program menjadi `chunk` berisi instruksi, konstanta, nama, dan posisi.
- `vm/vm.go` menjalankan instruksi dengan stack nilai dan `runChunk` rekursif untuk blok/kondisi/fungsi; `popValues` memakai view slice stack dan `opArray` menyalin elemen agar tidak terjadi aliasing.
- VM mendukung literal, operator, kontrol alur, fungsi/closures, kelas/mixin/refleksi, error, impor lokal/paket, modul bawaan, serta fitur sintaks v2.3: operator gabungan, interpolasi, parameter default/bernama/variadik, `akhirnya`, `rentang` lazy, destrukturisasi, dan `pilih`/`kasus`.
- Optimasi v2.1: `Environment` berbasis slice binding dengan indeks lazy, konstanta dialokasikan lazy, dan environment pemanggilan fungsi dialokasikan dengan kapasitas parameter.
- Error memakai `evaluator.RuntimeError` dan stack frame yang sama agar format error konsisten.

### 9.5 LSP

- `lsp.Server.Serve` membaca/menulis pesan berbingkai `Content-Length` dan menangani `initialize`, `shutdown`, `exit`, sinkronisasi dokumen inkremental (`textDocumentSync: 2`), `publishDiagnostics`, `hover`, `completion`, dan `textDocument/documentSymbol`.
- Perubahan dokumen dengan rentang posisi dikonversi dari satuan kode UTF-16 LSP ke offset byte; perubahan tanpa rentang mengganti seluruh isi.
- Diagnostik berasal dari `parser.SyntaxError`, dikonversi ke posisi LSP nol-basis.
- Document symbol dibangun dari AST tingkat atas: fungsi, kelas beserta metode anak, variabel, konstanta, serta variabel hasil destrukturisasi. Completion dan hover mencakup keyword kontekstual `pilih`, `kasus`, `akhirnya` dan fungsi `rentang`.

### 9.6 Debugger

- `idn debug` memakai `Evaluator.SetStepHook` untuk berhenti sebelum statement, menampilkan lokasi, baris sumber, dan jejak pemanggilan.
- Perintah: `langkah`/`s`, `lanjut`/`c`, `b <baris>`, `hapus <baris>`, `info`/`i`, `bantuan`/`h`, dan `keluar`/`q`.
- `lineReader` membagi stdin per baris agar perintah debugger dan `masukan` program tidak saling merebut buffer.

### 9.7 Versi, Ikon, dan Installer

- `version.Version` adalah sumber tunggal versi; pada rilis ini bernilai `3.3.0`. `cmd/idn` dan `lsp` mengimpor paket `version` sehingga `idn version` dan `serverInfo.version` selalu sama.
- `version/version_test.go` (`TestVersionConsistency`) memeriksa keselarasan versi dengan default installer, README, CHANGELOG, CONTRIBUTING, `docs/cli.md`, dan `docs/instalasi.md`; kegagalan gate menandakan dokumen atau konfigurasi rilis perlu diperbarui.
- Target `make verify-version` menjalankan test tersebut dan dipanggil sebagai langkah awal job CI sebelum `go test ./...`.
- `assets/icon.svg` adalah sumber vektor ikon merah putih dengan bendera Indonesia; `assets/icon.png` dan `assets/icon.ico` dihasilkan dari desain yang sama.
- `installer/idn.iss` adalah skrip Inno Setup 6.7.1 yang memasang `idn.exe` dan `idn.ico`, membuat shortcut Start Menu/Desktop yang membuka REPL (`idn repl`), menambahkan direktori instalasi ke `PATH` sistem secara otomatis, menghapus entri `PATH` saat uninstall, serta menulis uninstaller.
- Workflow `Release` memiliki job `guard` yang memeriksa tag `vX.Y.Z` sama dengan `v` + `version.Version` sebelum build; job `release` menjalankan `make verify-version`, `go test ./...`, dan GoReleaser untuk 6 arsip target + `checksums.txt`; job `installer` (Windows) mengunduh arsip Windows amd64, menjalankan `ISCC.exe`, menambahkan checksum installer ke `checksums.txt`, lalu mengunggah keduanya ke GitHub Release. Workflow memakai izin minimal; `contents: write` hanya pada job rilis/installer.
- `examples/examples_test.go` memverifikasi seluruh contoh `.idn` dan menyalin `examples/paket/` ke direktori sementara untuk menguji alur `paket.Install` dan `RegisterPackageModule`.

### 9.8 Migrasi

- `cmd/idn/migrasi.go` menyediakan `idn migrasi [--check] [path...]`.
- Direktori dipindai rekursif untuk berkas `.idn`, `idn.toml`, dan `idn.lock`; `.git`, `.idn`, dan `vendor` dilewati.
- Validasi `.idn` memakai lexer/parser, `idn.toml` memakai `paket.ParseManifest`, dan `idn.lock` memakai `paket.ParseLock`.
- `--check` tidak menulis berkas. Pada v3.3.0 belum ada transformasi wajib; perintah hanya memvalidasi dan melaporkan berkas yang kompatibel atau error.
- Fixture v1 berada di `cmd/idn/testdata/v1/`; test `cmd/idn/kompatibilitas_test.go` memverifikasi program, modul, paket, lock, rebuild cache, idempotensi migrasi, dan error fixture.

### 9.9 Pustaka Standar dan Perintah Uji (v2.4)

- Modul `json`, `sistem`, `path`, `berkas` (perluasan), `regex`, `http`, `uji`, dan `kripto` berada di `stdlib/` dan tidak mengimpor `evaluator`; `http.server` memakai callback `Config.Call`, sedangkan `sistem.keluar` memakai `object.ExitError`.
- `idn test` ada di `cmd/idn/test.go`; nama berkas uji `*_uji.idn` dan fungsi `uji_*`; direktori `.git`, `.idn`, dan `vendor` dilewati.
- Akses field setelah `.` menerima token keyword sebagai nama field agar ekspor modul seperti `uji.benar`/`uji.salah` dapat diakses tanpa mengubah keyword bahasa.
- Test unit modul ada di `stdlib/standard_modules_test.go`; test CLI ada di `cmd/idn/test_command_test.go`.

### 9.10 Fitur Sintaks Fase 23 (v2.3)

- AST menambahkan `CompoundAssignStmt`, `InterpString`, `Param`, `SwitchStmt`, `CaseClause`, `DestructureStmt`, `AssignDestructureStmt`, `ListPattern`, `MapPattern`, serta `TryStmt.Finally`; `CallExpr`/`NewExpr` menyimpan nama argumen bernama.
- Parser mengenali keyword kontekstual `pilih`/`kasus`/`akhirnya`, interpolasi `${...}`, parameter default/variadik, argumen bernama, destrukturisasi, `akhirnya`, dan `pilih`/`kasus` sesuai proposal `docs/proposal/kenyamanan-sintaks.md`.
- Evaluator dan VM berbagi semantik baru: default dievaluasi saat panggilan, `rentang` adalah tipe lazy `object.Rentang`, `akhirnya` selalu dijalankan, dan assignment gabungan mengevaluasi target sekali. Test paritas dan seed fuzz diferensial ditambahkan di `evaluator/extensions_test.go`, `vm/extensions_test.go`, dan `vm/differential_fuzz_test.go`.
- `docs/bahasa.md` memuat aturan sintaks, modul standar, izin, dan keputusan desain v3.3.0.

### 9.11 Kebijakan Kompatibilitas v2

- v3.0.0 membawa breaking change tipe angka (`Bulat` vs `Angka`) dan konkurensi; panduan migrasi manual ada di `docs/migrasi-v2-ke-v3.md`. v3.1.0 dan v3.2.x bersifat aditif; v3.3.0 mengetatkan verifikasi paket URL (wajib SHA-256, tolak `http://` bawaan) dan menambah flag `--tolak`; modul lokal dan skema `idn.toml`/`idn.lock` v1 dipertahankan.
- Cache `.idn/paket/` tidak dijamin stabil dan boleh dihapus lalu dibangun ulang.
- Format bytecode/VM internal bukan format publik; API Go internal/ekspor bebas berubah.
- Tidak ada dual-runtime permanen atau flag `--kompatibel-v1`; migrasi resmi melalui `idn migrasi [--check]`.
- Matriks kompatibilitas, langkah migrasi, dan daftar versi komponen didokumentasikan di `docs/migrasi-v1-ke-v2.md`.

### 9.12 Tipe dan OOP (v2.5)

- AST menambahkan `InterfaceStmt`, `EnumStmt`, `FieldDecl`, `CatchClause`, `TryStmt.Catches`, serta field anotasi tipe pada deklarasi/parameter/return/kelas dan modifier `Static`/`Private`.
- Parser mengenali keyword kontekstual `antarmuka`, `enum`, `statis`, `privat`; anotasi tipe sederhana (`: Tipe`); signature antarmuka tanpa badan; enum; field kelas; dan rantai `tangkap (e: Tipe)`.
- `object` menambahkan `Interface`, `EnumType`, `EnumValue`, metadata field/metode statis-privat pada `Kelas`, kelas error bawaan, `ClassifyErrorMessage`, dan binding tipe pada `Environment` (`DefineTyped`, `DefineConstTyped`, `TypeOf`).
- Evaluator dan VM memeriksa anotasi tipe pada deklarasi/assignment/parameter/return/field via helper `checkType`, mencocokkan catch bertipe via `matchCatch`, serta enum/index/iterasi enum. `idn cek` ada di `cmd/idn/cek.go` dan tidak mengeksekusi program.
- Refleksi menyembunyikan anggota privat/statis; `refleksi.panggil`/`atur_field` menolak akses privat.
- Test parser/evaluator/VM/CLI/formatter/stdlib: `parser/type_features_test.go`, `evaluator/type_features_test.go`, `vm/type_features_test.go`, `cmd/idn/cek_test.go`, `format/type_syntax_test.go`, `stdlib/oop_extra_test.go`.

### 9.13 Tooling dan Ekosistem (v3.2)

- LSP: `lsp/features.go` menangani definition/rename/completion anggota dan diagnostik tipe warning; `lsp/lsp.go` menambahkan kapabilitas serta trigger `.`/`:`.
- `cmd/idn/dap.go` menjalankan server DAP dengan evaluator `SetStepHook`; `cmd/idn/doc.go` mengekstrak komentar deklarasi; `paket/paket.go` menambah sumber HTTP/HTTPS `.tar.gz` dengan verifikasi SHA-256.
- `editors/vscode/` berisi ekstensi gramatika; `playground/` berisi fungsi `Run` dan halaman WASM (`cmd/idn-playground`); `site/` berisi situs statis.

### 9.14 Performa (v3.1)

- `vm/compiler.go` melakukan constant folding untuk literal numerik/teks dan negasi bebas error; `1/0`, `% 0`, dan overflow tidak di-fold.
- `idn run` memakai VM default; `--evaluator` memilih evaluator; `idn debug` tetap evaluator.
- `idn build` menambahkan trailer payload `<<IDN_PAYLOAD_V1>>` berisi panjang, SHA-256, dan sumber program ke salinan binary `idn`; `main.go` membaca dan memverifikasi payload lalu menjalankannya lewat VM.
- Profil baseline/benchmark didokumentasikan di `docs/performa.md`.

### 9.15 Bulat, Konkurensi, dan Migrasi (v3.0)

- `object.Bulat` (int64), `object.Numbers`, `object.Tugas`, `object.Kanal`; evaluator/VM menyediakan `Spawn` dan menjalankan tugas dengan state terpisah; `Environment` memakai mode sinkronisasi lazy, `Peta`/`Modul` memakai mutex.
- `idn migrasi` tetap memvalidasi `.idn`/manifest/lock; laporan `potensi v3:` untuk pola rawan dan panduan manual di `docs/migrasi-v2-ke-v3.md`.

## 10. Pengujian

- Unit test per paket: lexer, parser, object, evaluator, stdlib, format, paket, VM, LSP, dan CLI.
- Test kompatibilitas v2: `evaluator/v2_compat_test.go`, `vm/v2_parity_test.go`, `stdlib/v2_compat_test.go`, `paket/v2_compat_test.go`, serta fixture dan test migrasi di `cmd/idn/`.
- Test konformansi di `examples/examples_test.go` menjalankan seluruh contoh, program multi-berkas, paket, dan kasus error (`examples/testdata/kasus/`) pada evaluator dan VM. Output, pesan error, baris/kolom, jejak pemanggilan, dan exit code disimpan sebagai golden JSON di `examples/testdata/golden/` dan dibandingkan dengan evaluator dan VM; `TestExampleCoverage` gagal jika ada contoh baru tanpa golden. Input disimulasikan dan `RandFloat`, `Now`, serta `Sleep` diinjeksi deterministik.
- `vm/differential_fuzz_test.go` menjalankan fuzz diferensial dengan parser/evaluator/VM, membandingkan hasil, error, tipe nilai, format error, dan panic, serta membatasi langkah eksekusi (`SetMaxSteps`) agar perulangan tak berujung tidak menggantung. Setiap perbedaan yang ditemukan disimpan sebagai seed regresi di `vm/testdata/fuzz/FuzzDifferential/`.
- Fuzz test lexer/parser, benchmark evaluator/VM (pemanggilan fungsi, perulangan, daftar, peta, teks, metode, dan Fibonacci), serta test end-to-end binary tersedia; test binary mencakup `run`, `eval`, `repl`, `vm`, `fmt`, `debug`, `lsp`, `paket`, `migrasi`, `test`, `cek`, `version`, dan skenario error.
- Gate versi `make verify-version` memeriksa sinkronisasi `version.Version` dengan installer, README, CHANGELOG, CONTRIBUTING, dan dokumen kunci.
- CI menjalankan `make verify-version`/`go test ./version` sesuai OS, `go test ./...` pada Linux/macOS/Windows, `go test -race ./...`, `govulncheck` versi terkunci `v1.11.0`, `golangci-lint` versi terkunci, dan job benchmark yang membandingkan commit dasar dan commit baru dengan `benchstat` (`-count=5`) lalu menjalankan `scripts/bench-gate.sh` dengan ambang 20% untuk waktu dan alokasi.
- Workflow Release memiliki guard kecocokan tag dengan `version.Version`, menjalankan GoReleaser, dan membangun installer Windows; lihat `docs/instalasi.md` dan `installer/idn.iss`.

## 11. Kontribusi

- Gunakan identifier Go berbahasa Inggris; pengecualian tipe runtime `Angka`, `Teks`, `Boolean`, `Kosong`, `Daftar`, `Peta`, `Fungsi`, `Kelas`, `Instans`, `Modul`.
- Gunakan keyword, pesan error, dan nama stdlib berbahasa Indonesia.
- Jelaskan keputusan desain ambigu di `docs/bahasa.md`; kebijakan kompatibilitas v2 dan migrasi ada di `docs/migrasi-v1-ke-v2.md`.
- Pastikan `make verify-version`, `go test ./...`, dan `golangci-lint run` lulus sebelum commit.
