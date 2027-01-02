# Laporan Akhir Proyek IDN

- **Tanggal:** 2027-01-02
- **Status:** Fase 0–28 selesai; rilis v1.0.0–v2.5.0, v3.0.0, v3.1.0, dan v3.2.0 sudah terbit; rilis patch v3.2.1 sudah terbit dan terverifikasi; rilis v3.3.0 sudah terbit dan terverifikasi.
- CI Fase 26: run `53139302572` (`0d745f4`) dan `53142941692` (`65a4a98`) sukses seluruh 7 job.

## Ringkasan Fase

| Fase | Status | Commit utama | Laporan |
|---|---|---|---|
| 0 Persiapan proyek | Selesai | `d941608` | `docs/laporan/fase-00-persiapan.md` |
| 1 Lexer | Selesai | `a0a13f0` | `docs/laporan/fase-01-lexer.md` |
| 2 Parser | Selesai | `1cf163b` | `docs/laporan/fase-02-parser.md` |
| 3 Objek dan scope | Selesai | `ce05acf` | `docs/laporan/fase-03-objek-scope.md` |
| 4 Evaluator | Selesai | `002d265` | `docs/laporan/fase-04-evaluator.md` |
| 5 Stdlib | Selesai | `56668ad` | `docs/laporan/fase-05-stdlib.md` |
| 6 CLI dan REPL | Selesai | `68e6f2a` | `docs/laporan/fase-06-cli-repl.md` |
| 7 Contoh dan dokumentasi | Selesai | `1f2872d` | `docs/laporan/fase-07-contoh-dokumentasi.md` |
| 8 Pengujian dan kualitas | Selesai | `27920a7` | `docs/laporan/fase-08-pengujian.md` |
| 9 Rilis v1.0.0 | Selesai | `8dc8ebe` | `docs/laporan/fase-09-rilis.md` |
| 10 Peningkatan pasca-1.0 | Selesai | `76a614f` | `docs/laporan/fase-10-peningkatan.md` |
| 11 Audit dan keputusan v2 | Selesai | `de6c0ad` | `docs/laporan/fase-11-audit-v2.md` |
| 12 Bahasa v2 dan seed fuzz | Selesai | `2ff35e1` | `docs/laporan/fase-12-bahasa-v2.md` |
| 13 Evaluator v2 | Selesai | `226eed1` | `docs/laporan/fase-13-evaluator-v2.md` |
| 14 VM v2 dan benchmark | Selesai | `26ac0eb` | `docs/laporan/fase-14-vm-v2.md` |
| 15 Stdlib v2 | Selesai | `a915f7d` | `docs/laporan/fase-15-stdlib-v2.md` |
| 16 Paket v2 | Selesai | `546e2c2` | `docs/laporan/fase-16-paket-v2.md` |
| 17 Tooling dan migrasi v2 | Selesai | `c99b9d1` | `docs/laporan/fase-17-tooling-v2.md` |
| 18 Pengujian menyeluruh v2 | Selesai | `b972810` | `docs/laporan/fase-18-pengujian-v2.md` |
| 19 Dokumentasi dan contoh v2 | Selesai | `fe9f311` | `docs/laporan/fase-19-dokumentasi-v2.md` |
| 20 Rilis v2.0.0 | Selesai | `1c55955` | `docs/laporan/fase-20-rilis-v2.md` |
| 21 Pasca-v2 / v2.1.0 | Selesai | `8d323d6` | `docs/laporan/fase-21-pasca-v2.md` |
| 22 Fondasi mutu / v2.2.0 | Selesai | `32873ca` | `docs/laporan/fase-22-fondasi-mutu.md` |
| 23 Kenyamanan sintaks / v2.3.0 | Selesai | `23e5118` | `docs/laporan/fase-23-kenyamanan-sintaks.md` |
| 24 Pustaka standar / v2.4.0 | Selesai | `c6c4b69` | `docs/laporan/fase-24-pustaka-standar.md` |
| 25 Tipe dan OOP / v2.5.0 | Selesai | `cb2f515` | `docs/laporan/fase-25-tipe-oop.md` |
| 26 Perubahan mayor / v3.0.0 | Selesai | `69f8079` | `docs/laporan/fase-26-perubahan-mayor-konkurensi.md` |
| 27 Performa / v3.1.0 | Selesai | `dbba53a` | `docs/laporan/fase-27-performa.md` |
| 28 Tooling dan ekosistem / v3.2.0 | Selesai | `64ec73a` | `docs/laporan/fase-28-tooling-ekosistem.md` |

