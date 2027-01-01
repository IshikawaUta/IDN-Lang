# Todo List Upgrade IDN ke v2

- **Versi target:** `2.0.0`
- **Mulai dari:** Fase 11
- **Status:** Selesai — Fase 11–20 dan rilis v2.0.0 selesai; Fase 21 (patch v2.1.0) disiapkan dan menunggu persetujuan tag

## 1. Tujuan

Meningkatkan IDN dari rilis **v1.1.2** ke **v2.0.0** secara terencana, termasuk perubahan bahasa, runtime, VM, pustaka bawaan, package manager, tooling, dokumentasi, contoh, pengujian, installer, dan rilis.

Karena ini rilis mayor, perubahan yang tidak kompatibel dengan v1 diperbolehkan asalkan:

- daftar breaking change jelas dan terdokumentasi;
- **migrasi v1 → v2 tersedia melalui `idn migrasi`, bukan dual-runtime permanen**;
- `--kompatibel-v1` hanya fallback terbatas bila benar-benar diperlukan;
- manifest/lock v1 dibaca lalu dimigrasi; cache `.idn/paket/` boleh dibangun ulang;
- seluruh fitur memiliki test yang lulus;
- rilis artefak diverifikasi sebelum tag diumumkan.

## 2. Pertanyaan Awal

Sebelum mulai Fase 11, jawab dan catat keputusannya:

1. Fitur atau perubahan breaking apa yang wajib ada di v2?
2. Perubahan apa yang diperlukan pada skema `idn.toml`/`idn.lock` v2? Migrasi v1 ke v2 wajib tersedia.
3. Apakah ada fitur v1 yang benar-benar membutuhkan `--kompatibel-v1`, atau cukup diselesaikan lewat `idn migrasi`? Default kebijakan: tanpa dual-runtime.
4. Apakah API Go internal/ekspor boleh berubah tanpa menjaga kompatibilitas?
5. Apakah ikon, nama aplikasi, dan perilaku installer Windows berubah?
6. Apakah rilis v2 tetap memakai GoReleaser, Inno Setup 6.7.1, dan target Linux/macOS/Windows amd64+arm64?

## 3. Prinsip Upgrade

- **Satu sumber kebenaran:** semua versi aplikasi berasal dari `version/version.go`; CLI, LSP, installer, dan dokumen tidak boleh menulis versi terbaru secara manual.
- **Versi turunan wajib sinkron:** `version.Version` = `2.0.0`, tag `v2.0.0`, output CLI `IDN v2.0.0`, `serverInfo.version` LSP `2.0.0`, default `AppVersion` installer `2.0.0`, nama aset `idn_2.0.0_*`, dan versi di dokumen rilis.
- **Jangan mencampur jenis versi:** versi aplikasi IDN, versi paket (`idn.toml`), versi skema manifest/lock, versi protokol LSP, dan versi format bytecode/VM (bila ada) adalah hal berbeda dan harus memiliki nama/field yang jelas serta aturan kompatibilitas sendiri.
- **Kebijakan kompatibilitas v1 → v2:**
  - v2 menjadi default; sintaks/perilaku v1 yang tidak breaking dipertahankan sebisa mungkin.
  - **Tidak ada dual-runtime permanen.** Migrasi kode/manifest/lock dilakukan dengan `idn migrasi [--check]`.
  - `--kompatibel-v1` hanya boleh ditambahkan sebagai fallback terbatas untuk fitur yang disepakati, dengan batas jelas di dokumentasi; fitur tersebut tidak dijamin setara runtime v1.
  - Package manager v2 membaca manifest/lock v1 lalu memigrasikannya ke skema v2; cache `.idn/paket/` v1 boleh dihapus dan dipasang ulang, tidak perlu format kompatibel.
  - Format bytecode/VM internal tidak dijamin kompatibel antarversi selama tidak disimpan atau dibagikan sebagai format publik.
  - Evaluator dan VM harus memakai semantik bahasa yang sama; installer dan workflow memakai nomor versi dari tag/`version.Version`.
