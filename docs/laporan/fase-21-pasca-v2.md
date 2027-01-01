# Laporan Fase 21: Pasca-v2

- **Tanggal:** 2026-01-01
- **Status:** Selesai — implementasi, rilis v2.1.0, dan verifikasi aset selesai

## Pekerjaan Selesai

- **21.1 Kompatibilitas:** tidak ada flag `--kompatibel-v1` maupun fallback terbatas di kode; `idn migrasi` tetap tersedia. Menambahkan regression test yang memastikan `idn migrasi --kompatibel-v1` ditolak dengan `opsi tidak dikenal`.
- **21.2 Optimasi VM:**
  - `Environment` diubah dari dua map (`values`, `constants`) menjadi slice `bindings` berurutan dengan indeks nama lazy (`envIndexThreshold = 16`), sehingga scope kecil tidak mengalokasikan map.
  - `NewEnclosedEnvironmentWithCapacity` dipakai evaluator dan VM untuk frame pemanggilan fungsi dengan kapasitas `len(params)+2`.
  - `popValues` pada VM mengembalikan view slice stack tanpa alokasi; `opArray` menyalin nilai sebelum membuat `Daftar` untuk mencegah aliasing.
  - Menambahkan test environment untuk scope besar, shadowing, konstanta, assignment, `Names`, dan `Snapshot`.
- **21.3 LSP:**
  - `textDocumentSync` naik ke `2` (inkremental); `textDocument/didChange` menerapkan rentang UTF-16 dan penggantian teks penuh.
  - Menambahkan `textDocument/documentSymbol` untuk fungsi, kelas (dengan metode anak), variabel, dan konstanta tingkat atas; kapabilitas `documentSymbolProvider: true`.
  - Menambahkan test offset UTF-16, sinkronisasi inkremental, document symbol, dan parameter tidak valid.
- **21.4 Dokumentasi rilis patch:** menambahkan `docs/rilis-patch.md` berisi kriteria rilis, bump versi, verifikasi wajib, commit rilis, guard tag, publikasi, verifikasi aset, dan rollback; menautkannya dari `README.md` dan `CONTRIBUTING.md`.
- **21.5 Rilis v2.1.0:** menaikkan `version.Version` dan `AppVersion` installer ke `2.1.0`; menyinkronkan README, CHANGELOG, CONTRIBUTING, `docs/cli.md`, `docs/instalasi.md`, `docs/arsitektur.md`, `docs/bahasa.md`, `docs/paket.md`, `docs/tutorial.md`, `docs/migrasi-v1-ke-v2.md`, `AGENTS.md`, dan `TODO-v2.md`; membuat serta mendorong tag anotasi `v2.1.0` pada commit rilis `8d323d6` setelah persetujuan pengguna.
- Workflow Release v2.1.0 (run `53081058701`) sukses pada job `guard`, `release`, dan `installer`; release GitHub: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.1.0`.
- Verifikasi aset: 8 aset (6 arsip target, `idn_2.1.0_windows_amd64_setup.exe`, `checksums.txt`) diunduh; seluruh checksum cocok; installer dikenali sebagai PE32 executable; binary Linux `idn version` → `IDN v2.1.0`, `idn eval "6 * 7"` → `42`, LSP `serverInfo.version` → `"2.1.0"`.
- Dokumentasi teknis diperbarui untuk `Environment`, optimasi VM, sinkronisasi LSP, dan document symbol.

## Berkas yang Dibuat atau Diubah

- `object/environment.go`, `object/object_test.go`
- `vm/vm.go`, `evaluator/evaluator.go`
- `lsp/lsp.go`, `lsp/lsp_test.go`
- `cmd/idn/migrasi_test.go`
- `docs/rilis-patch.md` (baru)
- `version/version.go`, `installer/idn.iss`
- `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `AGENTS.md`, `TODO-v2.md`
- `docs/cli.md`, `docs/arsitektur.md`, `docs/instalasi.md`, `docs/bahasa.md`, `docs/paket.md`, `docs/tutorial.md`, `docs/migrasi-v1-ke-v2.md`
- `docs/laporan/fase-21-pasca-v2.md`, `docs/laporan/laporan-akhir.md`

