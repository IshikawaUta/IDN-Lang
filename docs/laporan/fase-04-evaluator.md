# Laporan Fase 4: Evaluator Inti

- **Tanggal:** 2026-12-30
- **Status:** Selesai

## Pekerjaan Selesai

- Membuat `Eval(node, env)` serta tipe `Evaluator` yang menyimpan konteks berkas, cache modul, stack pemanggilan, modul bawaan, dan batas kedalaman.
- Evaluasi literal, identifier, operator prefix/infix, short-circuit `&&`/`||`, pembagian dan modulus nol, serta operator sesuai spesifikasi.
- Evaluasi `var`, `tetap`, assignment variabel/field/indeks, scope per blok, dan mutabilitas isi daftar/peta konstanta.
- Evaluasi `jika`/`lainnya jika`/`lainnya`, `selama`, `untuk ... dalam` (daftar, peta, teks), `berhenti`, dan `lanjutkan`.
- Setiap iterasi `untuk` memakai environment baru; iterasi memakai snapshot koleksi sehingga perubahan koleksi tidak memengaruhi iterasi berjalan.
- Evaluasi fungsi, closure, rekursi, arity check, dan nilai kembali `kosong` untuk fungsi tanpa `kembalikan`.
- Evaluasi kelas, konstruktor `init`, pewarisan, `diri`, `induk`, binding metode, dan `baru`.
- Evaluasi `coba`/`tangkap`/`lempar`; error runtime bawaan ditangkap sebagai Teks, sedangkan nilai `lempar` dipertahankan.
- Evaluasi impor modul lokal relatif terhadap berkas pengimpor, cache berdasarkan path absolut, deteksi impor melingkar, dan ekspor seluruh definisi tingkat atas.
- Impor modul bawaan melalui registry modul yang dapat diinjeksi tanpa evaluator mengimpor stdlib.
- Stack trace runtime dengan format `Kesalahan Runtime pada ...`, `Jejak pemanggilan:`, frame fungsi/metode/modul/program utama.
- Batas rekursi default 10.000 dan batas kedalaman parsing 1.000.
- Deteksi dan penanganan struktur siklus pada format nilai (`ErrCyclicValue`) serta batas kedalaman format.
- Menulis test evaluator (lebih dari 60 kasus/subtest) termasuk OOP, impor, stack trace, batas rekursi, siklus, dan error runtime.

## Berkas yang Dibuat atau Diubah

- `evaluator/evaluator.go`
- `evaluator/error.go`
- `evaluator/import.go`
- `evaluator/evaluator_test.go`
- `object/environment.go` (`Names`)
- `object/function.go` (`Fungsi.File`)
- `parser/parser.go` (batas kedalaman parsing)
- `parser/parser_test.go`

## Hasil Test

- `go test ./...`: lulus (`evaluator`, `lexer`, `object`, `parser`; `token`, `ast`, `cmd/idn` tanpa test).
- `golangci-lint run`: 0 isu.

## Bug yang Diperbaiki

- Memperbaiki test yang memakai map literal di awal statement (sesuai spesifikasi dianggap blok) dengan memindahkannya ke inisialisasi variabel.
- Menghindari keyword `dalam` sebagai nama fungsi pada test.
- Menyesuaikan lint `errorlint` untuk `RuntimeError` yang dikembalikan dari builtin.

## Commit

- `002d265` - `feat(evaluator): implementasi evaluator IDN`

## Kendala atau Pertanyaan

Tidak ada.

## Langkah Berikutnya

Fase 5: pustaka bawaan (`cetak`, `masukan`, fungsi daftar/teks/peta, modul `matematika`, `waktu`, `berkas`) dengan injeksi input/output dan callback.
