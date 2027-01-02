# Laporan Rilis Patch v3.2.1

- **Tanggal:** 2027-01-02
- **Status:** Selesai — implementasi, verifikasi lokal, CI, dan rilis `v3.2.1` terverifikasi.

## Pekerjaan Selesai

- **1 Reproduksi:** test `evaluator/concurrency_test.go` dan `vm/concurrency_test.go` mencakup:
  - 100 permintaan HTTP serentak ke handler yang memanggil fungsi dan mengubah data bersama,
  - beberapa tugas menambah elemen ke satu daftar,
  - beberapa tugas menulis field pada satu instans,
  - closure scope bertingkat yang diakses beberapa tugas.
  Sebelum perbaikan, `go test -race` mendeteksi data race pada akses daftar/field/closure. Setelah perbaikan, `go test -race ./evaluator ./vm -run Concurrency -count=20` lulus tanpa race, deadlock, atau crash.
- **2 Perbaikan:**
  - Proposal model eksekusi: `docs/proposal/model-eksekusi-konkurensi.md`.
  - `object.ExecLock`: satu kunci eksekusi global per program, diperlakukan lazy saat `tugas`/handler pertama dibuat agar program tanpa konkurensi tidak menanggung overhead benchmark.
  - Kunci dilepas saat `tunggu`, `batalkan`, `kirim`, `terima`, `waktu.tidur`, operasi berkas, `http.get`/`http.post`/`http.server`, `masukan`, dan `cetak`.
  - Setiap handler HTTP berjalan pada konteks eksekusi baru (`CallHandler`) dengan stack dan posisi error sendiri; error handler dikembalikan sebagai status 500 tanpa merusak server.
  - Dokumentasi jaminan/urutan konkurensi dan batas ukuran di `docs/bahasa.md`.
- **3 Batas ukuran:**
  - HTTP: isi permintaan maksimum 16 MiB (status 413), respons maksimum 64 MiB (error runtime), batas memakai pembacaan `limit+1` sehingga pelanggaran menghasilkan error, bukan pemotongan.
  - Server HTTP: timeout header 5 detik, baca 15 detik, tulis 30 detik, idle 60 detik.
  - Paket: arsip 64 MiB, per berkas 64 MiB, total ekstraksi 128 MiB, jumlah berkas 4096; semuanya error.
  - Test batas tepat dan di atas batas: `stdlib/http_limits_test.go` dan `paket/archive_limits_test.go`.
- Versi `3.2.1`, installer, README, CHANGELOG, CONTRIBUTING, `docs/cli.md`, `docs/instalasi.md`, `docs/arsitektur.md`, dan `AGENTS.md` diperbarui. `make verify-version` lulus.

## Berkas yang Dibuat atau Diubah

- Baru: `object/exec_lock.go`, `docs/proposal/model-eksekusi-konkurensi.md`, `stdlib/http_limits_test.go`, `paket/archive_limits_test.go`, `TODO-v3.2.1.md`, `docs/laporan/rilis-v3.2.1.md`.
- Diubah: `evaluator/{evaluator.go,concurrency.go,concurrency_test.go,extensions_test.go}`, `vm/{vm.go,concurrency.go,concurrency_test.go,benchmark_test.go,extensions_test.go,vm_test.go,differential_fuzz_test.go}`, `stdlib/{config.go,global.go,http_module.go,modules.go,stdlib_test.go}`, `paket/paket.go`, `cmd/idn/{cli.go,dap.go,test.go,vm.go}`, `docs/bahasa.md`, versi/rilis dokumen (`version/version.go`, `installer/idn.iss`, `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `docs/cli.md`, `docs/instalasi.md`, `docs/arsitektur.md`, `AGENTS.md`).

## Hasil Test

- `make verify-version`: lulus untuk `version.Version = 3.2.1`.
- `go test ./... -count=1`: seluruh paket lulus.
- `go test -race ./... -count=1`: seluruh paket lulus.
- `go test -race ./evaluator ./vm -run Concurrency -count=20`: lulus tanpa race/deadlock/crash.
- `golangci-lint run`: 0 isu.
- Coverage: total 80,3%; evaluator 80,6%, VM 81,9%.
- Fuzz diferensial: `go test ./vm -run '^$' -fuzz=FuzzDifferential -fuzztime=5m` PASS (1.624.141 eksekusi, 62 interesting baru).
- Benchmark: benchstat commit dasar `4d957ad` vs branch; geomean evaluator -2,90%; `scripts/bench-gate.sh` lulus (tanpa regresi >20%).
- `git diff --check`: lulus.
- CI: run `53241317139` pada commit `375e1ce` sukses seluruh job; CI commit `8bf97c1` sukses; CI tag run `53243089082` sukses; workflow Release run `53243089097` sukses (guard, release, installer).
- Aset rilis: 6 arsip target, installer Windows, dan `checksums.txt` tersedia (8 aset); seluruh checksum cocok; binary Linux `IDN v3.2.1` dan `eval "6 * 7"` -> `42`; installer dikenali PE32 executable.

## Bug yang Diperbaiki

- Data race dan hasil akhir salah pada konkurensi daftar, field instans, closure bertingkat, dan handler HTTP.
- Deadlock handler HTTP akibat callback kunci tertaut ke instance evaluator/VM induk; `ExecLock` kini menyimpan status `held` bersama.
- Batas HTTP/paket yang sebelumnya memotong diam-diam kini menghasilkan error/status 413.
- Regresi benchmark akibat pengambilan kunci setiap `Eval` program; kunci dibuat lazy saat konkurensi dipakai dan pengecekan akhir program memakai jalur inline.

## Commit

- `d4291ae` — `fix(concurrency): jaminan kunci eksekusi global dan batas ukuran`
- `53a82c8` — `chore(release): v3.2.1`
- `375e1ce` — `docs(laporan): laporan rilis v3.2.1`
- `8bf97c1` — `docs(laporan): perbarui verifikasi CI v3.2.1`
- `ba1ea8f` — `docs(laporan): perbarui verifikasi rilis v3.2.1`
- `8fa0c54` — `docs: sinkronkan status rilis v3.2.1`

## Kendala atau Pertanyaan

- Toolchain Go 1.27.5 dan golangci-lint v2.16.0 sempat hilang dari `/tmp/opencode/tools`; dipasang ulang setelah persetujuan pengguna.
- Tag `v3.2.1`: annotated, menunjuk commit `8bf97c1`; tidak dipindahkan setelah publikasi.
- Fase v3.3.0 pada `TODO-v3.2.1.md` belum dikerjakan.

## Langkah Berikutnya

1. Rilis `v3.2.1` selesai dan terverifikasi.
2. Jangan mulai Fase v3.3.0 tanpa persetujuan pengguna.
