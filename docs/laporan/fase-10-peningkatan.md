# Laporan Fase 10: Peningkatan Pasca-1.0

- **Tanggal:** 2026-12-31
- **Status:** Selesai

## Pekerjaan Selesai

- Mixin kelas dengan keyword `campur`:
  - Parser menerima `kelas Anak induk Induk campur MixinA, MixinB { ... }`.
  - `object.Kelas` menyimpan daftar mixin; pencarian metode memeriksa metode kelas sendiri, mixin sesuai urutan, lalu rantai induk.
  - Evaluator dan VM memakai pencarian metode yang sama.
- Modul bawaan `refleksi` di `stdlib/refleksi.go`:
  - `nama_kelas`, `metode`, `punya_metode`, `field`, `atur_field`, dan `panggil`.
- Package manager sederhana di `paket/`:
  - Manifest `idn.toml`, lock `idn.lock`, cache `.idn/paket/`.
  - Dependensi `path:` dan `git:`, deteksi siklus, unduh/kloning, pemasangan.
  - Perintah `idn paket init|tambah|hapus|daftar|pasang`.
  - Impor paket pada evaluator dan VM melalui `RegisterPackageModule`.
- Formatter di `format/` dan perintah `idn fmt [--check]`:
  - Indentasi empat spasi, normalisasi spasi operator, penghapusan titik koma, pemeliharaan komentar dan baris kosong.
  - Mendukung berkas dan stdin.
- Bytecode VM di `vm/`:
  - Compiler AST ke chunk instruksi, konstanta, nama, dan posisi.
  - Eksekusi stack VM untuk operator, kontrol alur, fungsi/closures, kelas/mixin, error, impor lokal/paket, modul bawaan, dan refleksi.
  - Perintah `idn vm <berkas>` dan `idn run --vm <berkas>`.
- Server LSP di `lsp/` dan perintah `idn lsp`:
  - Framing `Content-Length`, inisialisasi/shutdown, sinkronisasi dokumen penuh, diagnostik sintaks, hover, dan completion.
- Debugger di `cmd/idn/debug.go`:
  - Hook per statement melalui `Evaluator.SetStepHook`, snapshot frame, breakpoint, langkah, lanjut, info, hapus breakpoint, bantuan, dan keluar.
  - `lineReader` bersama mencegah perintah debugger bertabrakan dengan `masukan` program.
- Dokumentasi diperbarui: `README.md`, `docs/bahasa.md`, `docs/arsitektur.md`, `docs/tutorial.md`, `CONTRIBUTING.md`, dan `CHANGELOG.md`.
- Rilis v1.1.0:
  - Versi CLI dinaikkan ke `1.1.0`, CHANGELOG dan README diperbarui.
  - Tag anotasi `v1.1.0` dibuat pada commit rilis `f2bdf38` dan didorong ke remote.
  - Workflow Release sukses; GitHub Release `v1.1.0` tersedia dengan 6 arsip target dan `checksums.txt`.
- Rilis v1.1.1:
  - Paket `version/` menjadi sumber tunggal versi; CLI dan `serverInfo.version` LSP kini melaporkan `1.1.1`.
  - Ikon resmi merah putih dengan bendera Indonesia ditambahkan di `assets/icon.svg`, `assets/icon.png`, dan `assets/icon.ico`.
  - Installer Windows Inno Setup `installer/idn.iss` ditambahkan; workflow Release memiliki job `installer` yang membangun dan mengunggah `idn_1.1.1_windows_amd64_setup.exe` serta memperbarui `checksums.txt`.
  - Dokumentasi lengkap ditambahkan: `docs/instalasi.md`, `docs/cli.md`, `docs/paket.md`; README, tutorial, arsitektur, CONTRIBUTING, dan CHANGELOG diperbarui.
  - Contoh baru: `examples/mixin.idn`, `examples/refleksi.idn`, proyek `examples/paket/`, dan daftar lengkap `examples/README.md`; contoh package manager diuji otomatis.
  - Tag anotasi `v1.1.1` dibuat pada commit rilis `ce74b7c` dan didorong ke remote; GitHub Release `v1.1.1` tersedia.
