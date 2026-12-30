# Laporan Fase 3: Sistem Nilai, Objek, dan Scope

- **Tanggal:** 2026-12-30
- **Status:** Selesai

## Pekerjaan Selesai

- Mendefinisikan `object.Value` dengan `Type()` dan `Inspect()`.
- Implementasi `Angka`, `Teks`, `Boolean`, `Kosong`, `Daftar`, `Peta`, `Builtin`, `Fungsi`, `Kelas`, `Instans`, dan `Modul`.
- `Peta` mempertahankan urutan penyisipan dan mendukung kunci Teks, Angka, dan Boolean.
- Implementasi `Environment` dengan `Get`, `Set`, `Define`, `DefineConst`, `Outer`, penanda konstanta, shadowing, dan scope bertingkat.
- Implementasi `Fungsi` dengan parameter, body AST, closure, `Bind`, dan `Owner` kelas.
- Implementasi `Kelas` dengan `LookupMethod` yang menelusuri rantai induk dan aman terhadap siklus.
- Implementasi `NewInstance` yang hanya mengalokasikan instans dan map field kosong.
- Implementasi `Modul` dengan nama dan ekspor.
- Implementasi `Format` dengan deteksi siklus dan batas kedalaman, `IsTruthy`, dan `Equals`.
- Menulis test untuk nilai, format, peta, environment, konstanta, shadowing, pewarisan, binding metode, siklus, dan modul.

## Berkas yang Dibuat atau Diubah

- `object/value.go`
- `object/peta.go`
- `object/function.go`
- `object/environment.go`
- `object/object_test.go`

## Hasil Test

- `go test ./...`: lulus (`lexer`, `object`, `parser`; `token`, `ast`, `cmd/idn` tanpa test).
- `golangci-lint run`: 0 isu.

## Bug yang Diperbaiki

- Menyesuaikan test `Equals` agar tidak menggunakan append setelah slice literal (prealloc).
- Menghindari false positive misspell untuk istilah Indonesia dengan anotasi linter.

## Commit

- `ce05acf` - `feat(object): implementasi nilai, objek, dan scope`

## Kendala atau Pertanyaan

Tidak ada.

## Langkah Berikutnya

Fase 4: evaluator inti beserta stack trace, impor modul lokal, dan batas eksekusi.