- Test CLI, end-to-end, dan LSP memakai `version.Version`.
- Selama pengembangan Fase 12–19, catat perubahan di `CHANGELOG.md` bagian `[Unreleased]`; naikkan versi ke `2.0.0` hanya pada Fase 20.
- Setiap perubahan bahasa/runtime harus diterapkan di evaluator **dan** VM, atau VM harus melaporkan fitur yang belum didukung dengan jelas.
- Jangan memindahkan tag rilis yang sudah dipublikasikan dan jangan force push.
- Setiap fase selesai harus dicatat di laporan fase dan memiliki commit Conventional Commit.
- Perubahan versi wajib melewati gate otomatis (`verify-version`) dan tidak boleh mengandalkan pengecekan manual saja.
- Aturan commit, laporan, persetujuan tag, larangan force push, dan verifikasi CI mengikuti `AGENTS.md`.
- Jangan mengklaim test/push/rilis berhasil jika belum dijalankan.

### 3.1 Matriks Kompatibilitas Versi

| Komponen | Sumber versi | Aturan kompatibilitas |
|---|---|---|
| Rilis/tag Git | tag anotasi `v2.0.0` | Tag harus sama dengan `v` + `version.Version`; tag tidak boleh dipindahkan setelah publikasi |
| CLI/binary | `version.Version` | `idn version` mencetak `IDN v2.0.0`; tidak ada literal versi di paket lain |
| LSP | `version.Version` | `serverInfo.version` sama dengan versi aplikasi; versi protokol LSP dicatat terpisah bila berubah |
| Installer Windows | `AppVersion` dari tag/`version.Version` | `idn_2.0.0_windows_amd64_setup.exe`, shortcut dan perilaku `PATH` dipertahankan |
| Bahasa, evaluator, VM | versi mayor `2.x` | Semua fitur v2 wajib punya parity test evaluator vs VM |
| Migrasi v1 → v2 | `idn migrasi [--check]` | Tidak ada dual-runtime permanen; `--kompatibel-v1` hanya fallback terbatas bila disepakati |
| Package manager | versi aplikasi vs skema manifest/lock | Manifest/lock v1 dibaca dan dimigrasi ke v2; cache `.idn/paket/` v1 boleh dibangun ulang |
| Format bytecode/VM | internal | Tidak dijamin kompatibel antarversi; jangan diekspos sebagai format publik tanpa versi sendiri |
| Toolchain Go | `go.mod` dan CI | Versi minimum di `go.mod` harus kompatibel dengan CI dan dokumentasi; tidak ada dependensi eksternal baru tanpa persetujuan |
| Release/docs | tag `v2.0.0` | README, `docs/instalasi.md`, `CHANGELOG.md`, dan aset rilis harus menunjuk versi yang sama; referensi rilis lama tetap historis |

## 4. Fase 11–20

### Fase 11: Audit Baseline dan Spesifikasi v2

- [x] 11.1 Bekukan baseline v1.1.2 sebagai acuan.
- [x] 11.2 Jalankan baseline: `go test ./...`, `golangci-lint run`, coverage, snapshot GoReleaser, dan catat hasilnya.
- [x] 11.3 Inventaris semua referensi versi dan rilis:
  - `version/version.go`
  - `cmd/idn/cli.go`, test CLI, test e2e
  - `lsp/lsp.go`, test LSP
  - `installer/idn.iss`
  - `.goreleaser.yml`, `.github/workflows/release.yml`, `.github/workflows/ci.yml`
  - `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`
  - `docs/cli.md`, `docs/instalasi.md`, `docs/arsitektur.md`, `docs/tutorial.md`, `docs/paket.md`, `docs/bahasa.md`
  - `docs/laporan/` dan `examples/README.md`
