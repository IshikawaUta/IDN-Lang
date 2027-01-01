# Laporan Fase 25: Tipe dan OOP (v2.5)

- **Tanggal:** 2027-01-01
- **Status:** Implementasi dan verifikasi lokal selesai; tag `v2.5.0` menunggu persetujuan pengguna.

## Pekerjaan Selesai

- **25.1 Anotasi tipe:** anotasi opsional pada `var`, `tetap`, parameter (termasuk default/variadik), nilai kembalian fungsi/metode, dan field kelas. Pemeriksaan runtime di evaluator dan VM untuk deklarasi, assignment variabel, field, parameter, dan nilai kembalian; tipe tidak dikenal dan ketidaksesuaian menghasilkan error runtime.
- **25.2 `idn cek`:** perintah `idn cek [path...]` memindai berkas `.idn` tanpa eksekusi, memeriksa sintaks, anotasi tipe tidak dikenal, impor lokal/melingkar, dan parameter duplikat; mencetak `Kesalahan Statis` serta ringkasan `Diperiksa: N berkas, Kesalahan: M`.
- **25.3 `antarmuka`:** deklarasi metode tanpa badan; pemenuhan struktural oleh kelas/mixin/induk berdasarkan nama, jumlah parameter, dan kompatibilitas anotasi; antarmuka tidak dapat diinstansiasi.
- **25.4 Anggota `statis` dan `privat`:** metode/field statis diakses via `Kelas`, privat hanya dari metode kelas yang sama (termasuk `privat statis`), field instans dideklarasikan dengan tipe dan diinisialisasi `kosong`; refleksi menyembunyikan privat/statis dan menolak `panggil`/`atur_field` privat.
- **25.5 `enum`:** anggota unik, akses `Enum.ANGGOTA`, `panjang`, indeks, iterasi, tipe `enum`, `ke_teks` `"Enum.ANGGOTA"`, perbandingan identitas.
- **25.6 Hierarki error dan `tangkap` bertipe:** kelas error bawaan `Kesalahan`, `KesalahanTipe`, `KesalahanNilai`, `KesalahanIndex`, `KesalahanArgumen`, `KesalahanIzin`, `KesalahanBerkas`, `KesalahanJaringan`; klasifikasi error runtime; rantai `tangkap (e: TipeError)` termasuk pewarisan kelas error; `e` tetap Teks pesan untuk error bawaan; `lempar` nilai non-error hanya cocok catch-all.
- Formatter, LSP (dokumentasi keyword/tipe, document symbol antarmuka/enum), dokumentasi, `CHANGELOG.md`, versi `2.5.0`, `TODO-v3.md`, dan contoh `examples/tipe_oop.idn` beserta golden diperbarui.

## Berkas yang Dibuat atau Diubah

- `ast/ast.go`, `ast/extensions.go`, `ast/declarations.go`
- `parser/parser.go`, `parser/extensions.go`, `parser/type_features.go`, `parser/type_features_test.go`
- `object/environment.go`, `object/function.go`, `object/type_extensions.go`, `object/error_classes.go`
- `evaluator/error.go`, `evaluator/evaluator.go`, `evaluator/extensions.go`, `evaluator/type_features.go`, `evaluator/type_features_test.go`
- `vm/vm.go`, `vm/compiler.go`, `vm/compiler_ext.go`, `vm/type_features.go`, `vm/type_features_test.go`, `vm/differential_fuzz_test.go`
- `cmd/idn/cli.go`, `cmd/idn/cek.go`, `cmd/idn/cek_test.go`, `cmd/idn/cek_analysis_test.go`
- `stdlib/global.go`, `stdlib/config.go`, `stdlib/refleksi.go`, `stdlib/oop_extra_test.go`
- `format/type_syntax_test.go`, `lsp/lsp.go`
- `examples/tipe_oop.idn`, `examples/testdata/golden/tipe_oop.idn.json`, `examples/README.md`, `examples/examples_test.go`
- `version/version.go`, `installer/idn.iss`
- `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `docs/bahasa.md`, `docs/cli.md`, `docs/instalasi.md`, `docs/arsitektur.md`, `docs/tutorial.md`, `docs/proposal/tipe-dan-oop.md`, `TODO-v3.md`
- `docs/laporan/fase-25-tipe-oop.md`, `docs/laporan/laporan-akhir.md`

## Hasil Test

- `make verify-version`: lulus untuk `version.Version` = `2.5.0`.
- `go test ./... -count=1`: seluruh paket lulus (parser, evaluator/VM parity, CLI `cek`, formatter, stdlib, contoh).
- `go test -race ./... -count=1`: seluruh paket lulus tanpa data race.
- `golangci-lint run`: **0 isu**.
- `git diff --check`: lulus.
- Coverage: **80,1%** (`go test ./... -coverprofile=/tmp/opencode/coverage25.out`).
- Fuzz diferensial 5 menit (`go test ./vm -run '^$' -fuzz=FuzzDifferential -fuzztime=5m`): **PASS**, 1.377.090 eksekusi, 85 interesting baru, tanpa perbedaan/panic/hang.
- CI dan workflow Release v2.5.0 belum dijalankan sampai commit di-push/tag disetujui.

## Bug yang Diperbaiki

- VM menduplikasi `opDefine` setelah `opInterface`/`opEnum` sehingga deklarasi antarmuka/enum gagal "sudah dideklarasikan"; opcode `opInterface`/`opEnum` kini melakukan definisi sendiri.
- VM `matchCatch` memakai posisi pernyataan `try` untuk error tipe catch; kini menyimpan `varPos` pada `tryCatchData` agar sama dengan evaluator.
- Parser menerima keyword sebagai nama field setelah `.` (misalnya `uji.benar`/`uji.salah`).
- Static checker `idn cek` tidak panic pada blok/cabang nil setelah pemeriksaan AST; menangani `attempt` impor lokal/melingkar dan parameter duplikat.

## Commit

- `cb2f515` — `feat(oop): tambahkan tipe, antarmuka, enum, dan hierarki error`
- Laporan fase dibuat pada commit terpisah `docs(laporan): laporan fase 25`.

## Kendala atau Pertanyaan

- Tag `v2.5.0` belum dibuat dan belum di-push; diperlukan persetujuan pengguna sebelum membuat tag pada commit rilis.

## Langkah Berikutnya

1. Setelah persetujuan, buat dan dorong tag anotasi `v2.5.0` pada commit rilis yang sesuai.
2. Verifikasi workflow Release dan artefak `idn_2.5.0_*`; jangan mulai Fase 26 sebelum persetujuan pengguna.
