# Laporan Fase 1: Token dan Lexer

- **Tanggal:** 2026-12-30
- **Status:** Selesai

## Pekerjaan Selesai

- Mendefinisikan `TokenType`, `Token{Type, Literal, Line, Col}`, token keyword, identifier, angka, teks, operator, delimiter, `EOF`, `NEWLINE`, dan `ILLEGAL`.
- Membuat `lexer.New(input string) *Lexer`.
- Mengimplementasikan `NextToken()` untuk whitespace, komentar `#` dan `//`, angka desimal, teks kutip ganda/tunggal dengan escape, identifier Unicode, keyword, operator, delimiter, dan backtick multi-baris.
- Melacak baris dan kolom per karakter Unicode.
- Menangani error leksikal sebagai token `ILLEGAL` dengan pesan yang dapat dibaca parser.
- Menulis test untuk seluruh keyword, operator, delimiter, angka, teks, escape, komentar, identifier Unicode, karakter ilegal, dan posisi baris/kolom.

## Berkas yang Dibuat atau Diubah

- `token/token.go`
- `lexer/lexer.go`
- `lexer/lexer_test.go`

## Hasil Test

- `go test ./...`: lulus (`lexer`, `token`; `cmd/idn` tanpa test).
- `golangci-lint run`: 0 isu.
- CI GitHub Actions run `52707200488`: sedang berjalan saat laporan dibuat.

## Bug yang Diperbaiki

- Memperbaiki kurung kurawal yang hilang pada penanganan operator `&` dan `|`.
- Menyesuaikan test error teks agar memeriksa token pertama karena lexer tetap dapat menghasilkan token berikutnya setelah `ILLEGAL`.

## Commit

- `a0a13f0` - `feat(lexer): implementasi lexer IDN`

## Kendala atau Pertanyaan

Tidak ada.

## Langkah Berikutnya

Fase 2: AST dan parser IDN beserta test.
