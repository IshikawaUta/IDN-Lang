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

## Instalasi

Butuh Go 1.22 atau lebih baru.

```bash
go build -o bin/idn ./cmd/idn
```

Atau gunakan `make build`.

## Penggunaan

```bash
./bin/idn run examples/halo.idn
./bin/idn eval "1 + 2 * 3"
./bin/idn repl
./bin/idn version
```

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
stdlib/       fungsi dan modul bawaan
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
golangci-lint run
```

## Rilis v1.0.0

IDN **v1.0.0** dirilis pada 30 Desember 2026. Rilis ini mencakup interpreter lengkap dengan sintaks bahasa Indonesia, OOP dengan pewarisan tunggal, closure, penanganan error, impor modul lokal dan bawaan, pustaka standar, CLI, REPL, contoh program, dokumentasi, test menyeluruh, serta artefak rilis untuk Linux, macOS, dan Windows (amd64 dan arm64).

Lihat `CHANGELOG.md` untuk ringkasan lengkap.

## Lisensi

Apache License 2.0. Lihat `LICENSE`.
