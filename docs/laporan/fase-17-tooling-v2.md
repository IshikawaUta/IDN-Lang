# Laporan Fase 17: CLI, REPL, Formatter, Debugger, dan LSP v2

- **Tanggal:** 2026-12-31
- **Status:** Selesai

## Pekerjaan Selesai

- Menambahkan perintah `idn migrasi [--check] [path...]` di `cmd/idn/migrasi.go`:
  - memeriksa berkas `.idn`, `idn.toml`, dan `idn.lock`;
  - tanpa path, memindai direktori kerja saat ini secara rekursif;
  - melewati direktori `.git`, `.idn`, dan `vendor`;
  - `--check`/`-c` tidak mengubah berkas;
  - melaporkan berkas yang kompatibel atau error validasi.
- Menambahkan `paket.ParseLock` dan memakai `paket.ParseManifest` untuk validasi manifest/lock.
- Memperbarui `cmd/idn/cli.go`: registrasi perintah `migrasi` dan teks penggunaan CLI.
- Sesuai keputusan spesifikasi, tidak menambahkan `--kompatibel-v1` atau dual-runtime.
- Memverifikasi REPL, formatter, debugger, LSP, dan `idn version`/`serverInfo.version` tetap memakai `version.Version`; tidak ada perubahan perilaku yang diperlukan pada komponen tersebut.
- Menambahkan test `cmd/idn/migrasi_test.go` untuk:
  - pemindaian direktori dan mode `--check` tanpa perubahan berkas;
  - laporan kompatibel dan ringkasan `0 diubah`;
  - direktori kosong, file eksplisit, `--help`, file tidak didukung;
  - error sintaks `.idn`, manifest tidak valid, lock tidak valid, opsi tidak dikenal, dan path hilang.
- Memperbarui dokumentasi `docs/cli.md`, `docs/tutorial.md`, dan `docs/arsitektur.md`.

## Berkas yang Dibuat atau Diubah

Dibuat:

- `cmd/idn/migrasi.go`
- `cmd/idn/migrasi_test.go`
- `docs/laporan/fase-17-tooling-v2.md`

Diubah:

- `cmd/idn/cli.go`
- `paket/paket.go`
- `docs/cli.md`
- `docs/tutorial.md`
- `docs/arsitektur.md`
- `TODO-v2.md`

## Hasil Test

- `go test ./...`: lulus semua paket, termasuk test CLI migrasi baru.
- `go test ./... -coverprofile=coverage.out`: coverage total **84,4%**.
- `golangci-lint run`: 0 isu.
- `gofmt -s`: file Go baru/berubah sudah terformat.
- `git diff --check`: bersih.

## Bug yang Diperbaiki

- Tidak ada bug yang ditemukan pada fase ini.

## Commit

- `c99b9d1` — `feat(migrasi): tambahkan perintah idn migrasi`
- Laporan fase 17 dibuat terpisah dengan pesan `docs(laporan): laporan fase 17`.

## Kendala atau Pertanyaan

- Tidak ada blocker. Untuk v2.0.0 belum ada transformasi berkas wajib karena sintaks dan schema v1 dipertahankan; `idn migrasi` saat ini memvalidasi kompatibilitas dan siap menjadi pintu transformasi di rilis berikutnya.

## Langkah Berikutnya

- Lanjut ke Fase 18: kompatibilitas/migrasi, pengujian menyeluruh, fuzz, benchmark, dan gate `verify-version`.
