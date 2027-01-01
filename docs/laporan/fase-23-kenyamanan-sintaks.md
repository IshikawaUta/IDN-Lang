# Laporan Fase 23: Kenyamanan Sintaks (v2.3)

- **Tanggal:** 2027-01-01
- **Status:** Selesai — implementasi, verifikasi lokal, CI, dan rilis `v2.3.0` terverifikasi.

## Pekerjaan Selesai

- **23.0 Keyword kontekstual:** `pilih`, `kasus`, dan `akhirnya` dikenali kontekstual sehingga tetap dapat dipakai sebagai identifier; `lainnya` tetap keyword lama dan `rentang` adalah fungsi bawaan. Proposal `docs/proposal/fase-23-kenyamanan-sintaks.md` disetujui pengguna.
- **23.1 Operator gabungan:** `+=`, `-=`, `*=`, `/=`, `%=` didukung sebagai statement untuk variabel, field, dan indeks, dengan evaluasi target sekali dan aturan error mengikuti operator biner.
- **23.2 Interpolasi teks:** `${...}` pada teks berkutip ganda/tunggal dan backtick; literal `\${` pada teks berkutip; backtick hanya menginterpolasi `${...}` berisi ekspresi valid.
- **23.3 Parameter dan argumen:** parameter default (dievaluasi saat panggilan), argumen bernama `nama = nilai`, dan parameter variadik `...nama`, termasuk untuk metode dan `baru Kelas(...)`.
- **23.4 `akhirnya`:** blok dijalankan selalu setelah `coba`/`tangkap` atau `coba` saja; `kembalikan`/`berhenti`/`lanjutkan` di dalamnya ditolak sebagai error sintaks; error di `akhirnya` menggantikan hasil sebelumnya.
- **23.5 `rentang`:** fungsi bawaan `rentang(awal, akhir, langkah?)` menghasilkan tipe lazy `object.Rentang` dengan iterasi, indeks, `panjang`, dan `tipe` = `rentang`; iterasi `untuk` tidak mematerialisasi daftar.
- **23.6 Destrukturisasi:** pola daftar (termasuk `...sisa`) dan peta untuk `var`, `tetap`, dan assignment daftar satu tingkat tanpa default.
- **23.7 `pilih`/`kasus`:** perbandingan `==`, kasus bernilai ganda dipisah koma, `lainnya` terakhir, tanpa fallthrough, hanya statement.
- Formatter, LSP (dokumentasi keyword/fungsi, document symbol variabel hasil destrukturisasi), dokumentasi, `CHANGELOG.md`, versi `2.3.0`, dan TODO Fase 23 diperbarui. Contoh `examples/kenyamanan_sintaks.idn` ditambahkan beserta golden konformansi.

## Berkas yang Dibuat atau Diubah

