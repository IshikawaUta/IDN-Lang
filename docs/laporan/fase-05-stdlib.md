# Laporan Fase 5: Pustaka Bawaan

- **Tanggal:** 2026-12-30
- **Status:** Selesai

## Pekerjaan Selesai

- Fungsi umum: `cetak`, `masukan`, `panjang`, `tipe`, `ke_teks`, `ke_angka`, `ke_boolean`.
- `cetak` mendukung banyak argumen, pemisah spasi, baris baru, dan format nilai yang sama dengan `ke_teks`.
- `masukan` mendukung prompt opsional dan mengembalikan `kosong` saat EOF.
- Input dan output dapat diinjeksi melalui `stdlib.Config` (`io.Reader`/`io.Writer`) dengan default `os.Stdin`/`os.Stdout`.
- Fungsi daftar: `tambah`, `hapus`, `sisip`, `urutkan`, `balik`, `petakan`, `saring`. Operasi mutasi mengubah daftar asli; `petakan` dan `saring` menghasilkan daftar baru.
- `petakan` dan `saring` memanggil fungsi IDN melalui callback `Config.Call` yang diinjeksi evaluator (`Evaluator.CallFromBuiltin`), tanpa impor `evaluator` dari `stdlib`.
- Fungsi teks: `pisah`, `gabung`, `potong`, `besar`, `kecil`, `ganti`, `cari` dengan posisi/panjang per karakter Unicode.
- Fungsi peta: `kunci`, `nilai`, `punya` dengan urutan penyisipan.
- Modul `matematika`: `akar`, `pangkat`, `bulat`, `acak`, `pi`; sumber acak dapat diinjeksi untuk test.
- Modul `waktu`: `sekarang`, `tidur`, `format` dengan placeholder `YYYY`, `MM`, `DD`, `HH`, `mm`, `ss`; jam dan sleep dapat diinjeksi untuk test.
- Modul `berkas`: `baca`, `tulis`, `ada` relatif terhadap direktori kerja.
- Semua fungsi bawaan melakukan validasi jumlah dan tipe argumen dengan error runtime.
- Menulis test langsung dan integrasi evaluator untuk seluruh fungsi, modul, callback, injeksi input/output, serta kasus error.

## Berkas yang Dibuat atau Diubah

- `stdlib/config.go`
- `stdlib/global.go`
- `stdlib/modules.go`
- `stdlib/stdlib_test.go`
- `evaluator/evaluator.go` (`CallFromBuiltin` dan penyimpanan node pemanggilan builtin)

## Hasil Test

- `go test ./...`: lulus (`evaluator`, `lexer`, `object`, `parser`, `stdlib`; `token`, `ast`, `cmd/idn` tanpa test).
- `golangci-lint run`: 0 isu.

## Bug yang Diperbaiki

- Memperbaiki `urutkan` agar daftar berisi satu elemen non-Angka/non-Teks tetap menghasilkan error.
- Menyesuaikan test `saring` dengan aturan truthiness IDN (hanya `salah` dan `kosong` yang falsy).

## Commit

- `56668ad` - `feat(stdlib): pustaka bawaan IDN`

## Kendala atau Pertanyaan

Tidak ada.

## Langkah Berikutnya

Fase 6: CLI (`run`, `eval`, `repl`, `version`), REPL multi-baris, warna ANSI, dan test integrasi.