## Hasil Terakhir

- Fase 27 (`dbba53a`): constant folding, `idn run` default VM + `--evaluator`, `idn build`; coverage 80,0%; fuzz 5 menit PASS; CI `53153189471` sukses; rilis `v3.1.0` run `53155143587` sukses; 8 aset checksum cocok.

- Fase 25 (`cb2f515`):
  - `make verify-version`: lulus untuk `version.Version` = `2.5.0`.
  - `go test ./... -count=1` dan `go test -race ./... -count=1`: seluruh paket lulus.
  - Coverage total: **80,0%**; `golangci-lint run`: 0 isu; `git diff --check`: lulus.
  - Fuzz diferensial evaluator/VM 5 menit: lulus, 1.377.090 eksekusi, 85 interesting baru, tanpa perbedaan/panic/hang.
  - Fitur v2.5: anotasi tipe dinamis, `idn cek`, `antarmuka`, anggota statis/privat, `enum`, hierarki kelas error, dan `tangkap` bertipe; contoh `examples/tipe_oop.idn` + golden.
  - CI run `53127541908` pada `master` `b4e2969`: sukses seluruh 7 job (Test Linux/macOS/Windows, Race, Lint, Govulncheck, Benchmark); run sebelumnya `53125777791` gagal Benchmark karena regresi alokasi metadata dan sudah diperbaiki dengan `b4e2969`.
  - Rilis v2.5.0: workflow Release run `53129367614` sukses (`guard`, `release`, `installer`); CI tag run `53129367649` sukses; 8 aset tersedia dan seluruh checksum cocok; binary Linux `IDN v2.5.0` dan `eval "6 * 7"` -> `42`.
- Fase 24 (`c6c4b69`):
  - `make verify-version`: lulus untuk `version.Version` = `2.4.0`.
  - `go test ./... -count=1` dan `go test -race ./... -count=1`: seluruh paket lulus.
  - Coverage total: **81,5%**; `golangci-lint run`: 0 isu; `git diff --check`: lulus.
  - Fuzz diferensial evaluator/VM 5 menit: lulus, 1.376.344 eksekusi, 40 interesting baru, tanpa perbedaan/panic/hang.
  - Modul `json`, `sistem`, `path`, `berkas` diperluas, `regex`, `http`, `uji`, `kripto`; perintah `idn test`; argumen program; model izin `stdlib.Permissions`; contoh `examples/pustaka_standar.idn`.
  - CI run `53117591273` pada `master` `26a0b50`: sukses seluruh 7 job (Test Linux/macOS/Windows, Race, Lint, Govulncheck, Benchmark).
  - Rilis v2.4.0: workflow Release run `53118919409` sukses (`guard`, `release`, `installer`); CI tag run `53118919254` sukses; 8 aset tersedia dan seluruh checksum cocok; binary Linux `IDN v2.4.0` dan `eval "6 * 7"` -> `42`.
- Fase 23 (`23e5118`):
  - `make verify-version`: lulus untuk `version.Version` = `2.3.0`.
  - `go test ./... -count=1` dan `go test -race ./... -count=1`: seluruh paket lulus.
  - Coverage total: **82,8%**; `golangci-lint run`: 0 isu; `git diff --check`: lulus.
  - Fuzz diferensial evaluator/VM 5 menit final: lulus, 3.630.696 eksekusi, 124 interesting baru, tanpa perbedaan/panic/hang (fuzz sebelumnya juga lulus 3.881.770 eksekusi).
  - Fitur v2.3: operator gabungan, interpolasi teks, parameter default/bernama/variadik, `akhirnya`, `rentang` lazy, destrukturisasi, dan `pilih`/`kasus`; contoh `examples/kenyamanan_sintaks.idn` dan golden konformansi ditambahkan.
  - CI run `53104622952` pada `master` `ff0d3a8`: sukses seluruh 7 job (Test Linux/macOS/Windows, Race, Lint, Govulncheck, Benchmark); run sebelumnya `53103528526` gagal Benchmark karena regresi alokasi parameter binding dan sudah diperbaiki dengan `ff0d3a8`.
  - Rilis v2.3.0: workflow Release run `53105919623` sukses (`guard`, `release`, `installer`); CI tag run `53105919658` sukses; 8 aset tersedia dan seluruh checksum cocok; binary Linux `IDN v2.3.0` dan `eval "6 * 7"` -> `42`.
