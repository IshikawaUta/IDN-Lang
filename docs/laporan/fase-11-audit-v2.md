# Laporan Fase 11: Audit Baseline dan Spesifikasi v2

- **Tanggal:** 2026-12-31
- **Status:** Sebagian

## Pekerjaan Selesai

- Baseline rilis **v1.1.2** dibekukan sebagai acuan:
  - Tag anotasi `v1.1.2` menunjuk commit `abc04a3`.
  - Branch `release-v1.1.2` tersedia di commit yang sama.
  - Release GitHub `v1.1.2` sudah terverifikasi sebelumnya (workflow run `52923840865`, job `release` dan `installer` sukses).
- Baseline v1.1.2 dijalankan ulang:
  - `go test ./...`: lulus semua paket.
  - Coverage total: **84,3%**.
  - `golangci-lint run`: 0 isu.
  - `goreleaser check`: konfigurasi valid.
  - `goreleaser release --snapshot --clean`: sukses, 6 target terbangun dengan versi snapshot `1.1.3-next`.
  - Benchmark `BenchmarkFibonacci`: sekitar **51,6 ms/op** (`51.558.893 ns/op`), `7.198.274 B/op`, `155.590 allocs/op`.
- Inventaris referensi versi selesai:
  - **Versi aplikasi saat ini (`1.1.2`)**: `version/version.go`, default `installer/idn.iss`, `CHANGELOG.md`, `README.md`, `CONTRIBUTING.md`, `docs/cli.md`, `docs/instalasi.md`, dan tautan aset rilis.
  - **Referensi dinamis** (tidak perlu diubah manual saat bump): `cmd/idn/cli.go`, `lsp/lsp.go`, test CLI/e2e/LSP yang memakai `version.Version`, `.goreleaser.yml`, dan workflow Release yang mengambil versi dari tag.
  - **Referensi historis** (tetap dipertahankan): bagian rilis lama di `README.md`, entri lama di `CHANGELOG.md`, laporan fase/akhir lama, `AGENTS.md` (instruksi Fase 9 v1.0.0), dan branch rilis lama.
  - **Bukan versi aplikasi IDN**: versi paket pada `examples/paket/`, `docs/paket.md`, `docs/tutorial.md`, fixture test `paket/`, default manifest paket `1.0.0` di `paket/paket.go`, tautan Keep a Changelog `1.1.0`, serta versi tool (Go, golangci-lint, GoReleaser, Inno Setup).
- Pemisahan referensi versi rilis dari versi fixture/paket dicatat di laporan ini dan `TODO-v2.md`.
- Rencana `TODO-v2.md` ditambahkan dan dikunci kebijakan kompatibilitasnya:
  - v2 default; migrasi lewat `idn migrasi [--check]`; tanpa dual-runtime permanen.
  - `--kompatibel-v1` hanya fallback terbatas bila disepakati.
  - Manifest/lock v1 dibaca dan dimigrasi; cache `.idn/paket/` boleh dibangun ulang.
  - Format bytecode/VM internal tidak dijamin kompatibel antarversi.
  - Versi turunan wajib sinkron dan diverifikasi gate `verify-version`.

## Berkas yang Dibuat atau Diubah

Dibuat:

- `TODO-v2.md`
- `docs/laporan/fase-11-audit-v2.md`

Diubah:

- `LICENSE` (placeholder `[yyyy] [name of copyright owner]` diganti `Copyright 2026 IshikawaUta`).

## Hasil Test

- `go test ./... -coverprofile=coverage.out`: lulus semua paket, coverage total **84,3%**.
  - `ast` 100,0%, `cmd/idn` 83,4%, `evaluator` 81,9%, `format` 79,4%, `lexer` 98,7%, `lsp` 84,2%, `object` 93,7%, `paket` 80,8%, `parser` 89,0%, `stdlib` 84,2%, `token` 100,0%, `vm` 80,3%.
- `golangci-lint run`: 0 isu.
- `goreleaser check`: valid.
- `goreleaser release --snapshot --clean`: sukses untuk 6 target (`1.1.3-next`).
- Bench baseline: `BenchmarkFibonacci` sekitar 51,6 ms/op.
- Verifikasi tautan Markdown lokal: tidak ada tautan rusak.
- Release v1.1.2 tetap utuh: tag tidak dipindahkan, aset dan checksum sebelumnya sudah terverifikasi.

## Bug yang Diperbaiki

- Placeholder hak cipta pada `LICENSE` belum diisi; diperbaiki menjadi `Copyright 2026 IshikawaUta`.

## Commit

- `daf7247` — `chore(license): perbarui pemegang hak cipta`
- `9cfb0d1` — `docs(v2): tambah rencana upgrade v2`
- Commit laporan fase 11 dibuat terpisah dengan pesan `docs(laporan): laporan fase 11`.

## Kendala atau Pertanyaan

Fase 11 belum selesai penuh karena keputusan desain berikut harus dijawab pengguna sebelum 11.5–11.12 dikerjakan:

1. Fitur atau perubahan breaking apa yang wajib ada di v2?
2. Perubahan apa yang diperlukan pada skema `idn.toml`/`idn.lock` v2? (migrasi v1 ke v2 wajib tersedia)
3. Apakah ada fitur v1 yang benar-benar membutuhkan `--kompatibel-v1`, atau cukup lewat `idn migrasi`? Default: tanpa dual-runtime.
4. Apakah API Go internal/ekspor boleh berubah tanpa menjaga kompatibilitas?
5. Apakah ikon, nama aplikasi, dan perilaku installer Windows berubah?
6. Apakah rilis v2 tetap memakai GoReleaser, Inno Setup 6.7.1, dan target Linux/macOS/Windows amd64+arm64?

## Langkah Berikutnya

- Setelah pertanyaan di atas dijawab, selesaikan 11.5–11.12: kunci daftar breaking change/fitur, tulis spesifikasi v2, dan commit `docs(v2): spesifikasi upgrade v2`.
- Lanjut ke Fase 12 sesuai `TODO-v2.md`.