- [x] 11.4 Pisahkan referensi versi rilis dari versi fixture/paket (misalnya `1.0.0` di manifest paket bukan versi IDN).
- [x] 11.5 Tentukan daftar breaking change, fitur baru, fitur deprecated, dan fitur dihapus.
- [x] 11.6 Kunci kebijakan kompatibilitas: v2 default, **tanpa dual-runtime permanen**, migrasi kode/manifest/lock lewat `idn migrasi`, `--kompatibel-v1` hanya fallback terbatas, dan cache `.idn/paket/` v1 boleh dibangun ulang.
- [x] 11.7 Definisikan pemisahan versi aplikasi (`2.0.0`), versi paket di manifest, versi skema manifest/lock, versi protokol LSP, dan versi format bytecode/VM (jika ada).
- [x] 11.8 Buat matriks fitur v1/v2; untuk setiap breaking change tentukan apakah bisa dimigrasi otomatis oleh `idn migrasi` atau harus manual, dan dokumentasikan.
- [x] 11.9 Tentukan matriks target: Linux/macOS/Windows amd64+arm64, versi Go minimum/CI, dan Inno Setup 6.7.1.
- [x] 11.10 Tulis spesifikasi di `docs/bahasa.md` atau `docs/v2/` dan buat keputusan desain singkat.
- [x] 11.11 Buat laporan `docs/laporan/fase-11-audit-v2.md`.
- [x] 11.12 Commit: `docs(v2): spesifikasi upgrade v2`.

### Fase 12: Bahasa, Token, Lexer, Parser, dan AST v2

- [x] 12.1 Implementasikan perubahan sintaks/grammar v2 sesuai spesifikasi (tidak ada perubahan pada v2.0.0 minimal).
- [x] 12.2 Perbarui `token/`, `lexer/`, `parser/`, dan `ast/` (tidak diperlukan; kompatibilitas v1 dipertahankan).
- [x] 12.3 Pastikan pesan error sintaks dan posisi baris/kolom tetap akurat.
- [x] 12.4 Perbarui format kanonik dan aturan formatter untuk sintaks baru (tidak ada sintaks baru; formatter tidak berubah).
- [x] 12.5 Tambahkan test parser/lexer dan fuzz seed untuk kasus kompatibilitas v2.
- [x] 12.6 Perbarui `docs/bahasa.md` dan contoh sintaks baru (dokumentasi kompatibilitas ditambahkan; tidak ada contoh baru).
- [x] 12.7 Pastikan test lama tetap lulus; tidak ada test v1 yang diubah.
- [x] 12.8 Catat perubahan sintaks/breakage yang memerlukan transformasi: tidak ada untuk v2.0.0.
- [x] 12.9 Buat laporan `docs/laporan/fase-12-bahasa-v2.md`.
- [x] 12.10 Commit: `test(language): tambahkan seed fuzz kompatibilitas v2`.

### Fase 13: Object, Environment, dan Evaluator v2

- [x] 13.1 Perbarui nilai runtime, environment, scope, konstanta, dan assignment bila spesifikasi berubah (tidak ada perubahan pada v2.0.0 minimal).
- [x] 13.2 Perbarui kelas, pewarisan, mixin, `diri`, `induk`, refleksi, dan `baru` (tidak ada perubahan; parity dipertahankan).
- [x] 13.3 Perbarui error runtime, `coba`/`tangkap`/`lempar`, stack trace, dan batas eksekusi (tidak ada perubahan).
- [x] 13.4 Perbarui impor modul lokal, modul bawaan, paket, dan cache modul (tidak ada perubahan).
- [x] 13.5 Pastikan referensi/immutability, closure, iterasi, dan urutan peta tetap sesuai spesifikasi.
- [x] 13.6 Tambahkan test regresi kompatibilitas semantik v1/v2; tidak ada transformasi migrasi yang diperlukan pada v2.0.0.
- [x] 13.7 Buat laporan `docs/laporan/fase-13-evaluator-v2.md`.
- [x] 13.8 Commit: `test(evaluator): tambahkan test regresi kompatibilitas v2`.

### Fase 14: Bytecode VM v2

- [x] 14.1 Perluas compiler dan opcode VM untuk seluruh fitur bahasa v2 (tidak ada fitur sintaks/semantik baru pada v2.0.0 minimal).
- [x] 14.2 Samakan perilaku VM dengan evaluator: operator, kontrol alur, fungsi, kelas, mixin, error, impor, refleksi, paket.
- [x] 14.3 Pertahankan stack trace dan format error yang konsisten.
- [x] 14.4 Buat test parity evaluator vs VM untuk fitur v2.
- [x] 14.5 Pastikan `idn run`, `idn run --vm`, `idn vm`, dan debugger bekerja dengan semantik yang sama.
- [x] 14.6 Ukur benchmark sebelum/sesudah dan catat regresi performa.
- [x] 14.7 Buat laporan `docs/laporan/fase-14-vm-v2.md`.
- [x] 14.8 Commit: `test(vm): tambahkan test parity evaluator dan VM v2`.

