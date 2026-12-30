# Laporan Fase 2: AST dan Parser

- **Tanggal:** 2026-12-30
- **Status:** Selesai

## Pekerjaan Selesai

- Mendefinisikan interface `Node`, `Statement`, dan `Expression`, serta seluruh node statement dan expression yang diminta.
- Mendefinisikan `Program`, `VarStmt`, `ConstStmt`, `AssignStmt`, `IfStmt`, `WhileStmt`, `ForStmt`, `BreakStmt`, `ContinueStmt`, `ReturnStmt`, `FuncStmt`, `ClassStmt`, `TryStmt`, `ThrowStmt`, `ImportStmt`, `ExprStmt`, dan `BlockStmt`.
- Mendefinisikan `Identifier`, `NumberLit`, `StringLit`, `BoolLit`, `NilLit`, `ArrayLit`, `MapLit`, `PrefixExpr`, `InfixExpr`, `CallExpr`, `IndexExpr`, `FieldExpr`, `NewExpr`, `FuncLit`, `SelfExpr`, dan `SuperExpr`.
- Membuat `parser.New(lexer)` dan `ParseProgram()`.
- Implementasi Pratt parsing dengan tabel presedensi dan associativity kiri.
- Implementasi recursive descent untuk statement, kelas, pewarisan, fungsi, metode, `jika`/`lainnya jika`/`lainnya`, `selama`, `untuk ... dalam`, `berhenti`, `lanjutkan`, `coba`/`tangkap`/`lempar`, dan `impor`.
- Validasi konteks: `berhenti`/`lanjutkan` hanya di perulangan, `kembalikan` hanya di fungsi, `impor` hanya di tingkat atas.
- Penanganan baris baru: `(` dan `[` di awal baris tidak melanjutkan ekspresi sebelumnya; operator biner dapat melanjutkan ekspresi.
- Error sintaks dengan format `Kesalahan Sintaks pada <berkas> baris <baris>, kolom <kolom>:`.
- Menulis test valid dan error sintaks (lebih dari 40 kasus error, ditambah test struktur AST).

## Berkas yang Dibuat atau Diubah

- `ast/ast.go`
- `parser/parser.go`
- `parser/parser_test.go`
- `.golangci.yml`

## Hasil Test

- `go test ./...`: lulus (`lexer`, `parser`; `token`, `ast`, `cmd/idn` tanpa test).
- `golangci-lint run`: 0 isu.
- CI GitHub Actions run `52708295515`: sedang berjalan saat laporan dibuat.

## Bug yang Diperbaiki

- Memperbaiki parser kelas agar metode berikutnya boleh langsung dimulai dengan `fungsi` setelah blok metode sebelumnya.
- Menyesuaikan konfigurasi linter untuk switch token yang memiliki `default`.
- Menyesuaikan test yang memakai keyword `dalam` sebagai nama fungsi.

## Commit

- `1cf163b` - `feat(parser): implementasi parser IDN`

## Kendala atau Pertanyaan

Tidak ada.

## Langkah Berikutnya

Fase 3: sistem nilai, objek, dan scope.
