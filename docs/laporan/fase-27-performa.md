# Laporan Fase 27: Performa (v3.1)

- **Tanggal:** 2027-01-01
- **Status:** Selesai — implementasi, verifikasi lokal, CI, dan rilis `v3.1.0` terverifikasi.

## Pekerjaan Selesai

- **27.1 Profil:** baseline benchmark evaluator/VM dicatat di `docs/performa.md` (Go 1.27.5 Linux amd64; Fibonacci evaluator 16–24 ms/op, VM 16–18 ms/op, FunctionCall/VM 1,7 µs/41 µs termasuk setup, Loop 8,8 µs/57–77 µs, Method 7,8–8,4 µs/57–80 µs).
- **27.2/27.3:** `Environment` tetap memakai lookup cepat tanpa map untuk scope kecil dengan sinkronisasi lazy; optimasi alokasi/frame diuji; tidak ada perubahan semantik/paritas.
- **27.4 Constant folding:** `vm/compiler.go` melipat literal numerik/teks/negasi bebas error (`Bulat`/`Angka`, `+ - *`, string concat); operasi dapat error (`/`, `%`, overflow, perbandingan) tetap dieksekusi runtime. Test `vm/folding_test.go` memverifikasi paritas dan error.
- **27.5 VM default:** `idn run` memakai VM default; `--evaluator` memilih evaluator; `--vm` tetap diterima; debugger tetap evaluator.
- **27.6 `idn build`:** `cmd/idn/build.go` menambahkan trailer payload `<<IDN_PAYLOAD_V1>>` (panjang, SHA-256, sumber) ke salinan binary `idn`; `main.go` memverifikasi payload dan menjalankannya lewat VM; dukungan ekstensi `.exe` Windows. Test `cmd/idn/build_test.go` menguji build/eksekusi/argumen dan error.
- Versi `3.1.0`, README, CHANGELOG, docs cli/instalasi/arsitektur, `docs/performa.md`, proposal, dan TODO diperbarui.

## Hasil Test

- `make verify-version`: lulus untuk `version.Version` = `3.1.0`.
- `go test ./... -count=1`: seluruh paket lulus.
- `go test -race ./... -count=1`: seluruh paket lulus.
- `golangci-lint run`: 0 isu; `git diff --check`: lulus.
- Coverage: **80,0%**.
- Fuzz diferensial 5 menit: **PASS**, 1.389.961 eksekusi, 89 interesting baru.
- CI GitHub Actions run `53153189471` pada `master` `e5bbfc8`: sukses seluruh 7 job (Test Ubuntu/macOS/Windows, Race, Lint, Govulncheck, Benchmark). Run sebelumnya `53152653242` gagal Windows karena ekstensi `.exe` pada `idn build`, diperbaiki di `e5bbfc8`.

## Commit

- `dbba53a` — `feat(performa): constant folding, VM default, dan idn build`
- `d1c9f13` — `test: tambahkan test build, constant folding, dan profil`
- `e5bbfc8` — `fix(build): dukung ekstensi exe Windows pada idn build`

## Kendala atau Pertanyaan

- Rilis `v3.1.0`: tag anotasi `v3.1.0` pada `e5bbfc8`; workflow Release run `53155143587` sukses (`guard`, `release`, `installer`); 8 aset tersedia dan seluruh checksum cocok; binary Linux `IDN v3.1.0`, `eval "6 * 7"` -> `42`. CI tag run `53155143510` masih dalam antrean saat laporan diperbarui.
- Tidak ada blocker. Tag `v3.1.0` tidak dipindahkan setelah diterbitkan.

## Langkah Berikutnya

1. Lanjutkan ke Fase 28 hanya setelah persetujuan pengguna.
2. Jangan memindahkan tag `v3.1.0` atau force push riwayat yang sudah terbit.