- Fase 22 (`32873ca`):
  - `make verify-version`: lulus untuk `version.Version` = `2.2.0`.
  - `go test ./... -count=1` dan `go test -race ./... -count=1`: seluruh paket lulus.
  - Coverage total: **85,0%**.
  - `golangci-lint run`: 0 isu; `git diff --check`: lulus.
  - Fuzz diferensial evaluator/VM 5 menit: lulus, 3.654.915 eksekusi, 263 interesting baru, tanpa perbedaan/panic/hang.
  - `govulncheck@v1.11.0 ./...`: tidak ada kerentanan.
  - Uji lokal gate benchmark dengan commit dasar `3236a1d` dan `-count=5`: tidak ada regresi lebih dari 20%.
  - CI run `53090892712` untuk `master` `34b1103`: sukses seluruh 7 job (Test Linux/macOS/Windows, Race, Lint, Govulncheck, Benchmark).
  - Rilis v2.2.0: workflow Release run `53095948518` sukses (`guard`, `release`, `installer`); CI tag run `53095948502` sukses; 8 aset tersedia dan seluruh checksum cocok; binary Linux `IDN v2.2.0` dan `eval "6 * 7"` -> `42`.
- Fase 21: `make verify-version` lulus untuk `version.Version` = `2.1.0`; coverage total 84,7%; fuzz lexer 30 detik dan parser 30 detik lulus; benchmark evaluator 22,7–23,9 ms/op (allocs 115.000), VM 23,1–26,5 ms/op (allocs 74.546).
- `goreleaser check`: valid.
- `goreleaser release --snapshot --clean`: sukses, 6 arsip `idn_2.1.0-next_*`; binary snapshot melaporkan `IDN v2.1.0`.
- GoReleaser snapshot historis: Fase 9, Phase 10, v1.1.1, v1.1.2, `2.0.0-next` (Fase 20), dan `2.1.0-next` (Fase 21) semuanya sukses untuk 6 target.
- CI:
  - `master` `f28b995` (laporan fase 20): run `52941046799` sukses.
  - tag `v2.0.0` / commit `1c55955`: CI run `52941185118` sukses.
  - branch `release-v2.0.0`: CI run `52941588808` sukses.
  - `master` `766e361` (laporan fase 21): CI run `53080678728` sukses.
  - tag `v2.1.0` / commit `8d323d6`: CI run `53081058681` sukses.
- Workflow Release `v2.1.0`: run `53081058701`, sukses pada job `guard`, `release`, dan `installer`.
- Verifikasi aset rilis v2.1.0: 8 aset (6 arsip target, installer, `checksums.txt`) diunduh dan seluruh checksum cocok; binary Linux `idn version` → `IDN v2.1.0`, `idn eval "6 * 7"` → `42`, LSP `serverInfo.version` → `"2.1.0"`; installer dikenali sebagai PE32 executable.
- Workflow Release `v2.0.0`: run `52941185110`, sukses pada job `guard`, `release`, dan `installer`.
- Verifikasi aset rilis v2.0.0: 8 aset (6 arsip target, installer, `checksums.txt`) diunduh dan seluruh checksum cocok.
- Tag `v2.1.0`: annotated, menunjuk commit `8d323d6`; tidak dipindahkan setelah publikasi.

## Status Rilis

### v3.3.0

- Commit implementasi `f2ffaed`, commit rilis `21e25b0`, laporan `314d4e1`, `321b9e6`, `73e27be`; laporan `docs/laporan/rilis-v3.3.0.md`.
- Verifikasi lokal: test, race, lint, benchmark gate, coverage 80,2% lulus; CI run `53249086352` sukses.
- Tag `v3.3.0`: annotated, menunjuk commit `321b9e6`; workflow Release run `53252282844` sukses; CI tag run `53252282799` sukses; 8 aset tersedia dan checksum cocok; binary Linux `IDN v3.3.0`, `eval "6 * 7"` -> `42`.

