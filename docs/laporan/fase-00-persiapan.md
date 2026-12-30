# Laporan Fase 0: Persiapan

- **Tanggal:** 2026-12-30
- **Status:** Selesai

## Pekerjaan Selesai

- Inisialisasi repositori Git pada direktori proyek.
- Membuat `go.mod` dengan module `github.com/IshikawaUta/IDN-Lang`.
- Membuat struktur direktori `cmd/idn`, `token`, `lexer`, `ast`, `parser`, `object`, `evaluator`, `stdlib`, `examples`, `docs/laporan`, dan `.github/workflows`.
- Membuat `cmd/idn/main.go` minimal.
- Membuat `Makefile` dengan target `build`, `test`, `lint`, `run`, `repl`, dan `clean`.
- Membuat `.gitignore` untuk binary, hasil build, coverage, dan vendor.
- Membuat `.golangci.yml` versi 2 dengan linter ketat.
- Membuat kerangka awal `README.md`.
- Membuat workflow CI `.github/workflows/ci.yml` untuk `go test ./...` dan `golangci-lint run`.
- Tool dipasang di `/tmp/opencode/tools`: Go 1.27.5, golangci-lint v2.16.0, goreleaser v2.20.7.
- Remote `origin` tersedia dan push pertama berhasil ke branch `master`.

## Berkas yang Dibuat atau Diubah

- `go.mod`
- `cmd/idn/main.go`
- `Makefile`
- `.gitignore`
- `.golangci.yml`
- `README.md`
- `.github/workflows/ci.yml`
- `AGENTS.md` (berkas instruksi proyek)

## Hasil Test

- `go test ./...`: lulus (paket `cmd/idn` belum memiliki test).
- `golangci-lint run`: 0 isu.
- CI GitHub Actions run `52706666765`: `completed` / `success`.

## Bug yang Diperbaiki

Tidak ada.

## Commit

- `d941608` - `chore: inisialisasi proyek IDN`

## Kendala atau Pertanyaan

Tidak ada. Lisensi Apache 2.0 akan ditambahkan pada Fase 9.

## Langkah Berikutnya

Fase 1: implementasi token dan lexer IDN beserta test.
