# Laporan Fase 7: Contoh Program dan Dokumentasi

- **Tanggal:** 2026-12-30
- **Status:** Selesai

## Pekerjaan Selesai

- Membuat seluruh contoh program yang diminta di `examples/`: `halo.idn`, `faktorial.idn`, `fibonacci.idn`, `fizzbuzz.idn`, `kelas_dasar.idn`, `pewarisan.idn`, `polimorfisme.idn`, `closure.idn`, `daftar_peta.idn`, `penanganan_error.idn`, `stack.idn`, `urutkan.idn`, `kalkulator.idn`, `kalkulator_matematika.idn`, `tebak_angka.idn`, `lingkaran.idn`, `kendaraan.idn`, `bank.idn`, `json_sederhana.idn`.
- Membuat program multi-berkas `examples/modul/main.idn` dengan modul lokal `examples/modul/bantu.idn`.
- Menulis `examples/examples_test.go` yang memverifikasi output seluruh contoh, termasuk input simulasi untuk program interaktif dan sumber angka acak deterministik untuk `tebak_angka.idn`.
- Menulis `README.md` lengkap berbahasa Indonesia.
- Menulis `docs/bahasa.md` berisi referensi sintaks, keyword, operator, tipe, semantik, pustaka bawaan, format error, batas eksekusi, dan keputusan desain ambigu.
- Menulis `docs/tutorial.md` bertahap dari hello world sampai OOP, error, modul, berkas, dan REPL.
- Menulis `docs/arsitektur.md` untuk kontributor.

## Berkas yang Dibuat atau Diubah

- `README.md`
- `docs/bahasa.md`
- `docs/tutorial.md`
- `docs/arsitektur.md`
- `examples/examples_test.go`
- 20 berkas `.idn` di `examples/`, termasuk `examples/modul/main.idn` dan `examples/modul/bantu.idn`

## Hasil Test

- `go test ./...`: lulus (`cmd/idn`, `evaluator`, `examples`, `lexer`, `object`, `parser`, `stdlib`; `token`, `ast` tanpa test).
- `golangci-lint run`: 0 isu.
- Seluruh contoh diverifikasi lewat `TestExamples`, `TestKalkulatorSpecialInputs`, dan `TestTebakAngkaEOF`.

## Bug yang Diperbaiki

- Memperbaiki `polimorfisme.idn` agar hasil luas Lingkaran dibulatkan dan tidak menampilkan artefak presisi float.
- Mengganti nama metode `kosong` pada `stack.idn` karena `kosong` adalah keyword.

## Commit

- `1f2872d` - `docs: contoh program dan dokumentasi lengkap`

## Kendala atau Pertanyaan

Tidak ada.

## Langkah Berikutnya

Fase 8: pengujian menyeluruh, coverage minimal 80%, perbaikan semua isu lint, fuzz test lexer/parser, benchmark evaluator, dan test end-to-end.
