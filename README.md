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
- Impor modul bawaan (`matematika`, `waktu`, `berkas`, `refleksi`), modul lokal relatif, dan paket.
- Pustaka bawaan untuk daftar, teks, peta, input/output, dan berkas.
- CLI `run`, `eval`, `repl`, `vm`, `fmt`, `debug`, `lsp`, `paket`, `migrasi`, `test`, `cek`, dan `version`; REPL mendukung input multi-baris dan riwayat.
- Pesan error sintaks dan runtime berbahasa Indonesia dengan jejak pemanggilan.
- Batas kedalaman rekursi, kedalaman parsing, dan penanganan struktur data siklus.
- Mixin kelas melalui `campur` dengan urutan pencarian metode yang deterministik.
- Modul `refleksi` untuk inspeksi kelas, metode, field, dan pemanggilan metode dinamis.
- Package manager sederhana (`idn paket`) dengan manifest `idn.toml`, lock `idn.lock`, dan cache `.idn/paket/`.
- Formatter `idn fmt`, debugger `idn debug`, bytecode VM `idn vm`, dan server LSP `idn lsp` dengan sinkronisasi dokumen inkremental serta document symbol.
- Kompatibilitas v2: `idn migrasi [--check]` untuk memeriksa `.idn`, `idn.toml`, dan `idn.lock`; gate `verify-version` menjaga versi aplikasi, installer, dan dokumen tetap sinkron.

## Fitur v3.3.0

IDN **v3.3.0** adalah rilis pengetatan keamanan:

- Flag `--tolak=berkas,jaringan,lingkungan,keluar` untuk `run`, `vm`, `eval`, `repl`, `test`, dan `build`; nilai bawaan tetap mengizinkan semua izin.
- Tugas, handler HTTP, modul lokal, dan paket mewarisi izin yang sama.
- `idn build --tolak=...` menanam kebijakan izin ke binary mandiri (payload V2); tanpa `--tolak`, binary memakai izin bawaan.
- Paket URL (`http:`/`https:`) wajib memiliki checksum SHA-256; URL `http://` dan pengalihan ke `http://` ditolak kecuali `idn paket pasang --izinkan-http`.

## Fitur v3.2.1

IDN **v3.2.1** adalah rilis patch keamanan konkurensi dan batas ukuran:

- Model eksekusi dengan satu kunci global per program (evaluator dan VM) sehingga akses bersama environment, daftar, peta, field instans, dan modul aman dari data race; kunci dilepas saat operasi memblokir (`tunggu`, `tidur`, kanal, I/O, HTTP).
- Setiap handler HTTP berjalan dengan konteks eksekusi sendiri (stack dan posisi error terpisah).
- Batas ukuran HTTP (16 MiB permintaan, 64 MiB respons), batas arsip paket (64 MiB arsip/berkas, 128 MiB total, 4096 berkas), serta timeout baca/tulis/idle server HTTP; pelanggaran menghasilkan error, bukan pemotongan diam-diam.

## Fitur v3.2.0

IDN **v3.2.0** menambahkan tooling dan ekosistem:

- LSP: `definition`, `rename`, completion kontekstual anggota, diagnostik tipe warning.
- Debugger DAP (`idn dap`) berbasis evaluator.
- `idn doc [path...]` mengekstrak komentar dokumentasi menjadi Markdown.
- Registry paket HTTP/HTTPS `.tar.gz` dengan verifikasi SHA-256 (manifest `sha256`, lock `checksum`).
- Ekstensi VS Code di `editors/vscode/`, playground WASM di `playground/` + `cmd/idn-playground`, dan situs statis di `site/`.

## Fitur v3.1.0

IDN **v3.1.0** fokus pada performa:

- Constant folding bytecode untuk operasi literal bebas error (Bulat/Angka, teks, negasi) dengan paritas evaluator/VM.
- `idn run` kini memakai VM secara default; `idn run --evaluator` memilih evaluator, `--vm` tetap didukung; debugger tetap evaluator.
- Perintah `idn build [-o keluaran] <berkas.idn>` membuat binary mandiri dengan payload program yang dijalankan VM.
- Profil benchmark baseline dan sesudah terdokumentasi di `docs/performa.md`.

