# Laporan Akhir Proyek IDN

- **Tanggal:** 2026-12-31
- **Status:** Selesai untuk Fase 0–10, termasuk rilis v1.1.0.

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

## Hasil Terakhir

- `go test ./...`: lulus semua paket.
- `golangci-lint run`: 0 isu.
- Coverage total: **84,3%** setelah penambahan paket Phase 10 (target minimal 80%).
- Fuzz lexer 30 detik: lulus (Fase 8).
- Fuzz parser 30 detik: lulus (Fase 8).
- Benchmark `BenchmarkFibonacci`: sekitar 106,3 ms/op pada mesin uji (Fase 8).
- CI `master` untuk Phase 10: `76a614f` (run `52886811138`), `ba3c2de` (run `52886966721`), dan `f2bdf38` (run `52887747327` dan `52887756902`) semuanya sukses.
- GoReleaser snapshot: sukses untuk 6 target (Fase 9), dan sukses lagi untuk snapshot Phase 10.
- GoReleaser check: konfigurasi valid.
- Workflow Release `v1.1.0`: run `52887756905`, sukses.

## Status Rilis

### v1.1.0

- Tag: `v1.1.0`, annotated, menunjuk commit `f2bdf38`.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.1.0`.
- Workflow Release sukses: run `52887756905`.
- Aset tersedia:
  - Linux amd64/arm64
  - macOS amd64/arm64
  - Windows amd64/arm64
  - `checksums.txt`
- Semua checksum aset diunduh dan diverifikasi; hasil cocok.
- Binary Linux amd64 dari Release dijalankan: `idn version` -> `IDN v1.1.0`; `idn eval "6 * 7"` -> `42`.
- Tag tidak dipindahkan setelah publikasi.

### v1.0.0

- Tag: `v1.0.0`, annotated, menunjuk commit `8dc8ebe`.
- GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.0.0`.
- Workflow Release sukses: run `52826408508`.
- Aset tersedia:
  - Linux amd64/arm64
  - macOS amd64/arm64
  - Windows amd64/arm64
  - `checksums.txt`
- Semua checksum aset diunduh dan diverifikasi; hasil cocok.
- Binary Linux amd64 dari Release dijalankan: `idn version` -> `IDN v1.0.0`; `idn eval "6 * 7"` -> `42`.
- Tag tidak dipindahkan setelah publikasi.

## Masalah yang Belum Selesai

- Branch recovery `release-v1.0.0` masih tersedia sebagai jejak diagnosis; workflow pada `master` sudah dirapikan menjadi trigger tag saja.
- GitHub Actions memberi warning deprecation Node.js 20 untuk action yang dipakai (`checkout@v4`, `setup-go@v5`, `upload-artifact@v4`); tidak mengganggu fungsi workflow.
- `setup-go` memberi warning cache karena repository tidak memiliki `go.sum`; proyek tidak memiliki dependensi eksternal.
- Tidak ada blocker rilis yang belum selesai.

## Catatan Teknis

- Tool Go dan golangci-lint dipulihkan ke `/tmp/opencode/tools` setelah lingkungan sementara dibersihkan; versi tetap Go 1.27.5 dan golangci-lint v2.16.0.
- GoReleaser v2.20.7 diunduh sementara ke `/tmp/opencode/tools/goreleaser` untuk verifikasi lokal; tidak ditambahkan ke repository.
- Tidak ada force push, perubahan riwayat, atau pemindahan tag.
- Semua artefak build lokal berada di direktori yang diabaikan Git; setelah commit laporan Phase 10, working tree proyek bersih.
