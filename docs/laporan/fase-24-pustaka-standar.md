# Laporan Fase 24: Pustaka Standar (v2.4)

- **Tanggal:** 2027-01-01
- **Status:** Selesai — implementasi, verifikasi lokal, CI, dan rilis `v2.4.0` terverifikasi.

## Pekerjaan Selesai

- **24.1 Model izin:** menambahkan `stdlib.Permissions` (`Berkas`, `Jaringan`, `Lingkungan`, `Keluar`) pada `stdlib.Config`; `nil` berarti semua diizinkan agar program lama tetap berjalan. Pelanggaran menghasilkan error runtime `akses <jenis> tidak diizinkan oleh kebijakan izin`.
- **24.2 `json`:** `urai`/`susun` dengan urutan kunci `Peta` dipertahankan, validasi JSON, penolakan siklus dan nilai tak terdukung.
- **24.3 `sistem`:** `argumen`, `lingkungan`, `atur_lingkungan`, dan `keluar`; `keluar` memakai `object.ExitError`/`RuntimeError.IsExit`, tidak dapat ditangkap `coba`/`tangkap`, dan diteruskan CLI sebagai exit code. `run`/`vm` menerima argumen program setelah path berkas.
- **24.4 `path` dan `berkas`:** modul `path` (`gabung`, `nama`, `direktori`, `ekstensi`, `absolut`); `berkas` ditambah `tambah`, `hapus`, `baris`, `direktori`, semuanya tunduk izin berkas.
- **24.5 `regex`:** `cocok`, `cari`, `ganti`, `pisah` memakai `regexp` Go.
- **24.6 `http`:** `get`, `post` dengan timeout default 10 detik, serta `server` sederhana yang memanggil handler IDN melalui `Config.Call`; tunduk izin jaringan.
- **24.7 `uji` dan `idn test`:** asersi `sama`, `tidak_sama`, `benar`, `salah`, `gagal`; perintah `idn test [path...]` memindai `*_uji.idn`, menjalankan fungsi `uji_*`, melaporkan `Lulus`/`Gagal`, dan exit code 1 bila gagal.
- **24.8 `kripto`:** `sha256`, `sha512`, `acak`, `acak_angka` memakai `crypto/sha256`, `crypto/sha512`, dan `crypto/rand`.
- Formatter/LSP: dokumentasi modul/fungsi baru dan completion modul; akses field setelah `.` menerima keyword sebagai nama field agar `uji.benar`/`uji.salah` dapat dipanggil.
- Contoh `examples/pustaka_standar.idn` beserta golden konformansi, dokumentasi, `CHANGELOG.md`, versi `2.4.0`, dan `TODO-v3.md` diperbarui.

## Berkas yang Dibuat atau Diubah

- `stdlib/config.go`, `stdlib/modules.go`, `stdlib/global.go`, `stdlib/refleksi.go`, `stdlib/http_module.go`, `stdlib/json_module.go`, `stdlib/kripto_module.go`, `stdlib/path_module.go`, `stdlib/regex_module.go`, `stdlib/sistem_module.go`, `stdlib/uji_module.go`, `stdlib/standard_modules_test.go`
- `object/exit.go`, `evaluator/error.go`, `evaluator/evaluator.go`, `vm/vm.go`, `parser/parser.go`, `parser/extensions.go`
- `cmd/idn/cli.go`, `cmd/idn/vm.go`, `cmd/idn/debug.go`, `cmd/idn/repl.go`, `cmd/idn/test.go`, `cmd/idn/test_command_test.go`
- `examples/pustaka_standar.idn`, `examples/testdata/golden/pustaka_standar.idn.json`, `examples/README.md`, `examples/examples_test.go`
- `lsp/lsp.go`, `vm/differential_fuzz_test.go`
- `version/version.go`, `installer/idn.iss`
- `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `docs/bahasa.md`, `docs/cli.md`, `docs/instalasi.md`, `docs/arsitektur.md`, `docs/tutorial.md`, `docs/proposal/pustaka-standar.md`, `TODO-v3.md`, `AGENTS.md`
- `docs/laporan/fase-24-pustaka-standar.md`, `docs/laporan/laporan-akhir.md`

## Hasil Test

- `make verify-version`: lulus untuk `version.Version` = `2.4.0`.
- `go test ./... -count=1`: seluruh paket lulus (termasuk test modul baru, izin, `idn test`, argumen program, exit code evaluator/VM, dan golden contoh).
- `go test -race ./... -count=1`: seluruh paket lulus tanpa data race.
- `golangci-lint run`: **0 isu**.
- `git diff --check`: lulus.
- Coverage: **81,5%** (`go test ./... -coverprofile=/tmp/opencode/coverage24.out`).
- Fuzz diferensial 5 menit (`go test ./vm -run '^$' -fuzz=FuzzDifferential -fuzztime=5m`): **PASS**, 1.376.344 eksekusi, 40 interesting baru, tanpa perbedaan/panic/hang. Konfigurasi fuzz menolak semua izin berkas/jaringan/lingkungan/keluar.
- CI GitHub Actions run `53117591273` pada `master` `26a0b50`: **sukses seluruh 7 job** — Test (ubuntu/macos/windows), Race, Lint, Govulncheck, dan Benchmark.
- Rilis `v2.4.0`: workflow Release run `53118919409` sukses pada job `guard`, `release`, dan `installer`; CI tag run `53118919254` sukses. GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.4.0`. 8 aset tersedia (6 arsip target, `idn_2.4.0_windows_amd64_setup.exe`, `checksums.txt`); seluruh checksum diverifikasi cocok; binary Linux amd64 `idn version` -> `IDN v2.4.0` dan `idn eval "6 * 7"` -> `42`.

## Bug yang Diperbaiki

- `uji.benar` dan `uji.salah` tidak dapat diparse karena `benar`/`salah` adalah keyword token; parser kini menerima keyword sebagai nama field setelah `.`.
- `sistem.keluar` dari dalam blok `tangkap`/`akhirnya` tetap menghentikan program tanpa tertangkap dan tanpa menjalankan blok `akhirnya` (evaluator dan VM).
- Test `uji` memakai `asersi gagal` dan `runtimeErrorForConfig` untuk memeriksa penolakan izin.

## Commit

- `ffb08af` — `feat(stdlib): tambahkan modul standar dan perintah uji` (commit awal modul/izin/CLI)
- `c6c4b69` — `feat(stdlib): lengkapi pustaka standar v2.4.0` (test, contoh, dokumentasi, versi, TODO)
- `26a0b50` — `docs(laporan): laporan fase 24` (di-push ke `master`; CI run `53117591273` sukses)
- `148756b` — `docs(laporan): perbarui verifikasi CI fase 24`
- Tag anotasi `v2.4.0` dibuat pada `c6c4b69` setelah persetujuan pengguna; tidak dipindahkan.

## Kendala atau Pertanyaan

- Tidak ada blocker. Tag `v2.4.0` tidak dipindahkan setelah diterbitkan.

## Langkah Berikutnya

1. Lanjutkan ke Fase 25 hanya setelah persetujuan pengguna.
2. Jangan memindahkan tag `v2.4.0` atau force push riwayat yang sudah terbit.