- Rilis v1.1.2:
  - Installer Windows: shortcut Start Menu/Desktop membuka REPL (`idn repl`); direktori instalasi ditambahkan ke `PATH` sistem secara otomatis dan entri `PATH` dihapus saat uninstall.
  - Versi CLI/LSP, dokumentasi, installer default, dan tautan unduhan dinaikkan ke `1.1.2`.
  - Test CLI, end-to-end, dan LSP kini memakai `version.Version` sehingga tidak perlu mengubah literal versi setiap rilis.
  - `docs/arsitektur.md` diperbarui menjelaskan perilaku shortcut dan `PATH` installer.
  - Tag anotasi `v1.1.2` dibuat pada commit `abc04a3` dan didorong ke remote; GitHub Release `v1.1.2` tersedia.

## Berkas yang Dibuat atau Diubah

Dibuat:

- `format/format.go`, `format/format_test.go`
- `paket/paket.go`, `paket/paket_test.go`
- `vm/compiler.go`, `vm/vm.go`, `vm/vm_test.go`
- `lsp/lsp.go`, `lsp/lsp_test.go`
- `stdlib/refleksi.go`
- `cmd/idn/packages.go`, `cmd/idn/paket.go`, `cmd/idn/fmt.go`, `cmd/idn/vm.go`, `cmd/idn/debug.go`, `cmd/idn/phase10_test.go`
- `version/version.go`, `assets/icon.svg`, `assets/icon.png`, `assets/icon.ico`, `installer/idn.iss`
- `docs/instalasi.md`, `docs/cli.md`, `docs/paket.md`, `examples/README.md`, `examples/mixin.idn`, `examples/refleksi.idn`, `examples/paket/`

Diubah:

- `ast/ast.go`, `parser/parser.go`, `parser/parser_test.go`
- `token/token.go`, `token/token_test.go`, `lexer/lexer_test.go`
- `object/function.go`, `object/environment.go`, `object/object_test.go`
- `evaluator/evaluator.go`, `evaluator/import.go`, `evaluator/evaluator_test.go`
- `stdlib/modules.go`, `stdlib/stdlib_test.go`
- `cmd/idn/cli.go`, `cmd/idn/repl.go`
- `README.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, `docs/bahasa.md`, `docs/arsitektur.md`, `docs/tutorial.md`
- Perubahan v1.1.2: `installer/idn.iss`, `version/version.go`, `cmd/idn/cli_test.go`, `cmd/idn/e2e_test.go`, `lsp/lsp_test.go`, `docs/instalasi.md`, `docs/cli.md`, `docs/arsitektur.md`, `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`

## Hasil Test

- `go test ./...`: lulus semua paket.
- `go test ./... -coverprofile=coverage.out`: total coverage **84,3%**.
  - `ast` 100,0%, `cmd/idn` 83,4%, `evaluator` 81,9%, `format` 79,4%, `lexer` 98,7%, `lsp` 84,2%, `object` 93,7%, `paket` 80,8%, `parser` 89,0%, `stdlib` 84,2%, `token` 100,0%, `vm` 80,3%.
- `golangci-lint run`: 0 isu.
- Fuzz dan benchmark tidak dijalankan ulang pada fase ini; hasil Fase 8 tetap berlaku untuk kode sebelumnya.
- Push `master` ke `origin`: berhasil (`c2bdb09..f2bdf38`).
- CI `master` untuk commit Phase 10: `76a614f` (run `52886811138`) sukses, `ba3c2de` (run `52886966721`) sukses, `f2bdf38` (run `52887747327` dan `52887756902`) sukses.
- `goreleaser check`: konfigurasi valid.
- `goreleaser release --snapshot --clean`: sukses, 6 target terbangun.
- Workflow Release `v1.1.0`: run `52887756905`, sukses.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.1.0`.
- Aset rilis: 6 arsip Linux/macOS/Windows amd64/arm64 dan `checksums.txt`; semua checksum cocok setelah diunduh.
- Binary Linux amd64 dari Release: `idn version` -> `IDN v1.1.0`; `idn eval "6 * 7"` -> `42`.
- Verifikasi v1.1.1:
  - `go test ./...` lulus; `golangci-lint run` 0 isu; coverage total **84,3%**.
  - `goreleaser check` valid; `goreleaser release --snapshot --clean` sukses, 6 target terbangun.
  - CI `ce74b7c` sukses: run `52890025567` dan `52890007463`.
  - Workflow Release `v1.1.1` run `52890025522` sukses pada job `release` dan `installer`.
  - GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.1.1`.
  - Aset: 6 arsip target, `idn_1.1.1_windows_amd64_setup.exe`, dan `checksums.txt`; seluruh checksum cocok.
  - Binary Linux amd64: `idn version` -> `IDN v1.1.1`; `idn eval "6 * 7"` -> `42`. Installer Windows terverifikasi sebagai PE32 GUI executable.
- Verifikasi v1.1.2:
  - `go test ./...` lulus; `golangci-lint run` 0 isu; coverage total **84,3%**.
  - `goreleaser check` valid; `goreleaser release --snapshot --clean` sukses, 6 target terbangun (`1.1.2-next`).
  - CI `abc04a3` sukses: run `52923840899` (`v1.1.2`) dan `52923832501` (`master`).
  - Workflow Release `v1.1.2` run `52923840865` sukses pada job `release` dan `installer`.
  - GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.1.2`.
  - Aset: 6 arsip target, `idn_1.1.2_windows_amd64_setup.exe`, dan `checksums.txt`; seluruh checksum cocok.
  - Binary Linux amd64: `idn version` -> `IDN v1.1.2`; `idn eval "6 * 7"` -> `42`; LSP `initialize` -> `serverInfo.version: "1.1.2"`.
  - Installer Windows hasil job `installer` terverifikasi sebagai PE32 GUI executable.