### Fase 15: Pustaka Bawaan dan Modul v2

- [x] 15.1 Perbarui modul `matematika`, `waktu`, `berkas`, dan `refleksi` bila kontraknya berubah (tidak ada perubahan kontrak pada v2.0.0 minimal).
- [x] 15.2 Tambahkan atau ubah modul/fungsi bawaan yang disepakati untuk v2 (tidak ada tambahan pada v2.0.0).
- [x] 15.3 Pertahankan injeksi `io.Reader`/`io.Writer` untuk `masukan`/`cetak`.
- [x] 15.4 Pastikan `acak()` dan fungsi waktu tetap dapat dikontrol saat test.
- [x] 15.5 Pastikan validasi jumlah/tipe argumen konsisten dan pesan error berbahasa Indonesia.
- [x] 15.6 Tambahkan test regresi kompatibilitas stdlib; `stdlib/*_test.go` tetap lulus.
- [x] 15.7 Perbarui dokumentasi fungsi bawaan.
- [x] 15.8 Buat laporan `docs/laporan/fase-15-stdlib-v2.md`.
- [x] 15.9 Commit: `test(stdlib): tambahkan test regresi kompatibilitas v2`.

### Fase 16: Package Manager v2

- [x] 16.1 Tentukan dan implementasikan skema manifest `idn.toml` dan lock `idn.lock` v2; skema v1 dipertahankan pada v2.0.0 dan versi aplikasi tidak dicampur dengan versi paket/skema.
- [x] 16.2 Pembaca manifest/lock v1 dipertahankan; tidak ada schema v2 atau migrasi paksa; cache `.idn/paket/` dibangun ulang tanpa format ganda.
- [x] 16.3 Pastikan resolver dependensi, deteksi siklus, sumber `path:` dan `git:`, serta validasi nama tetap sesuai kontrak v1.
- [x] 16.4 Pastikan perintah `idn paket init|tambah|hapus|daftar|pasang` dan pesan error kompatibilitas tetap berlaku; integrasi `idn migrasi` di Fase 17.
- [x] 16.5 Pastikan keamanan path traversal, sanitasi nama paket, dan perilaku gagal jaringan tetap teruji.
- [x] 16.6 Tambahkan test regresi proyek v1 dan rebuild cache; test `paket/` lulus.
- [x] 16.7 Perbarui `docs/paket.md`; contoh `examples/paket/` tetap kompatibel tanpa perubahan.
- [x] 16.8 Buat laporan `docs/laporan/fase-16-paket-v2.md`.
- [x] 16.9 Commit: `test(paket): tambahkan test regresi kompatibilitas v2`.

### Fase 17: CLI, REPL, Formatter, Debugger, dan LSP v2

- [x] 17.1 Tambahkan perintah `idn migrasi [--check]` untuk memeriksa/memigrasi `.idn`, `idn.toml`, dan `idn.lock` v1 ke v2; `--check` tidak mengubah berkas dan laporan perubahan ditampilkan.
- [x] 17.2 Tidak menambahkan `--kompatibel-v1`/dual-runtime sesuai keputusan spesifikasi; migrasi melalui `idn migrasi`.
- [x] 17.3 Perbarui `cmd/idn` untuk perintah/opsi baru dan perilaku v2.
- [x] 17.4 Pastikan REPL tetap kompatibel: input multi-baris, riwayat, perintah keluar, error, dan warna ANSI bersyarat.
- [x] 17.5 Pastikan `format/` tidak memerlukan perubahan; format kanonik tetap berlaku.
- [x] 17.6 Pastikan debugger tetap kompatibel dengan VM/evaluator.
- [x] 17.7 Pastikan LSP tetap kompatibel: diagnostik, hover, completion, sinkronisasi dokumen, dan `serverInfo`.
- [x] 17.8 Pastikan `idn version` dan `serverInfo.version` sama-sama memakai `version.Version`.
- [x] 17.9 Test CLI/REPL/formatter/debugger/LSP dan test `idn migrasi` lulus.
- [x] 17.10 Perbarui `docs/cli.md`, `docs/tutorial.md`, dan `docs/arsitektur.md`.
- [x] 17.11 Buat laporan `docs/laporan/fase-17-tooling-v2.md`.
- [x] 17.12 Commit: `feat(migrasi): tambahkan perintah idn migrasi`.