### v3.2.1

- Commit implementasi `d4291ae`, commit rilis `53a82c8`, laporan `375e1ce`; laporan `docs/laporan/rilis-v3.2.1.md`.
- Verifikasi lokal: test, race, lint, fuzz diferensial 5 menit, benchmark gate, coverage 80,3% lulus; CI run `53241317139` sukses.
- Tag `v3.2.1`: annotated, menunjuk commit `8bf97c1`; workflow Release run `53243089097` sukses; CI tag run `53243089082` sukses; 8 aset tersedia dan checksum cocok; binary Linux `IDN v3.2.1`, `eval "6 * 7"` -> `42`.

### v3.2.0

- Tag: `v3.2.0`, annotated, menunjuk commit `0eb46da`; workflow Release run `53188739625` sukses (`guard`, `release`, `installer`); CI tag run `53188739556` sukses; 8 aset tersedia dan checksum cocok; binary Linux `IDN v3.2.0`, `eval "6 * 7"` -> `42`.
- Implementasi: `64ec73a`, `9b62a1a`, `f016ce1`, `015fce0`; coverage 80,0%; fuzz 5 menit PASS; CI run `53186956138` sukses seluruh 7 job.

### v3.1.0

- Tag: `v3.1.0`, annotated, menunjuk commit `e5bbfc8`; workflow Release run `53155143587` sukses (`guard`, `release`, `installer`); 8 aset tersedia dan checksum cocok; binary Linux `IDN v3.1.0`, `eval "6 * 7"` -> `42`.
- Implementasi: `dbba53a`, `d1c9f13`, `e5bbfc8`; CI run `53153189471` sukses seluruh 7 job; coverage 80,0%; fuzz 5 menit PASS. CI tag run `53155143510` masih antre saat laporan diperbarui.

### v3.0.0

- Tag: `v3.0.0`, annotated, menunjuk commit `65a4a98`; tidak dipindahkan setelah terbit.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v3.0.0`.
- Workflow Release sukses: run `53145013832` (`guard`, `release`, `installer`); CI tag sukses: run `53145013815`.
- 8 aset tersedia; seluruh checksum cocok; binary Linux `IDN v3.0.0`, `eval "6 * 7"` -> `42`.
- Implementasi: `69f8079`, `92c4471`, `0d745f4`; laporan/CI: `aa26184`, `65a4a98`.
- Coverage 80,9%; fuzz 5 menit lulus (1.389.961 eksekusi, 89 interesting).

### v2.5.0

- Tag: `v2.5.0`, annotated, menunjuk commit `b4e2969` (`perf: optimalkan metadata tipe dan kelas`); tidak dipindahkan setelah terbit.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.5.0`.
- Workflow Release sukses: run `53129367614` (job `guard`, `release`, `installer`); CI tag sukses: run `53129367649`.
- Aset tersedia: 6 arsip target, `idn_2.5.0_windows_amd64_setup.exe`, dan `checksums.txt`; seluruh checksum diunduh dan diverifikasi cocok.
- Binary Linux amd64 dari Release: `idn version` -> `IDN v2.5.0`; `idn eval "6 * 7"` -> `42`.
- Commit implementasi: `cb2f515`; laporan `dab5927`, `8ceb244`; optimasi performa `b4e2969`; sudah di-push ke `master`.

### v2.4.0

