# Laporan Fase 26: Perubahan Mayor dan Konkurensi (v3.0)

- **Tanggal:** 2027-01-01
- **Status:** Implementasi, verifikasi lokal, dan CI selesai; tag `v3.0.0` menunggu persetujuan pengguna.

## Pekerjaan Selesai

- **26.1 Tipe Bulat:** `object.Bulat` (`int64`), literal bulat/desimal, `tipe` `"bulat"`/`"angka"`, aritmetika campuran (promosi ke `Angka`), `/` selalu `Angka`, `%` hanya `Bulat`, overflow error, `ke_bulat`, indeks hanya `Bulat`, `panjang`/`rentang`/`acak_angka`/`matematika.bulat`/`waktu.sekarang`/status `http`/`cari`/integer JSON memakai `Bulat`.
- **26.2 Konkurensi:** `tugas`, `tunggu(tugas, detik?)`, `batalkan`, `kanal`, `kirim`, `terima`, `tutup`; evaluator/VM `Spawn` dengan state per tugas; CLI/`idn test` mengisi `Config.Spawn`.
- **26.3/26.4/26.5:** `object.Tugas`/`Kanal` dengan mutex; `Environment` mode sinkronisasi lazy, `Peta`/`Modul` mutex; kelas error `KesalahanTimeout`/`KesalahanPembatalan`; timeout dan pembatalan tugas; I/O blocking berjalan di goroutine tugas terpisah.
- **26.6:** `idn migrasi` kini melaporkan `potensi v3:` (operator `%`, `tipe(...) == "angka"`, `ke_angka`, `matematika.bulat`) tanpa mengubah kode; panduan `docs/migrasi-v2-ke-v3.md`; skema manifest/lock v1 dipertahankan.

## Berkas yang Dibuat atau Diubah

- `object/value.go`, `object/numbers.go`, `object/peta.go`, `object/range.go`, `object/environment.go`, `object/function.go`, `object/tugas.go`, `object/error_classes.go`, `ast/ast.go`, `parser/parser.go`
- `evaluator/evaluator.go`, `evaluator/extensions.go`, `evaluator/type_features.go`, `evaluator/concurrency.go`, `evaluator/evaluator_test.go`
- `vm/compiler.go`, `vm/vm.go`, `vm/type_features.go`, `vm/concurrency.go`, `vm/vm_test.go`
- `stdlib/config.go`, `stdlib/global.go`, `stdlib/modules.go`, `stdlib/json_module.go`, `stdlib/http_module.go`, `stdlib/kripto_module.go`, `stdlib/stdlib_test.go`
- `cmd/idn/cli.go`, `cmd/idn/vm.go`, `cmd/idn/test.go`, `cmd/idn/cek.go`, `cmd/idn/numbers_concurrency_test.go`
- `examples/json_sederhana.idn`, `examples/testdata/golden/json_sederhana.idn.json`
- `version/version.go`, `installer/idn.iss`, `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `docs/cli.md`, `docs/instalasi.md`, `docs/bahasa.md`, `docs/arsitektur.md`, `docs/migrasi-v2-ke-v3.md`, `docs/proposal/perubahan-mayor-dan-konkurensi.md`, `TODO-v3.md`

## Hasil Test

- `make verify-version`: lulus untuk `version.Version` = `3.0.0`.
- `go test ./... -count=1`: seluruh paket lulus setelah penyesuaian test v2 ke semantik v3.
- `go test -race ./object ./evaluator ./vm ./stdlib ./cmd/idn -count=1`: lulus (termasuk test tugas/kanal).
- `golangci-lint run`: 0 isu.
- `git diff --check`: lulus.
- Fuzz diferensial 5 menit: **PASS**, 1.389.961 eksekusi, 89 interesting baru.
- Coverage: **80,9%**; test `idn migrasi` v3 dan `object`/`ast`/konkurensi ditambahkan.
- CI GitHub Actions run `53139302572` pada `master` `0d745f4`: **sukses seluruh 7 job** — Test (ubuntu/macos/windows), Race, Lint, Govulncheck, Benchmark.
- Tag `v3.0.0` menunggu persetujuan.

## Commit

- `69f8079` — `feat(lang): tipe bulat dan konkurensi v3.0.0`

## Kendala atau Pertanyaan

- Tag `v3.0.0` belum dibuat; tag menunggu persetujuan pengguna.

## Langkah Berikutnya

1. Verifikasi CI GitHub Actions dan benchmark gate.
2. Setelah semua lulus dan disetujui pengguna, buat tag `v3.0.0`; jangan mulai Fase 27 tanpa persetujuan.