## Fitur v3.0.0

IDN **v3.0.0** adalah rilis mayor dengan breaking change angka dan fitur konkurensi:

- Tipe `Bulat` (`int64`) terpisah dari `Angka` (`float64`); literal bulat/desimal, `tipe` `"bulat"`/`"angka"`, `/` selalu `Angka`, `%` hanya `Bulat`, overflow menghasilkan error.
- `ke_bulat`; `panjang`, `rentang`, `acak_angka`, `matematika.bulat`, `waktu.sekarang`, status `http`, dan indeks/iterasi memakai `Bulat`.
- Konkurensi: `tugas`, `tunggu(tugas, detik?)`, `batalkan`, `kanal`, `kirim`, `terima`, `tutup`.
- Sinkronisasi environment/koleksi/modul untuk keamanan data race; kelas error `KesalahanTimeout` dan `KesalahanPembatalan`.
- Panduan migrasi v2 ke v3: [`docs/migrasi-v2-ke-v3.md`](docs/migrasi-v2-ke-v3.md).

## Fitur v2.5.0

IDN **v2.5.0** menambahkan tipe dan OOP lanjutan tanpa breaking change untuk program v2 yang valid:

- Anotasi tipe opsional untuk variabel, parameter, nilai kembalian, dan field dengan pemeriksaan runtime.
- Perintah `idn cek` untuk pemeriksaan statis sintaks, anotasi tipe, impor lokal, dan parameter duplikat.
- `antarmuka` struktural dengan `fungsi` bertanda tangan tanpa badan.
- Anggota `statis` dan `privat` pada kelas (termasuk `privat statis`).
- Tipe `enum` dengan anggota bernama, `panjang`, indeks, dan iterasi.
- Hierarki kelas error bawaan (`Kesalahan`, `KesalahanTipe`, `KesalahanNilai`, `KesalahanIndex`, `KesalahanArgumen`, `KesalahanIzin`, `KesalahanBerkas`, `KesalahanJaringan`) dan `tangkap (e: TipeError)`.

## Fitur v2.4.0

IDN **v2.4.0** memperluas pustaka standar tanpa breaking change sintaks bahasa:

- Model izin `stdlib.Permissions` untuk akses berkas, jaringan, lingkungan, dan keluar proses (default permisif).
- Modul `json` (`urai`, `susun`) dengan urutan kunci peta dipertahankan.
- Modul `sistem` (`argumen`, `lingkungan`, `atur_lingkungan`, `keluar`) dan dukungan argumen program pada `idn run`/`idn vm`.
- Modul `path` dan perluasan `berkas` (`tambah`, `hapus`, `baris`, `direktori`).
- Modul `regex` (`cocok`, `cari`, `ganti`, `pisah`).
- Modul `http` (`get`, `post`, `server`) dengan timeout dan izin jaringan.
- Modul `uji` beserta perintah `idn test` untuk berkas `*_uji.idn`.
- Modul `kripto` (`sha256`, `sha512`, `acak`, `acak_angka`).

## Fitur v2.3.0

IDN **v2.3.0** menambahkan kenyamanan sintaks tanpa breaking change untuk program v2:

- Operator assignment gabungan `+=`, `-=`, `*=`, `/=`, dan `%=`.
- Interpolasi teks `${...}` pada teks berkutip dan backtick.
- Parameter default, argumen bernama `nama = nilai`, dan parameter variadik `...nama`.
- Blok `akhirnya` pada `coba`/`tangkap`.
- Fungsi bawaan `rentang(awal, akhir, langkah?)` dengan tipe lazy `rentang`.
- Destrukturisasi daftar dan peta untuk deklarasi dan assignment.
- Percabangan `pilih`/`kasus`/`lainnya`.

## Fitur v2.2.0

IDN **v2.2.0** difokuskan pada fondasi mutu tanpa perubahan sintaks atau semantik bahasa:

- Test konformansi golden menjalankan seluruh contoh, program multi-berkas, paket, dan kasus error pada evaluator dan VM lalu membandingkan output, error, posisi, jejak pemanggilan, dan exit code.
- Fuzz diferensial evaluator dan VM dengan input deterministik dan batas langkah; perbedaan yang ditemukan menjadi seed regresi.
- CI menjalankan race detector, `govulncheck` versi terkunci, test di Linux/macOS/Windows, serta gate regresi benchmark `benchstat` dengan ambang 20%.
- Benchmark pemanggilan fungsi, perulangan, daftar, peta, teks, dan metode untuk evaluator dan VM.

## Fitur v2.1.0

IDN **v2.1.0** dirilis pada 1 Januari 2027 sebagai rilis patch v2.x: tidak ada breaking change sintaks/semantik bahasa maupun skema `idn.toml`/`idn.lock` v1.

- VM lebih cepat dan hemat alokasi: `Environment` berbasis slice binding dengan indeks lazy, alokasi konstanta lazy, dan kapasitas environment pemanggilan fungsi yang sesuai parameter.
- LSP mendukung sinkronisasi dokumen inkremental (`textDocumentSync: 2`) dengan posisi UTF-16 dan `textDocument/documentSymbol`.
- Prosedur rilis patch `v2.x` didokumentasikan di [`docs/rilis-patch.md`](docs/rilis-patch.md).

## Fitur v2.0.0

IDN **v2.0.0** dirilis pada 31 Desember 2026 dengan cakupan minimal: tidak ada breaking change sintaks/semantik bahasa dan skema `idn.toml`/`idn.lock` tetap v1, sehingga program v1 berjalan tanpa perubahan.

Fitur transisi v2:

- Perintah `idn migrasi --check .` untuk validasi tanpa mengubah berkas dan `idn migrasi .` untuk menjalankan migrasi yang idempoten.
- Fixture dan test kompatibilitas program, modul, paket, lock, serta rebuild cache.
- `make verify-version` untuk memastikan `version.Version`, installer, dan dokumen kunci sinkron.
- Panduan lengkap: [`docs/migrasi-v1-ke-v2.md`](docs/migrasi-v1-ke-v2.md).

## Instalasi