- Tag: `v2.4.0`, annotated, menunjuk commit `c6c4b69` (`feat(stdlib): lengkapi pustaka standar v2.4.0`); tidak dipindahkan setelah terbit.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.4.0`.
- Workflow Release sukses: run `53118919409` (job `guard`, `release`, `installer`); CI tag sukses: run `53118919254`.
- Aset tersedia: 6 arsip target, `idn_2.4.0_windows_amd64_setup.exe`, dan `checksums.txt`; seluruh checksum diunduh dan diverifikasi cocok.
- Binary Linux amd64 dari Release: `idn version` -> `IDN v2.4.0`; `idn eval "6 * 7"` -> `42`.
- Commit implementasi: `ffb08af`, `c6c4b69`; laporan `26a0b50`, `148756b`; sudah di-push ke `master`.

### v2.3.0

- Version `2.3.0` disiapkan di `version.Version`, installer, README, CHANGELOG, CONTRIBUTING, dan dokumen kunci.
- Tag: `v2.3.0`, annotated, menunjuk commit `ff0d3a8` (`perf: jalur cepat binding parameter sederhana`); tidak dipindahkan setelah terbit.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.3.0`.
- Workflow Release sukses: run `53105919623` (job `guard`, `release`, `installer`); CI tag sukses: run `53105919658`.
- Aset tersedia: 6 arsip target, `idn_2.3.0_windows_amd64_setup.exe`, dan `checksums.txt`; seluruh checksum diunduh dan diverifikasi cocok.
- Binary Linux amd64 dari Release: `idn version` -> `IDN v2.3.0`; `idn eval "6 * 7"` -> `42`.
- Commit fase: `23e5118`, laporan `5f563ea`, perbaikan performa `ff0d3a8`; sudah di-push ke `master`.

### v2.2.0

- Tag: `v2.2.0`, annotated, menunjuk commit `32873ca` (`test: fondasi mutu fase 22`); tidak dipindahkan setelah terbit.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.2.0`.
- Workflow Release sukses: run `53095948518` (job `guard`, `release`, `installer`).
- CI tag sukses: run `53095948502`; CI `master` untuk laporan `b1c2f73`: run `53091384058`.
- Aset tersedia: 6 arsip target, `idn_2.2.0_windows_amd64_setup.exe`, dan `checksums.txt`; seluruh checksum diunduh dan diverifikasi cocok.
- Binary Linux amd64 dari Release: `idn version` -> `IDN v2.2.0`; `idn eval "6 * 7"` -> `42`.
- Versi aplikasi/installer/dokumen `2.2.0`; tidak ada breaking change sintaks/semantik bahasa maupun skema `idn.toml`/`idn.lock` v1.

### v2.0.0

- Tag: `v2.0.0`, annotated, menunjuk commit `1c55955`.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.0.0`.
- Workflow Release sukses: run `52941185110` (job `guard`, `release`, `installer`).
- Aset tersedia:
  - Linux amd64/arm64
  - macOS amd64/arm64
  - Windows amd64/arm64
  - `idn_2.0.0_windows_amd64_setup.exe` (installer Inno Setup 6.7.1)
  - `checksums.txt` (termasuk checksum installer)
- Semua checksum aset diunduh dan diverifikasi; hasil cocok.
- Binary Linux amd64 dari Release dijalankan:
  - `idn version` -> `IDN v2.0.0`;
  - `idn eval "6 * 7"` -> `42`;
  - LSP `initialize` melaporkan `serverInfo.version: "2.0.0"`.
- Installer Windows terverifikasi sebagai PE32 GUI executable (Intel 80386, 11 sections); skrip `installer/idn.iss` mempertahankan shortcut Start Menu/Desktop yang membuka REPL, `PATH` otomatis saat install, dan penghapusan `PATH` saat uninstall.
- Branch `release-v2.0.0` dibuat pada commit `1c55955` dan di-push; CI sukses (run `52941588808`).
- Kebijakan v2: tidak ada breaking change sintaks/semantik bahasa atau skema `idn.toml`/`idn.lock` v1; migrasi resmi melalui `idn migrasi [--check]`; tidak ada `--kompatibel-v1` atau dual-runtime permanen.
- Tag tidak dipindahkan setelah publikasi.

### v1.1.2

- Tag: `v1.1.2`, annotated, menunjuk commit `abc04a3`.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.1.2`.
- Workflow Release sukses: run `52923840865` (job `release` dan `installer`).
- Aset tersedia: 6 arsip target, `idn_1.1.2_windows_amd64_setup.exe`, dan `checksums.txt`; seluruh checksum cocok.
- Binary Linux amd64: `idn version` -> `IDN v1.1.2`; `idn eval "6 * 7"` -> `42`; LSP `serverInfo.version: "1.1.2"`.
- Installer Windows PE32 dengan shortcut REPL dan `PATH` otomatis; tag tidak dipindahkan.

### v1.1.1

- Tag: `v1.1.1`, annotated, menunjuk commit `ce74b7c`.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.1.1`.
- Workflow Release sukses: run `52890025522` (job `release` dan `installer`).
- Aset tersedia: 6 arsip target, `idn_1.1.1_windows_amd64_setup.exe`, dan `checksums.txt`; seluruh checksum cocok.
- Binary Linux amd64: `idn version` -> `IDN v1.1.1`; `idn eval "6 * 7"` -> `42`.
- Installer Windows PE32 valid; tag tidak dipindahkan.

