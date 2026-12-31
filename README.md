# IDN

IDN adalah bahasa pemrograman dinamis berorientasi objek dengan sintaks bahasa Indonesia. Interpreter ditulis dengan Go dan memakai pendekatan tree-walking.

## Fitur

- Variabel `var` dan konstanta `tetap` dengan scope per blok dan shadowing.
- Fungsi, closure, rekursi, dan return tanpa nilai.
- Percabangan `jika`/`lainnya jika`/`lainnya`.
- Perulangan `selama` dan `untuk ... dalam` untuk daftar, peta, dan teks.
- Tipe dinamis: Angka, Teks, Boolean, Kosong, Daftar, Peta, Fungsi, Kelas, Instans, Modul.
- OOP: `kelas`, `induk`, `baru`, `diri`, `induk`, pewarisan tunggal, dan polimorfisme.
- Penanganan error: `coba`, `tangkap`, `lempar`.
- Impor modul bawaan (`matematika`, `waktu`, `berkas`) dan modul lokal relatif.
- Pustaka bawaan untuk daftar, teks, peta, input/output, dan berkas.
- CLI `run`, `eval`, `repl`, dan `version`; REPL mendukung input multi-baris dan riwayat.
- Pesan error sintaks dan runtime berbahasa Indonesia dengan jejak pemanggilan.
- Batas kedalaman rekursi, kedalaman parsing, dan penanganan struktur data siklus.
- Mixin kelas melalui `campur` dengan urutan pencarian metode yang deterministik.
- Modul `refleksi` untuk inspeksi kelas, metode, field, dan pemanggilan metode dinamis.
- Package manager sederhana (`idn paket`) dengan manifest `idn.toml`, lock `idn.lock`, dan cache `.idn/paket/`.
- Formatter `idn fmt`, debugger `idn debug`, bytecode VM `idn vm`, dan server LSP `idn lsp`.

## Instalasi

Butuh Go 1.22 atau lebih baru.

```bash
go build -o bin/idn ./cmd/idn
```

Atau gunakan `make build`.

## Penggunaan

```bash
./bin/idn run examples/halo.idn
./bin/idn run --vm examples/halo.idn
./bin/idn eval "1 + 2 * 3"
./bin/idn repl
./bin/idn vm examples/halo.idn
./bin/idn fmt examples/halo.idn
./bin/idn fmt --check examples/halo.idn
./bin/idn debug examples/halo.idn
./bin/idn lsp
./bin/idn paket init
./bin/idn version
```

### Package Manager

```bash
idn paket init
idn paket tambah bantu path:deps/bantu 1.0.0
idn paket pasang
idn paket daftar
idn paket hapus bantu
```

Dependensi dipasang ke `.idn/paket/<nama>` dan dapat diimpor dengan `impor "bantu"` setelah `pasang`.

Contoh `examples/halo.idn`:

```idn
cetak("Halo, dunia!")
```

Contoh program dengan kelas:

```idn
kelas Titik {
    fungsi init(x, y) {
        diri.x = x
        diri.y = y
    }

    fungsi jumlah() {
        kembalikan diri.x + diri.y
    }
}

var t = baru Titik(2, 3)
cetak(t.jumlah())
```

## Perintah Makefile

- `make build` - membangun binary `bin/idn`.
- `make test` - menjalankan semua test Go.
- `make lint` - menjalankan `golangci-lint run`.
- `make run FILE=examples/halo.idn` - menjalankan contoh.
- `make repl` - menjalankan REPL.
- `make clean` - menghapus hasil build, `dist`, dan coverage.

## Struktur Proyek

```text
cmd/idn/      CLI dan REPL
token/        definisi token
lexer/        analisis leksikal
ast/          node AST
parser/       parser Pratt dan recursive descent
object/       nilai runtime, environment, kelas, modul
evaluator/    eksekusi AST, stack trace, impor modul
stdlib/       fungsi dan modul bawaan (termasuk refleksi)
format/       formatter sumber IDN
paket/        package manager (manifest, lock, cache)
vm/           compiler dan bytecode VM
lsp/          server Language Server Protocol
examples/     contoh program .idn dan test otomatis
docs/         dokumentasi dan laporan per fase
```

## Dokumentasi

- `docs/bahasa.md` - referensi sintaks, keyword, operator, dan semantik.
- `docs/tutorial.md` - tutorial bertahap.
- `docs/arsitektur.md` - panduan kontributor dan arsitektur interpreter.
- `examples/` - contoh program yang seluruhnya diverifikasi lewat test otomatis.

## Pengujian dan Lint

```bash
go test ./...
go test ./... -cover -coverprofile=coverage.out
golangci-lint run
```

## Rilis v1.1.0

IDN **v1.1.0** dirilis pada 31 Desember 2026. Rilis ini menambahkan mixin kelas (`campur`), modul `refleksi`, bytecode VM (`idn vm`), package manager (`idn paket`), formatter (`idn fmt`), debugger (`idn debug`), dan server LSP (`idn lsp`).

## Rilis v1.0.0

IDN **v1.0.0** dirilis pada 30 Desember 2026. Rilis ini mencakup interpreter lengkap dengan sintaks bahasa Indonesia, OOP dengan pewarisan tunggal, closure, penanganan error, impor modul lokal dan bawaan, pustaka standar, CLI, REPL, contoh program, dokumentasi, test menyeluruh, serta artefak rilis untuk Linux, macOS, dan Windows (amd64 dan arm64).

Lihat `CHANGELOG.md` untuk ringkasan lengkap.

## Lisensi

Apache License 2.0. Lihat `LICENSE`.
