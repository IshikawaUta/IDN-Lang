# Laporan Fase 12: Bahasa, Token, Lexer, Parser, dan AST v2

- **Tanggal:** 2026-12-31
- **Status:** Selesai

## Pekerjaan Selesai

- Meninjau `docs/v2/spesifikasi.md`: cakupan v2.0.0 minimal dan tidak merencanakan perubahan sintaks atau semantik bahasa.
- Memverifikasi `token/`, `lexer/`, `parser/`, `ast/`, dan `format/` tidak memerlukan perubahan kode; seluruh perilaku v1.1.2 dipertahankan.
- Menambahkan dokumentasi **Kompatibilitas Versi 2** di `docs/bahasa.md`:
  - sintaks dan semantik berlaku untuk v1.x dan v2.0.0;
  - program dan modul lokal v1.1.x yang kompatibel tetap berjalan tanpa perubahan;
  - breaking change bahasa ditunda sampai keputusan terpisah dan didokumentasikan di `docs/migrasi-v1-ke-v2.md`.
- Menambahkan seed fuzz kompatibilitas v2:
  - `lexer/fuzz_test.go`: kasus teks, komentar, dan versi v2;
  - `parser/fuzz_test.go`: kasus kelas dengan mixin dan metode.
- Memastikan pesan error sintaks dan posisi baris/kolom tetap akurat melalui test yang ada.
- Tidak ada test v1 yang diubah atau ditandai berubah.
- Tidak ada perubahan sintaks yang memerlukan transformasi `idn migrasi` pada v2.0.0; mekanisme migrasi tetap direncanakan di Fase 17.

## Berkas yang Dibuat atau Diubah

Dibuat:

- `docs/laporan/fase-12-bahasa-v2.md`

Diubah:

- `docs/bahasa.md`
- `lexer/fuzz_test.go`
- `parser/fuzz_test.go`
- `TODO-v2.md`

## Hasil Test

- `go test ./...`: lulus semua paket, termasuk corpus seed fuzz lexer/parser.
- `golangci-lint run`: 0 isu.
- `gofmt -s`: file fuzz test sudah terformat.
- Tidak ada perubahan kode produksi, sehingga coverage baseline **84,3%** tetap berlaku.
- `examples/examples_test.go` dan test formatter/parser/lexer tetap lulus tanpa perubahan.

## Bug yang Diperbaiki

- Tidak ada bug yang ditemukan pada fase ini.

## Commit

- `2ff35e1` — `test(language): tambahkan seed fuzz kompatibilitas v2`
- Laporan fase 12 dibuat terpisah dengan pesan `docs(laporan): laporan fase 12`.

## Kendala atau Pertanyaan

- Tidak ada blocker. Tidak ada commit fitur bahasa karena spesifikasi v2.0.0 minimal tidak mengubah sintaks/semantik; perubahan pada fase ini berupa dokumentasi kompatibilitas dan penguatan corpus fuzz.

## Langkah Berikutnya

- Lanjut ke Fase 13: audit dan pastikan object, environment, dan evaluator v2 sesuai spesifikasi minimal; tambahkan test regresi bila diperlukan.
