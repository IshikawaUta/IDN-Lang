# Laporan Fase 18: Pengujian Menyeluruh v2

- **Tanggal:** 2026-12-31
- **Status:** Selesai

## Pekerjaan Selesai

- Menambahkan fixture v1 di `cmd/idn/testdata/v1/` untuk program, modul lokal, manifest, lock, dan paket path.
- Menambahkan `cmd/idn/kompatibilitas_test.go`:
  - menjalankan program dan modul v1 tanpa perubahan;
  - memverifikasi `idn migrasi --check` dan `idn migrasi` melaporkan 8 berkas kompatibel, tidak mengubah fixture, dan idempoten;
  - menjalankan `paket pasang`, program paket, rebuild cache `.idn`, dan memastikan lock serta program tetap valid;
  - memastikan cache `.idn` dilewati migrasi;
  - memverifikasi fixture invalid gagal dengan error sintaks yang jelas tanpa mengubah berkas.
- Melengkapi test end-to-end binary di `cmd/idn/e2e_test.go` untuk:
  - `run`, `eval`, `repl`, `vm`, `fmt`, `debug`, `lsp`, `paket`, `migrasi`, dan `version`;
  - error berkas hilang, sintaks, runtime, impor melingkar, error paket, dan input EOF.
- Menambahkan `version/version_test.go` dengan `TestVersionConsistency` untuk memeriksa keselarasan `version.Version` dengan installer, README, CHANGELOG, CONTRIBUTING, dokumentasi CLI, dan dokumentasi instalasi.
- Menambahkan target Makefile `verify-version` dan langkah CI `make verify-version`.
- Menjalankan fuzz lexer/parser 30 detik masing-masing.
- Menjalankan benchmark evaluator dan VM serta membandingkannya dengan baseline v1.1.2.

## Berkas yang Dibuat atau Diubah

Dibuat:

- `cmd/idn/kompatibilitas_test.go`
- `cmd/idn/testdata/v1/program.idn`
- `cmd/idn/testdata/v1/modul/bantu.idn`
- `cmd/idn/testdata/v1/modul/main.idn`
- `cmd/idn/testdata/v1/paket/idn.toml`
- `cmd/idn/testdata/v1/paket/idn.lock`
- `cmd/idn/testdata/v1/paket/main.idn`
- `cmd/idn/testdata/v1/paket/deps/bantu/idn.toml`
- `cmd/idn/testdata/v1/paket/deps/bantu/index.idn`
- `version/version_test.go`
- `docs/laporan/fase-18-pengujian-v2.md`

Diubah:

- `cmd/idn/e2e_test.go`
- `Makefile`
- `.github/workflows/ci.yml`
- `TODO-v2.md`

## Hasil Test

- `go test ./... -count=1 -coverprofile=coverage.out`: seluruh paket lulus; coverage total **84,4%** (minimal 80% tercapai).
- `make verify-version`: lulus (`version` sinkron dengan seluruh dokumen dan konfigurasi kunci).
- `golangci-lint run`: **0 isu**.
- `gofmt -s`: file Go baru/berubah sudah terformat.
- `git diff --check`: bersih.
- Fuzz:
  - `go test ./lexer -fuzz=FuzzLexer -fuzztime=30s -count=1`: **PASS**, 291.895 eksekusi, 29 interesting baru.
  - `go test ./parser -fuzz=FuzzParser -fuzztime=30s -count=1`: **PASS**, 237.786 eksekusi, 84 interesting baru.
- Benchmark (`go test ./evaluator ./vm -run '^$' -bench . -benchmem -count=3`):
  - Evaluator `BenchmarkFibonacci`: median sekitar **24,5 ms/op**, `7.198.145 B/op`, `155.590 allocs/op`.
    - Baseline v1.1.2: sekitar 51,6 ms/op, `7.198.274 B/op`, `155.590 allocs/op`.
  - VM `BenchmarkVMFibonacci`: median sekitar **26,3 ms/op**, `9.328.459 B/op`, `128.663 allocs/op`.
    - Baseline Fase 14: sekitar 53,4 ms/op, `9.328.529 B/op`, `128.663 allocs/op`.
  - Alokasi tidak berubah/regresi; selisih waktu lebih cepat pada mesin uji saat ini dan bukan akibat perubahan kode produksi.

## Matriks Kompatibilitas

| Area | Hasil |
|---|---|
| Program `.idn` v1 | Lulus tanpa perubahan |
| Modul lokal v1 | Lulus tanpa perubahan |
| Manifest `idn.toml` v1 | Lulus parse dan `paket pasang` tanpa perubahan schema |
| Lock `idn.lock` v1 | Lulus parse; lock stabil setelah rebuild cache |
| Cache `.idn/paket/` | Dapat dihapus dan dibangun ulang; dilewati migrasi |
| Fixture breaking v1 | Tidak ada; v2.0.0 mempertahankan sintaks dan schema v1 |

## Bug yang Diperbaiki

- Memperbaiki kutip `$` pada resep Makefile `verify-version` agar regex `^TestVersionConsistency$` diteruskan dengan benar ke `go test`.

## Commit

- `b972810` — `test: pengujian menyeluruh v2`
- Laporan fase 18 dibuat terpisah dengan pesan `docs(laporan): laporan fase 18`.

## Kendala atau Pertanyaan

- Tidak ada blocker. Flag `--kompatibel-v1` tidak diimplementasikan sesuai keputusan spesifikasi, sehingga tidak ada test flag tersebut.

## Langkah Berikutnya

- Lanjut ke Fase 19: pembaruan README, dokumentasi, panduan migrasi v1 ke v2, contoh, CHANGELOG `[Unreleased]`, CONTRIBUTING, dan AGENTS.
