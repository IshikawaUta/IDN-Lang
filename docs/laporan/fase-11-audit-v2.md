# Laporan Fase 11: Audit Baseline dan Spesifikasi v2

- **Tanggal:** 2026-12-31
- **Status:** Selesai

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
- Keputusan desain v2 dikonfirmasi pengguna dan dicatat di `docs/v2/spesifikasi.md`:
  - Cakupan minimal dengan breaking change terbatas; tidak ada perubahan sintaks/semantik bahasa yang direncanakan.
  - Skema `idn.toml`/`idn.lock` v1 dipertahankan.
  - Tanpa `--kompatibel-v1`/dual-runtime; migrasi lewat `idn migrasi [--check]`.
  - API Go internal/ekspor bebas berubah.
  - Branding dan pipeline rilis (GoReleaser, Inno Setup 6.7.1, 6 target) dipertahankan.
- Spesifikasi v2 lengkap mencakup ruang lingkup, matriks kompatibilitas, hal di luar ruang lingkup, dan kriteria rilis.

## Berkas yang Dibuat atau Diubah

Dibuat:

- `TODO-v2.md`
- `docs/v2/spesifikasi.md`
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
- `2c5b593` — `docs(laporan): laporan fase 11`
- `bb0c049` — `docs(v2): spesifikasi upgrade v2`
- Laporan fase 11 diperbarui terpisah dengan pesan `docs(laporan): perbarui laporan fase 11`.

## Kendala atau Pertanyaan

- Tidak ada blocker tersisa. Pertanyaan desain awal sudah dijawab pengguna dan dicatat di `docs/v2/spesifikasi.md`.
- Catatan: `TODO-v2.md` tetap menjadi daftar kerja utama; jika kebutuhan fitur berubah, perbarui spesifikasi sebelum mengubah fase terkait.

## Langkah Berikutnya

- Lanjut ke Fase 12: memastikan perubahan bahasa v2 sesuai spesifikasi minimal (tidak ada perubahan sintaks/semantik terencana), menambah/menyesuaikan test yang diperlukan, dan membuat laporan Fase 12.