Unduh binary rilis untuk Linux, macOS, atau Windows dari halaman [GitHub Releases](https://github.com/IshikawaUta/IDN-Lang/releases/tag/v3.3.0). Windows juga tersedia installer `idn_3.3.0_windows_amd64_setup.exe`.

Panduan lengkap (checksum, instalasi Windows/Linux/macOS, uninstall, build installer): [`docs/instalasi.md`](docs/instalasi.md).

Dari kode sumber (Butuh Go 1.22 atau lebih baru):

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
./bin/idn migrasi --check .
./bin/idn migrasi .
./bin/idn test
./bin/idn cek examples/tipe_oop.idn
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

Dependensi dipasang ke `.idn/paket/<nama>` dan dapat diimpor dengan `impor "bantu"` setelah `pasang`. Panduan lengkap ada di [`docs/paket.md`](docs/paket.md).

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
- `make verify-version` - memeriksa sinkronisasi versi aplikasi, installer, dan dokumen kunci.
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
version/      sumber versi tunggal untuk CLI/LSP dan test gate versi
assets/       ikon dan aset rilis
installer/    skrip installer Windows (Inno Setup)
examples/     contoh program .idn dan test otomatis
docs/         dokumentasi dan laporan per fase
```

## Dokumentasi

- [`docs/instalasi.md`](docs/instalasi.md) - instalasi dari rilis, build dari sumber, checksum, installer Windows, dan uninstall.
- [`docs/cli.md`](docs/cli.md) - referensi seluruh perintah CLI, REPL, debugger, formatter, VM, dan LSP.
- [`docs/bahasa.md`](docs/bahasa.md) - referensi sintaks, keyword, operator, tipe, dan semantik.
- [`docs/tutorial.md`](docs/tutorial.md) - tutorial bertahap.
- [`docs/paket.md`](docs/paket.md) - panduan package manager, manifest, lock, dan cache.
- [`docs/arsitektur.md`](docs/arsitektur.md) - panduan kontributor dan arsitektur interpreter.
- [`docs/migrasi-v1-ke-v2.md`](docs/migrasi-v1-ke-v2.md) - panduan migrasi v1 ke v2, `idn migrasi`, dan matriks kompatibilitas.
- [`docs/migrasi-v2-ke-v3.md`](docs/migrasi-v2-ke-v3.md) - panduan migrasi v2 ke v3 (`Bulat`, konkurensi, `idn migrasi`).
- [`docs/rilis-patch.md`](docs/rilis-patch.md) - prosedur rilis patch `v2.x` dan verifikasi artefak.
- [`docs/performa.md`](docs/performa.md) - profil benchmark baseline dan optimasi Fase 27.
- [`examples/README.md`](examples/README.md) - daftar lengkap contoh program dan cara menjalankannya, termasuk `examples/kompatibel_v2.idn`.
- [`CHANGELOG.md`](CHANGELOG.md) - riwayat perubahan setiap versi.

## Pengujian dan Lint

```bash
go test ./...
go test -race ./...
go test ./... -cover -coverprofile=coverage.out
make verify-version
golangci-lint run
go test ./examples -run TestConformance -update-golden
go test ./vm -run '^$' -fuzz=FuzzDifferential -fuzztime=5m
```

Fixture kompatibilitas v1 berada di `cmd/idn/testdata/v1/`; test migrasi dan e2e dijalankan melalui `go test ./cmd/idn ./examples`. Golden konformansi berada di `examples/testdata/golden/`; contoh baru tanpa golden akan menggagalkan test.

## Rilis v3.3.0

IDN **v3.3.0** dirilis pada 2 Januari 2027 dengan pengetatan keamanan: izin akses `--tolak` dari CLI untuk `run`, `vm`, `eval`, `repl`, `test`, dan `build`, pewarisan izin ke tugas/handler/modul/paket, payload izin pada binary hasil `idn build`, kewajiban checksum SHA-256 untuk paket URL, serta penolakan `http://` kecuali diizinkan eksplisit. Aset rilis memakai nama `idn_3.3.0_*`.

## Rilis v3.2.1

IDN **v3.2.1** dirilis pada 2 Januari 2027 sebagai rilis patch keamanan konkurensi dan batas ukuran: kunci eksekusi global per program, konteks handler HTTP terpisah, pelepasan kunci saat operasi memblokir, batas ukuran HTTP/arsip paket, dan timeout server HTTP. Aset rilis memakai nama `idn_3.2.1_*`.

## Rilis v3.2.0

IDN **v3.2.0** dirilis pada 1 Januari 2027 dengan LSP definition/rename/completion kontekstual/diagnostik tipe, `idn dap`, `idn doc`, registry paket HTTP + checksum, ekstensi VS Code, playground WASM, dan situs statis. Aset rilis memakai nama `idn_3.2.0_*`.

## Rilis v3.1.0

IDN **v3.1.0** dirilis pada 1 Januari 2027 dengan optimasi VM (constant folding), `idn run` default VM dengan opsi `--evaluator`, serta perintah `idn build` untuk binary mandiri. Aset rilis memakai nama `idn_3.1.0_*`.

## Rilis v3.0.0

IDN **v3.0.0** dirilis pada 1 Januari 2027 sebagai rilis mayor: tipe `Bulat` terpisah dari `Angka`, konkurensi `tugas`/`tunggu`/kanal dengan timeout/pembatalan, sinkronisasi data race, dan panduan migrasi v2 ke v3. Aset rilis memakai nama `idn_3.0.0_*`.

## Rilis v2.5.0

IDN **v2.5.0** dirilis pada 1 Januari 2027 dengan anotasi tipe dinamis, `idn cek`, `antarmuka`, anggota statis/privat, `enum`, serta hierarki error dan `tangkap` bertipe. Tidak ada breaking change untuk program v2 yang valid. Aset rilis memakai nama `idn_2.5.0_*`.

## Rilis v2.4.0

IDN **v2.4.0** dirilis pada 1 Januari 2027 dengan pustaka standar baru (`json`, `sistem`, `path`, `berkas` diperluas, `regex`, `http`, `uji`, `kripto`), perintah `idn test`, dukungan argumen program, serta model izin di `stdlib.Config`. Tidak ada breaking change sintaks/semantik v2. Aset rilis memakai nama `idn_2.4.0_*`.

## Rilis v2.3.0

IDN **v2.3.0** dirilis pada 1 Januari 2027 dengan fitur kenyamanan sintaks: operator gabungan, interpolasi teks, parameter default/bernama/variadik, `akhirnya`, `rentang`, destrukturisasi, dan `pilih`/`kasus`. Tidak ada breaking change sintaks/semantik v2. Aset rilis memakai nama `idn_2.3.0_*`.

## Rilis v2.2.0

IDN **v2.2.0** dirilis pada 1 Januari 2027 sebagai rilis fondasi mutu: test konformansi golden, fuzz diferensial evaluator/VM, CI race detector, `govulncheck`, matriks Linux/macOS/Windows, dan gate regresi benchmark `benchstat`. Tidak ada perubahan sintaks atau semantik bahasa. Aset rilis memakai nama `idn_2.2.0_*`.

## Rilis v2.1.0

IDN **v2.1.0** dirilis pada 1 Januari 2027. Rilis patch ini mengoptimalkan VM (sekitar dua kali lebih cepat pada benchmark Fibonacci dengan alokasi lebih rendah), menambahkan sinkronisasi dokumen inkremental dan document symbol pada LSP, serta mendokumentasikan prosedur rilis patch `v2.x`. Aset rilis memakai nama `idn_2.1.0_*`.

## Rilis v2.0.0

IDN **v2.0.0** dirilis pada 31 Desember 2026. Rilis ini menambahkan perintah `idn migrasi [--check]`, fixture dan test kompatibilitas v1, gate `verify-version`, guard tag rilis, panduan migrasi v1 ke v2, contoh kompatibel v2, serta dokumentasi v2. Sintaks bahasa dan skema manifest/lock v1 dipertahankan tanpa breaking change; aset rilis memakai nama `idn_2.0.0_*`.

## Rilis v1.1.2

IDN **v1.1.2** dirilis pada 31 Desember 2026. Rilis ini memperbaiki shortcut installer Windows agar membuka REPL (`idn repl`), serta menambahkan direktori instalasi ke `PATH` sistem secara otomatis dan menghapusnya saat uninstall.

## Rilis v1.1.1

IDN **v1.1.1** dirilis pada 31 Desember 2026. Rilis ini menyinkronkan versi `serverInfo` LSP melalui paket `version/`, menambahkan ikon resmi, installer Windows berbasis Inno Setup (`installer/idn.iss`), dokumentasi instalasi/CLI/package manager, dan contoh mixin, refleksi, serta proyek package manager.

## Rilis v1.1.0

IDN **v1.1.0** dirilis pada 31 Desember 2026. Rilis ini menambahkan mixin kelas (`campur`), modul `refleksi`, bytecode VM (`idn vm`), package manager (`idn paket`), formatter (`idn fmt`), debugger (`idn debug`), dan server LSP (`idn lsp`).

## Rilis v1.0.0

IDN **v1.0.0** dirilis pada 30 Desember 2026. Rilis ini mencakup interpreter lengkap dengan sintaks bahasa Indonesia, OOP dengan pewarisan tunggal, closure, penanganan error, impor modul lokal dan bawaan, pustaka standar, CLI, REPL, contoh program, dokumentasi, test menyeluruh, serta artefak rilis untuk Linux, macOS, dan Windows (amd64 dan arm64).

Lihat `CHANGELOG.md` untuk ringkasan lengkap.

## Lisensi

Apache License 2.0. Lihat `LICENSE`.