### Fase 18: Kompatibilitas, Migrasi, dan Pengujian Menyeluruh

- [x] 18.1 Siapkan fixture program, modul, manifest, dan lock v1 di `cmd/idn/testdata/v1/`; fixture non-breaking lulus tanpa perubahan. Tidak ada fixture breaking karena v2.0.0 mempertahankan sintaks dan schema v1.
- [x] 18.2 Uji `idn migrasi --check` dan `idn migrasi` pada seluruh fixture: idempotensi, laporan kompatibel, kegagalan sintaks yang jelas tanpa mengubah berkas, serta cache `.idn` dilewati. `--kompatibel-v1` tidak diimplementasikan sehingga tidak diuji.
- [x] 18.3 Seluruh contoh `.idn`, termasuk `examples/modul/` dan `examples/paket/`, lulus test.
- [x] 18.4 `go test ./... -coverprofile=coverage.out` lulus dengan coverage total **84,4%**.
- [x] 18.5 `golangci-lint run` lulus dengan 0 isu.
- [x] 18.6 Fuzz lexer 30 detik lulus (291.895 eksekusi, 29 interesting baru); fuzz parser 30 detik lulus (237.786 eksekusi, 84 interesting baru).
- [x] 18.7 Benchmark evaluator/VM dibandingkan baseline v1.1.2: tidak ada regresi alokasi; waktu lebih cepat pada mesin uji (detail di laporan).
- [x] 18.8 Test end-to-end binary mencakup `run`, `eval`, `repl`, `vm`, `fmt`, `debug`, `lsp`, `paket`, `migrasi`, dan `version`.
- [x] 18.9 Skenario error diuji: berkas tidak ada, sintaks salah, runtime error, impor melingkar, error paket, dan input EOF.
- [x] 18.10 Batas eksekusi diuji: rekursi dalam evaluator/VM, struktur siklus, kedalaman parser, dan fuzz input tidak valid; tidak ada crash.
- [x] 18.11 Semua versi turunan sinkron: `version.Version`, output CLI, `serverInfo.version`, default installer, nama aset/docs, dan tautan tag rilis.
- [x] 18.12 Dibuat `TestVersionConsistency` di `version/version_test.go`, target Makefile `verify-version`, dan langkah CI `make verify-version`.
- [x] 18.13 Matriks kompatibilitas program, modul, paket, lock, dan rebuild cache lulus tanpa kegagalan.
- [x] 18.14 Buat laporan `docs/laporan/fase-18-pengujian-v2.md`.
- [x] 18.15 Commit: `test: pengujian menyeluruh v2`.

### Fase 19: Dokumentasi, Contoh, dan Panduan Migrasi

- [x] 19.1 `README.md` diperbarui: fitur migrasi/gate v2, persiapan v2.0.0, instalasi tetap menunjuk rilis stabil v1.1.2, contoh, perintah make, struktur, dokumentasi, dan bagian rilis.
- [x] 19.2 `docs/bahasa.md`, `docs/tutorial.md`, `docs/arsitektur.md`, `docs/cli.md`, `docs/instalasi.md`, dan `docs/paket.md` diperbarui untuk v2 dan migrasi.
- [x] 19.3 `docs/migrasi-v1-ke-v2.md` dibuat: breaking change, contoh `idn migrasi`, langkah manual, batas `--kompatibel-v1`, matriks kompatibilitas, versi komponen, v2 default tanpa dual-runtime.
- [x] 19.4 Contoh `examples/kompatibel_v2.idn` ditambahkan dan didaftarkan di `examples/README.md`.
- [x] 19.5 Semua contoh `.idn`, modul, dan paket diverifikasi test otomatis; contoh v2 baru lulus.
- [x] 19.6 Entri `[Unreleased]` ditambahkan di `CHANGELOG.md` beserta tautan perbandingan.
- [x] 19.7 `CONTRIBUTING.md` diperbarui dengan gate versi, alur rilis v2, verifikasi, dan aturan tag/tidak force push.
- [x] 19.8 `docs/arsitektur.md` diperbarui dengan gate versi, test kompatibilitas, migrasi, dan kebijakan kompatibilitas v2.
- [x] 19.9 `AGENTS.md` diperbarui dengan aturan IDN v2 untuk fase, verifikasi, versi, migrasi, rilis, dan pelaporan.
- [x] 19.10 Buat laporan `docs/laporan/fase-19-dokumentasi-v2.md`.
- [x] 19.11 Commit: `docs: dokumentasi dan contoh v2`.

