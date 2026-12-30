# Laporan Fase 6: CLI dan REPL

- **Tanggal:** 2026-12-30
- **Status:** Selesai

## Pekerjaan Selesai

- Perintah CLI: `run`, `eval`, `repl`, `version`, serta `help`.
- `idn run <berkas.idn>` menjalankan berkas dan menampilkan error sintaks/runtime dengan format yang rapi.
- `idn eval "<kode>"` mengevaluasi kode dan menampilkan hasil non-`kosong` dengan warna hijau pada TTY.
- `idn repl` mendukung prompt `idn> `, prompt lanjutan `...> `, input multi-baris, evaluasi persisten, error tanpa crash, riwayat in-memory (`riwayat`, `ulang N`), dan perintah keluar (`keluar`, `exit`, `quit`, EOF).
- Warna ANSI (error merah, hasil hijau) hanya aktif jika stream tujuan TTY dan `NO_COLOR` tidak diset.
- Exit code non-nol untuk error CLI, error berkas, error sintaks, dan error runtime pada `run`/`eval`.
- Input dan output CLI diinjeksi ke stdlib melalui `io.Reader`/`io.Writer`.
- Menulis lebih dari 10 test integrasi CLI/REPL termasuk multi-baris, warna, `NO_COLOR`, error, impor modul, input `masukan`, riwayat, dan EOF.

## Berkas yang Dibuat atau Diubah

- `cmd/idn/main.go`
- `cmd/idn/cli.go`
- `cmd/idn/repl.go`
- `cmd/idn/cli_test.go`

## Hasil Test

- `go test ./...`: lulus (`cmd/idn`, `evaluator`, `lexer`, `object`, `parser`, `stdlib`; `token`, `ast` tanpa test).
- `golangci-lint run`: 0 isu.

## Bug yang Diperbaiki

- Menghapus deklarasi `main` ganda di `cli.go`.
- Menyesuaikan test warna agar tidak memiliki assignment tidak terpakai.

## Commit

- `68e6f2a` - `feat(cli): CLI dan REPL IDN`

## Kendala atau Pertanyaan

Tidak ada. Navigasi riwayat dengan tombol panah tidak diimplementasikan karena tidak ada dependensi terminal; riwayat tersedia melalui perintah `riwayat` dan `ulang N`.

## Langkah Berikutnya

Fase 7: contoh program di `examples/` dan dokumentasi lengkap (`README.md`, `docs/bahasa.md`, `docs/tutorial.md`, `docs/arsitektur.md`), termasuk verifikasi otomatis seluruh contoh.