## Bug yang Diperbaiki

- Parser lock package manager menghapus field kosong terakhir karena `TrimSpace` sebelum split; diperbaiki agar field kosong tetap terbaca.
- Formatter menghasilkan baris kosong berlebih setelah titik koma dan salah memindahkan komentar setelah baris kosong; diperbaiki.
- Test framing LSP memakai panjang frame yang salah; diperbaiki.
- Pemeriksaan lint menemukan kebutuhan `gofmt -s` dan salah eja `variabel`; diperbaiki.
- Debugger dan `masukan` program berpotensi berebut buffer stdin; diperbaiki dengan `lineReader` bersama.
- `serverInfo.version` LSP masih `1.0.0` pada v1.1.0; diperbaiki dengan paket `version/` dan test LSP yang memeriksa versi dari `version.Version`.
- Shortcut installer Windows v1.1.1 menjalankan `idn.exe` tanpa argumen sehingga hanya menampilkan bantuan; pada v1.1.2 shortcut Start Menu/Desktop diperbaiki agar menjalankan `idn repl`.

## Commit

- `76a614f` — `feat: selesaikan peningkatan pasca-1.0`
- `ba3c2de` — `docs(laporan): laporan fase 10`
- `f2bdf38` — `chore(release): v1.1.0` (ditandai tag `v1.1.0`)
- `985012a` — `feat: tambah ikon, installer, dan dokumentasi v1.1.1`
- `ce74b7c` — `chore(release): v1.1.1` (ditandai tag `v1.1.1`)
- `0179b8b` — `chore(release): v1.1.2`
- `abc04a3` — `docs(arsitektur): perbarui perilaku installer` (ditandai tag `v1.1.2`)
- Laporan rilis ini diperbarui terpisah dengan pesan `docs(laporan): perbarui laporan rilis v1.1.2`.

## Kendala atau Pertanyaan

- `gh` tidak terpasang, sehingga verifikasi CI/rilis dilakukan memakai GitHub REST API dan `curl`; semua verifikasi berhasil.
- Inno Setup 6.7.1 dipasang sementara oleh job `installer` di runner Windows GitHub Actions; `installer/idn.iss` v1.1.2 berhasil dikompilasi dan installer diunggah ke Release.
- Tidak ada blocker tersisa.

## Langkah Berikutnya

- Tidak ada pekerjaan wajib lanjutan. Rilis berikutnya dapat dibuat dengan prosedur yang sama setelah perubahan baru disetujui.