### Fase 20: Rilis v2.0.0

- [x] 20.1 `go test ./...`, coverage **84,4%**, `golangci-lint run` 0 isu, fuzz lexer 30 detik (365.698 eksekusi) dan parser 30 detik (184.626 eksekusi), benchmark evaluator/VM, dan `make verify-version` lulus.
- [x] 20.2 `version/version.go` dinaikkan menjadi `2.0.0`.
- [x] 20.3 Default `AppVersion` di `installer/idn.iss` menjadi `2.0.0`.
- [x] 20.4 Versi terbaru di `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `docs/cli.md`, `docs/instalasi.md`, `docs/arsitektur.md`, `docs/migrasi-v1-ke-v2.md`, `AGENTS.md`, tautan unduhan, dan nama aset `idn_2.0.0_*` diperbarui.
- [x] 20.5 `cmd/idn` dan `lsp` tidak memiliki versi literal; test CLI/LSP/e2e memakai `version.Version`; installer dan dokumen kunci lulus `verify-version`.
- [x] 20.6 Workflow Release memiliki job `guard` yang membandingkan `GITHUB_REF_NAME` dengan `v` + `version.Version`; `release` dan `installer` bergantung pada guard, dan job `release` menjalankan `make verify-version`; simulasi tag cocok/tidak cocok dan validasi YAML lulus.
- [x] 20.7 `goreleaser check` dan `goreleaser release --snapshot --clean` sukses; 6 arsip target `idn_2.0.0-next_*` terbangun; template snapshot membaca `version/version.go` secara dinamis.
- [x] 20.8 Commit: `chore(release): v2.0.0`.
- [x] 20.9 Persetujuan pengguna diperoleh sebelum membuat dan mendorong tag `v2.0.0`.
- [x] 20.10 Tag anotasi `v2.0.0` dibuat pada commit rilis `1c55955`; `master` dan tag sudah di-push ke `origin`.
- [x] 20.11 Workflow Release run `52941185110` selesai sukses pada job `guard`, `release`, dan `installer`.
- [x] 20.12 Aset rilis diverifikasi: 6 arsip target, `idn_2.0.0_windows_amd64_setup.exe`, dan `checksums.txt` (8 aset); semuanya diunduh dan checksum cocok.
- [x] 20.13 Binary Linux amd64 hasil rilis diverifikasi: `idn version` -> `IDN v2.0.0`, `idn eval "6 * 7"` -> `42`, dan LSP `serverInfo.version` -> `2.0.0`.
- [x] 20.14 Installer Windows diverifikasi: PE32 GUI valid; sumber `installer/idn.iss` yang dikompilasi job `installer` mempertahankan shortcut REPL, `NeedsAddPath`, dan `RemoveFromPath`.
- [x] 20.15 Branch `release-v2.0.0` dibuat pada commit `1c55955`, di-push, dan CI branch run `52941588808` sukses.
- [x] 20.16 `docs/laporan/fase-20-rilis-v2.md` dan `docs/laporan/laporan-akhir.md` diperbarui untuk rilis v2.0.0.
- [x] 20.17 Laporan rilis v2.0.0 di-commit dan di-push dengan pesan `docs(laporan): perbarui laporan rilis v2.0.0`; CI diverifikasi setelah push.
- [x] 20.18 Tag `v2.0.0` tidak dipindahkan dan riwayat yang sudah di-push tidak ditulis ulang.

## 5. Berkas Wajib Diperbarui Saat Versi 2.0.0

| Berkas | Yang diperbarui |
|---|---|
| `version/version.go` | Konstanta `Version = "2.0.0"` |
| `cmd/idn/cli.go`, `cmd/idn/migrasi.go` | Tetap memakai `version.Version`; implementasikan `idn migrasi [--check]`; flag `--kompatibel-v1` terbatas bila disepakati |
| `cmd/idn/cli_test.go`, `cmd/idn/e2e_test.go` | Test versi memakai `version.Version`; ekspektasi `IDN v2.0.0` |
| `lsp/lsp.go`, `lsp/lsp_test.go` | `serverInfo.version` memakai `version.Version`; test versi v2 |
| `installer/idn.iss` | Default `AppVersion` 2.0.0; shortcut REPL dan `PATH` dipertahankan |
| `go.mod`, dokumentasi/CI | Pastikan versi Go minimum, Makefile, CI, dan dokumentasi saling kompatibel |
| `Makefile`, test versi | Tambahkan target `verify-version` yang memeriksa kesinkronan versi aplikasi/installer/dokumen kunci |
| `.goreleaser.yml` | Verifikasi template versi/arsip tetap dinamis untuk tag v2.0.0 |
| `.github/workflows/release.yml` | Guard tag == `v` + `version.Version`; verifikasi job `release` dan `installer` memakai tag dinamis |
| `.github/workflows/ci.yml` | Jalankan `verify-version` dan test kesinkronan versi |
| `README.md` | Tautan rilis v2.0.0, nama installer, fitur, bagian rilis |
| `CHANGELOG.md` | Entri `[2.0.0]` dan tautan release |
| `CONTRIBUTING.md` | Contoh commit rilis menjadi `v2.0.0` |
| `docs/cli.md` | Judul, contoh output versi, `serverInfo.version` |
| `docs/instalasi.md` | URL rilis, nama aset `idn_2.0.0_*`, output versi, `/DAppVersion=2.0.0` |
| `docs/arsitektur.md` | Perubahan arsitektur, versi, perilaku installer/tooling |
| `docs/tutorial.md`, `docs/paket.md`, `docs/bahasa.md` | Fitur, contoh, dan migrasi v2 |
| `docs/migrasi-v1-ke-v2.md` | Panduan breaking change dan langkah migrasi |
| `AGENTS.md` atau `AGENTS-v2.md` | Aturan kerja dan fase untuk v2 |
| `examples/` | Contoh diperbarui/ditambah dan diverifikasi test |
| `docs/laporan/` | Laporan fase 11–20 dan laporan rilis/akhir |

Catatan: referensi `v1.1.1`, `v1.1.2`, dan `v1.0.0` di `CHANGELOG.md`, pengumuman rilis lama di `README.md`, laporan fase lama, dan fixture manifest paket tidak ikut diubah kecuali memang bagian dari migrasi data.

## 6. Laporan Fase

Simpan laporan terpisah di `docs/laporan/`:

| Fase | Nama berkas |
|---|---|
| 11 | `fase-11-audit-v2.md` |
| 12 | `fase-12-bahasa-v2.md` |
| 13 | `fase-13-evaluator-v2.md` |
| 14 | `fase-14-vm-v2.md` |
| 15 | `fase-15-stdlib-v2.md` |
| 16 | `fase-16-paket-v2.md` |
| 17 | `fase-17-tooling-v2.md` |
| 18 | `fase-18-pengujian-v2.md` |
| 19 | `fase-19-dokumentasi-v2.md` |
| 20 | `fase-20-rilis-v2.md` |

Setiap laporan memuat tanggal, status, pekerjaan selesai, berkas yang diubah, hasil test/lint/coverage, bug yang diperbaiki, commit, kendala, dan langkah berikutnya.

## 7. Fase 21 (Opsional): Pasca-v2

- [x] 21.1 Hapus flag `--kompatibel-v1` dan kode fallback terbatas setelah masa deprecation berakhir; pertahankan `idn migrasi` untuk proyek lama.
- [x] 21.2 Optimasi performa VM berdasarkan hasil benchmark v2.
- [x] 21.3 Tingkatkan LSP (inkremental sync, fitur editor lanjutan) bila diperlukan.
- [x] 21.4 Dokumentasikan prosedur rilis patch `v2.x`.
- [ ] 21.5 Evaluasi umpan balik pengguna dan susun rilis `v2.1.0` — source, dokumen, dan commit rilis sudah disiapkan; tag `v2.1.0` menunggu persetujuan pengguna.