## Hasil Test

- `make verify-version`: lulus untuk `version.Version` = `2.1.0`.
- `go test ./... -count=1`: seluruh paket lulus.
- `go test ./... -cover -coverprofile=coverage.out`: lulus; coverage total **84,7%**.
- `golangci-lint run`: **0 isu**.
- `git diff --check`: lulus.
- Fuzz lexer 30 detik: lulus, 644.436 eksekusi, 35 interesting baru (`go test ./lexer -fuzz=FuzzLexer -fuzztime=30s`).
- Fuzz parser 30 detik: lulus, 442.844 eksekusi, 50 interesting baru (`go test ./parser -fuzz=FuzzParser -fuzztime=30s`).
- Benchmark Fibonacci (3 run, final):
  - VM: 23,1–26,5 ms/op, 5.487.411–5.487.435 B/op, 74.546 allocs/op (baseline v2.0.0: sekitar 30,2–35,6 ms/op, 9.328.468 B/op, 128.663 allocs/op).
  - Evaluator: 22,7–23,9 ms/op, 3.572.005–3.572.017 B/op, 115.000 allocs/op (baseline: sekitar 30,3–33,9 ms/op, 7.198.190 B/op, 155.590 allocs/op).
- `goreleaser check`: valid.
- `goreleaser release --snapshot --clean`: sukses, 6 arsip `idn_2.1.0-next_*` dan `checksums.txt`; binary snapshot melaporkan `IDN v2.1.0` dan `eval "6 * 7"` menghasilkan `42`.
- CI/push:
  - `master` commit `766e361` (laporan fase 21): CI run `53080678728` sukses.
  - tag `v2.1.0` commit `8d323d6`: CI run `53081058681` sukses.
- Tag `v2.1.0`: annotated, mendorong ke commit `8d323d6`; tag tidak dipindahkan setelah publikasi.
- Workflow Release `v2.1.0`: run `53081058701`, sukses pada job `guard`, `release`, dan `installer`.

## Bug yang Diperbaiki

- Menghindari aliasing slice stack saat membuat `Daftar` di VM setelah `popValues` diubah menjadi view slice.
- Menyelesaikan `gocritic`/`misspell` dari lint untuk helper document symbol.
- Test offset UTF-16 LSP awalnya mengharapkan offset salah untuk `c` setelah emoji; ekspektasi dikoreksi ke offset byte 8.

## Commit

- `5b15dd4` — `perf(vm): optimasi environment dan stack VM`
- `a8ff614` — `feat(lsp): tambah sinkronisasi inkremental dan document symbol`
- `c72b14b` — `test(cli): pastikan flag kompatibel-v1 ditolak`
- `8d323d6` — `chore(release): v2.1.0` (ditandai tag anotasi `v2.1.0`)
- `766e361` — `docs(laporan): laporan fase 21`
- Pembaruan laporan final rilis dibuat sebagai commit laporan terpisah tanpa memindahkan tag.

## Kendala atau Pertanyaan

- Filesystem workspace `/media/ishikawauta/.../IDN` mengalami I/O error perangkat USB saat sesi sehingga ter-mount read-only; pekerjaan dan push dilakukan dari mirror `/tmp/opencode/idn-backup` yang berisi riwayat git dan perubahan yang sama. Perlu pemulihan mount/disk workspace agar salinan lokal utama sinkron.
- Tidak ada blocker rilis yang tersisa; tag `v2.1.0` sudah diterbitkan dan diverifikasi tanpa memindahkan tag.

## Langkah Berikutnya

1. Pulihkan mount/disk workspace lokal agar salinan kerja sinkron dengan `origin/master`.
2. Lanjutkan Fase 10/22 atau pengembangan berikutnya hanya jika diminta pengguna.