### v1.1.0

- Tag: `v1.1.0`, annotated, menunjuk commit `f2bdf38`.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.1.0`.
- Workflow Release sukses: run `52887756905`.
- Aset tersedia: 6 arsip target dan `checksums.txt`; seluruh checksum cocok.
- Binary Linux amd64: `idn version` -> `IDN v1.1.0`; `idn eval "6 * 7"` -> `42`.
- Tag tidak dipindahkan.

### v1.0.0

- Tag: `v1.0.0`, annotated, menunjuk commit `8dc8ebe`.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.0.0`.
- Workflow Release sukses: run `52826408508`.
- Aset tersedia: 6 arsip target dan `checksums.txt`; seluruh checksum cocok.
- Binary Linux amd64: `idn version` -> `IDN v1.0.0`; `idn eval "6 * 7"` -> `42`.
- Tag tidak dipindahkan.

## Masalah yang Belum Selesai

- Filesystem workspace `/media/ishikawauta/.../IDN` pernah mengalami I/O error USB dan read-only saat sesi Fase 21; pekerjaan dilanjutkan dari mirror `/tmp/opencode/idn-backup` pada saat itu. Mount sudah dipulihkan dan renovasi berjalan kembali di workspace.
- Branch rilis historis `release-v1.0.0`, `release-v1.1.0`, `release-v1.1.1`, `release-v1.1.2`, `release-v2.0.0`–`release-v3.2.1` tersedia sebagai jejak rilis; branch rilis terbaru adalah `release-v3.2.1`. Patch v3.2.1 dikerjakan di branch kerja `fix/v3.2.1`, dan v3.3.0 di branch kerja `feat/v3.3.0`; keduanya di-merge ke `master` tanpa branch rilis baru.
- GitHub Actions masih memberi warning deprecation Node.js 20 untuk action `checkout@v4`, `setup-go@v5`, `upload-artifact@v4`; tidak mengganggu fungsi workflow.
- `setup-go` memberi warning cache karena repository tidak memiliki `go.sum`; proyek tidak memiliki dependensi eksternal.
- Tidak ada blocker rilis yang belum selesai; rilis v3.2.0, patch v3.2.1, dan rilis v3.3.0 sudah terverifikasi dan tag tidak dipindahkan.

## Catatan Teknis

- Tool Go 1.27.5, `golangci-lint` v2.16.0, dan GoReleaser v2.20.7 tersedia di `/tmp/opencode/tools` untuk verifikasi lokal; tidak ditambahkan ke repository.
- `version/version.go` adalah sumber tunggal versi CLI dan LSP; versi aktif `3.3.0`; `serverInfo.version` dan `idn version` mengikuti `version.Version`.
- `make verify-version` menjalankan `TestVersionConsistency` yang memeriksa default installer, README, CHANGELOG, CONTRIBUTING, `docs/cli.md`, dan `docs/instalasi.md`; langkah ini dijalankan di CI dan workflow Release.
- Workflow Release memiliki job `guard` yang menolak tag yang tidak sama dengan `v` + `version.Version`; job `release` dan `installer` memakai izin minimal dengan `contents: write` hanya di job yang membutuhkan.
- `.goreleaser.yml` membaca versi snapshot secara dinamis dari `version/version.go`; rilis tag memakai versi tag (`3.3.0`).
- Inno Setup 6.7.1 digunakan oleh job `installer` di Windows runner untuk membangun `idn_2.1.0_windows_amd64_setup.exe`.
- `docs/migrasi-v1-ke-v2.md` dan `idn migrasi [--check]` menjadi pintu migrasi resmi; tidak ada `--kompatibel-v1` atau dual-runtime permanen.
- Tidak ada force push, perubahan riwayat, atau pemindahan tag yang sudah diterbitkan.
