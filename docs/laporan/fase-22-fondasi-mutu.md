# Laporan Fase 22: Fondasi Mutu (v2.2.0)

- **Tanggal:** 2027-01-01
- **Status:** Selesai — implementasi, verifikasi lokal, CI, dan rilis `v2.2.0` terverifikasi.

## Pekerjaan Selesai

- **22.1 Test konformansi:** `examples/examples_test.go` menjalankan seluruh contoh `.idn`, program multi-berkas, paket, serta kasus error (sintaks, runtime, `lempar` tak tertangkap, impor melingkar, batas rekursi) pada evaluator dan VM. Input, waktu, dan angka acak dikendalikan deterministik; output, pesan error, posisi, jejak pemanggilan, dan exit code disimpan sebagai golden JSON di `examples/testdata/golden/`. `TestExampleCoverage` menggagalkan test jika ada contoh baru tanpa golden.
- **22.2 Fuzz diferensial:** `vm/differential_fuzz_test.go` membandingkan evaluator dan VM untuk program yang sama, menonaktifkan akses berkas dan `tidur`, memakai sumber acak/waktu deterministik, serta membatasi langkah eksekusi (`SetMaxSteps`). Perbedaan yang ditemukan disimpan sebagai seed regresi, termasuk `vm/testdata/fuzz/FuzzDifferential/9ca0f5ee03ee554e`.
- **22.3 Pemeriksaan CI:** `.github/workflows/ci.yml` menjalankan `go test -race ./...` dan `govulncheck ./...` dengan versi terkunci `golang.org/x/vuln/cmd/govulncheck@v1.11.0`.
- **22.4 Lintas sistem operasi:** matriks CI menjalankan test di Linux, macOS, dan Windows; `.gitattributes` menormalkan LF dengan CRLF untuk skrip Windows. Path golden dinormalisasi dan binary e2e memakai ekstensi `.exe` di Windows.
- **22.5 Baseline benchmark:** menambahkan benchmark pemanggilan fungsi, perulangan, daftar, peta, teks, dan metode untuk evaluator dan VM. Job CI membandingkan commit dasar dan commit baru dengan `benchstat` minimal 5 sampel lalu menjalankan `scripts/bench-gate.sh`; gate gagal jika median waktu atau alokasi memburuk lebih dari 20%.
- **22.6 Penutupan:** memperbaiki perbedaan evaluator dan VM, memperbarui `CHANGELOG.md`, dokumentasi, versi aplikasi/installer/dokumen menjadi `2.2.0`, serta membuat laporan ini. Setelah persetujuan pengguna, tag anotasi `v2.2.0` dibuat dan didorong pada commit `32873ca`.

## Berkas yang Dibuat atau Diubah

- `.github/workflows/ci.yml`, `.gitattributes`, `scripts/bench-gate.sh` (baru)
- `examples/examples_test.go`, `examples/testdata/kasus/`, `examples/testdata/golden/`
- `vm/differential_fuzz_test.go`, `vm/testdata/fuzz/FuzzDifferential/9ca0f5ee03ee554e` (baru)
- `evaluator/evaluator.go`, `evaluator/evaluator_test.go`, `evaluator/benchmark_test.go`
- `vm/vm.go`, `vm/compiler.go`, `vm/vm_test.go`, `vm/benchmark_test.go`
- `cmd/idn/e2e_test.go`
- `version/version.go`, `installer/idn.iss`
- `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `docs/cli.md`, `docs/instalasi.md`, `docs/arsitektur.md`
- `docs/laporan/fase-22-fondasi-mutu.md`, `docs/laporan/laporan-akhir.md`

## Hasil Test

- `make verify-version`: lulus untuk `version.Version` = `2.2.0`.
- `go test ./... -count=1`: seluruh paket lulus.
- `go test ./vm -run FuzzDifferential -count=1`: lulus (termasuk seed regresi).
- `go test -race ./... -count=1`: seluruh paket lulus tanpa data race.
- `golangci-lint run`: **0 isu**.
- `git diff --check`: lulus.
- Coverage: **85,0%** (`go test ./... -coverprofile=/tmp/opencode/coverage.out`).
- Fuzz diferensial 5 menit (`go test ./vm -run '^$' -fuzz=FuzzDifferential -fuzztime=5m`): **PASS**, 3.654.915 eksekusi, 263 interesting baru, tanpa perbedaan/panic/hang.
- `govulncheck@v1.11.0 ./...`: **No vulnerabilities found**.
- Uji lokal gate benchmark memakai worktree commit dasar `3236a1d` dan commit baru dengan `-count=5`: `scripts/bench-gate.sh` melaporkan tidak ada regresi lebih dari 20%.
- CI GitHub Actions run `53090892712` pada commit `34b1103` (master): **sukses seluruh 7 job** — Test (ubuntu/macos/windows), Race, Lint, Govulncheck, dan Benchmark.
- Rilis `v2.2.0`:
  - Workflow Release run `53095948518` sukses pada job `guard`, `release`, dan `installer`; CI tag run `53095948502` sukses.
  - GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.2.0`.
  - 8 aset tersedia: 6 arsip target, `idn_2.2.0_windows_amd64_setup.exe`, dan `checksums.txt`; seluruh checksum diverifikasi dan cocok.
  - Binary Linux amd64: `idn version` -> `IDN v2.2.0`; `idn eval "6 * 7"` -> `42`.

## Bug yang Diperbaiki

- Fuzz menemukan perbedaan posisi error `untuk`: evaluator memakai posisi iterable (`kolom 14`), VM memakai posisi statement `untuk` (`kolom 1`). VM kini menyimpan `iterablePos` pada `forData` dan memakai posisi tersebut pada error iterasi.
- Perbedaan paritas evaluator/VM yang diperbaiki pada fase ini: posisi error assignment field/indeks, urutan evaluasi dan posisi error pemanggilan field, `baru`, literal peta, parent/mixin kelas, pembacaan indeks, dan iterasi `untuk`.
- Menambahkan test `SetMaxSteps` pada evaluator dan VM untuk memastikan batas langkah menghasilkan error IDN.

## Commit

- `32873ca` — `test: fondasi mutu fase 22` (ditandai tag anotasi `v2.2.0`)
- `34b1103` — `docs(laporan): laporan fase 22` (di-push ke `master`; CI run `53090892712` sukses)
- `b1c2f73` — `docs(laporan): perbarui status CI fase 22` (di-push ke `master`; CI run `53091384058` sukses)

## Kendala atau Pertanyaan

- Tidak ada blocker. Tag `v2.2.0` tidak dipindahkan setelah diterbitkan.
- Saat fase ini selesai, `TODO-v3.md` masih untracked dan tidak diubah; berkas tersebut kemudian di-track dan diperbarui pada fase 23–25.

## Langkah Berikutnya

1. Lanjutkan ke Fase 23 hanya setelah persetujuan pengguna.
2. Jangan memindahkan tag `v2.2.0` atau force push riwayat yang sudah terbit.
