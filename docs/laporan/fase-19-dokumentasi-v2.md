# Laporan Fase 19: Dokumentasi, Contoh, dan Panduan Migrasi v2

- **Tanggal:** 2026-12-31
- **Status:** Selesai

## Pekerjaan Selesai

- Memperbarui `README.md`: fitur `idn migrasi` dan gate versi, bagian persiapan v2.0.0, instalasi (tetap menunjuk rilis stabil v1.1.2 sampai Fase 20), contoh, perintah Makefile, struktur proyek, tautan dokumentasi, dan catatan rilis v2 yang belum diterbitkan.
- Memperbarui dokumentasi:
  - `docs/bahasa.md`: tautan panduan migrasi, v2 default tanpa dual-runtime, keputusan `idn migrasi`.
  - `docs/tutorial.md`: langkah verifikasi pasca-migrasi, rebuild cache, contoh `examples/kompatibel_v2.idn`, tautan panduan migrasi.
  - `docs/arsitektur.md`: gate `make verify-version`, test kompatibilitas/e2e/migrasi, kebijakan kompatibilitas v2, peran CI dan workflow rilis.
  - `docs/cli.md`: idempotensi `idn migrasi`, tautan panduan migrasi.
  - `docs/instalasi.md`: bagian persiapan proyek untuk v2.0.0 dan tautan migrasi tanpa mengubah tautan rilis stabil v1.1.2.
  - `docs/paket.md`: langkah `idn migrasi` sebelum upgrade, penegasan schema v1 dan rebuild cache.
- Membuat `docs/migrasi-v1-ke-v2.md`: breaking change, contoh `idn migrasi --check` dan `idn migrasi`, langkah migrasi manual, batas `--kompatibel-v1` (tidak tersedia), matriks kompatibilitas, daftar versi komponen, kebijakan v2 default tanpa dual-runtime, dan verifikasi.
- Menambahkan contoh `examples/kompatibel_v2.idn`, mendaftarkannya di `examples/README.md`, dan menambahkan test ekspektasi di `examples/examples_test.go`.
- Menambahkan entri `[Unreleased]` di `CHANGELOG.md` beserta tautan perbandingan `v1.1.2...HEAD`.
- Memperbarui `CONTRIBUTING.md`: `make verify-version`, alur rilis v2, kewajiban sinkronisasi versi, guard tag, larangan force push/memindahkan tag, dan pencatatan migrasi.
- Memperbarui `AGENTS.md`: bagian aturan proyek IDN v2 untuk urutan fase, laporan, verifikasi wajib, kebijakan versi/kompatibilitas/migrasi, guard tag, pipeline rilis, gaya bahasa, dan pelaporan.
- Versi aplikasi tetap `1.1.2` sesuai rencana; seluruh dokumen yang diperiksa `verify-version` tetap sinkron sampai bump rilis di Fase 20.

## Berkas yang Dibuat atau Diubah

Dibuat:

- `docs/migrasi-v1-ke-v2.md`
- `examples/kompatibel_v2.idn`
- `docs/laporan/fase-19-dokumentasi-v2.md`

Diubah:

- `README.md`
- `CHANGELOG.md`
- `CONTRIBUTING.md`
- `AGENTS.md`
- `docs/bahasa.md`
- `docs/tutorial.md`
- `docs/arsitektur.md`
- `docs/cli.md`
- `docs/instalasi.md`
- `docs/paket.md`
- `examples/README.md`
- `examples/examples_test.go`
- `TODO-v2.md`

## Hasil Test

- `make verify-version`: lulus (`version`, installer, README, CHANGELOG, CONTRIBUTING, `docs/cli.md`, dan `docs/instalasi.md` sinkron pada versi `1.1.2`).
- `go test ./... -count=1 -coverprofile=coverage.out`: seluruh paket lulus; coverage total **84,4%**.
- `golangci-lint run`: **0 isu**.
- `gofmt -s`: `examples/examples_test.go` terformat.
- `git diff --check`: bersih.
- CI untuk commit `fe9f311`: workflow run `52939152824` selesai dengan status **success** (diverifikasi melalui halaman Actions GitHub; REST API sempat terkena rate limit).

## Bug yang Diperbaiki

- Tidak ada bug kode yang ditemukan. Selama penyusunan dokumentasi, tautan versi rilis stabil sengaja dipertahankan pada v1.1.2 sampai bump resmi Fase 20 agar gate `verify-version` tetap lulus.

## Commit

- `fe9f311` — `docs: dokumentasi dan contoh v2`
- Laporan fase 19 dibuat terpisah dengan pesan `docs(laporan): laporan fase 19`.

## Kendala atau Pertanyaan

- REST API GitHub sempat mencapai rate limit saat verifikasi CI; status run diverifikasi dari halaman Actions (`completed`, `success`). Tidak ada blocker pekerjaan.
- Rilis/tag v2.0.0 belum dibuat; sesuai rencana baru dilakukan pada Fase 20 setelah persetujuan pengguna.

## Langkah Berikutnya

- Lanjut ke Fase 20: verifikasi akhir, bump versi `2.0.0` pada kode/installer/dokumen, tambah guard tag di workflow Release, snapshot GoReleaser 6 target, lalu rilis v2.0.0 hanya setelah persetujuan pengguna.