- `token/token.go`, `lexer/lexer.go`
- `ast/ast.go`, `ast/extensions.go` (baru)
- `parser/parser.go`, `parser/extensions.go` (baru), `parser/extensions_test.go`
- `object/function.go`, `object/range.go` (baru)
- `stdlib/config.go`, `stdlib/global.go`
- `evaluator/evaluator.go`, `evaluator/extensions.go` (baru), `evaluator/extensions_test.go`
- `vm/compiler.go`, `vm/compiler_ext.go` (baru), `vm/vm.go`, `vm/extensions_test.go`, `vm/differential_fuzz_test.go`, `vm/testdata/fuzz/FuzzDifferential/08460b979f18f977` (baru)
- `format/format.go`, `format/extensions_test.go` (baru)
- `lsp/lsp.go`
- `examples/kenyamanan_sintaks.idn`, `examples/testdata/golden/kenyamanan_sintaks.idn.json`, `examples/README.md`, `examples/examples_test.go`
- `version/version.go`, `installer/idn.iss`
- `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `docs/bahasa.md`, `docs/tutorial.md`, `docs/arsitektur.md`, `docs/cli.md`, `docs/instalasi.md`, `docs/proposal/fase-23-kenyamanan-sintaks.md`, `TODO-v3.md`
- `docs/laporan/fase-23-kenyamanan-sintaks.md`, `docs/laporan/laporan-akhir.md`

## Hasil Test

- `make verify-version`: lulus untuk `version.Version` = `2.3.0`.
- `go test ./... -count=1`: seluruh paket lulus (termasuk test paritas baru evaluator/VM dan golden contoh `kenyamanan_sintaks.idn`).
- `go test -race ./... -count=1`: seluruh paket lulus tanpa data race.
- `golangci-lint run`: **0 isu**.
- `git diff --check`: lulus.
- Coverage: **82,8%** (`go test ./... -coverprofile=/tmp/opencode/coverage23.out`).
- Fuzz diferensial 5 menit final setelah perbaikan performa (`go test ./vm -run '^$' -fuzz=FuzzDifferential -fuzztime=5m`): **PASS**, 3.630.696 eksekusi, 124 interesting baru, tanpa perbedaan/panic/hang. Fuzz 5 menit sebelumnya juga lulus (3.881.770 eksekusi, 222 interesting baru).
- CI GitHub Actions run `53104622952` pada `master` `ff0d3a8`: **sukses seluruh 7 job** — Test (ubuntu/macos/windows), Race, Lint, Govulncheck, dan Benchmark.
- Catatan: CI run `53103528526` pada `5f563ea` gagal pada job Benchmark karena gate mendeteksi regresi alokasi parameter binding; diperbaiki dengan jalur cepat dan CI run berikutnya lulus.
- Rilis `v2.3.0`: workflow Release run `53105919623` sukses pada job `guard`, `release`, dan `installer`; CI tag run `53105919658` sukses. GitHub Release: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.3.0`. 8 aset tersedia (6 arsip target, `idn_2.3.0_windows_amd64_setup.exe`, `checksums.txt`); seluruh checksum diverifikasi cocok; binary Linux amd64 `idn version` -> `IDN v2.3.0` dan `idn eval "6 * 7"` -> `42`.

## Bug yang Diperbaiki

- Fuzz menemukan perbedaan urutan evaluasi assignment gabungan indeks: evaluator memeriksa tipe container sebelum evaluator indeks, sedangkan VM mengevaluasi indeks lebih dulu. VM kini memakai `opCheckSetIndexContainer` sebelum indeks; input regresi `0[A]%=0` disimpan sebagai seed.
- Posisi error aritmetika assignment gabungan evaluator diselaraskan dengan posisi statement; VM memakai `stmtPos` untuk error aritmetika dan `targetPos` untuk error container/field.
- Parser `pilih` menangani token `lainnya` (keyword lama) sebagai klausa default.
- VM `opTry` membedakan `tangkap` kosong dari tidak ada `tangkap` melalui `hasCatch`.
- Formatter diperbaiki untuk `...`, operator gabungan, postfix indeks, dan pola destrukturisasi peta agar hasil format tetap dapat diparse dan idempoten.
- Keyword kontekstual `akhirnya` hanya diperlakukan sebagai blok jika diikuti `{`, sehingga identifier `akhirnya` tetap valid.
- Gate benchmark CI mendeteksi regresi alokasi pada pemanggilan fungsi akibat alokasi map parameter binding untuk fungsi sederhana. Ditambahkan jalur cepat binding parameter sederhana di evaluator/VM dan parser mengembalikan nama argumen `nil` bila tidak ada argumen bernama; local `benchstat` dan CI Benchmark lulus.

## Commit

- `23e5118` — `feat(syntax): tambahkan kenyamanan sintaks fase 23`
- `5f563ea` — `docs(laporan): laporan fase 23`
- `ff0d3a8` — `perf: jalur cepat binding parameter sederhana` (mengaktifkan lulusnya gate Benchmark CI)
- Branch `feat/fase-23` sudah di-fast-forward ke `master` dan di-push. Tag anotasi `v2.3.0` dibuat pada `ff0d3a8` setelah persetujuan pengguna.

## Kendala atau Pertanyaan

- Tidak ada blocker. Tag `v2.3.0` tidak dipindahkan setelah diterbitkan.

## Langkah Berikutnya

1. Lanjutkan ke Fase 24 hanya setelah persetujuan pengguna.
2. Jangan memindahkan tag `v2.3.0` atau force push riwayat yang sudah terbit.
