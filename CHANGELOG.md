# Changelog

Semua perubahan penting pada proyek IDN dicatat di berkas ini.

Format mengikuti [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), dan proyek memakai [Semantic Versioning](https://semver.org/).

## [3.3.0] - 2027-01-02

### Ditambahkan

- Flag `--tolak=berkas,jaringan,lingkungan,keluar` (juga bentuk `--tolak nilai`) untuk `run`, `vm`, `eval`, `repl`, `test`, dan `build`; nilai bawaan tetap mengizinkan semua.
- `idn build --tolak=...` menanam kebijakan izin dalam payload `<<IDN_PAYLOAD_V2>>`; binary mandiri menjalankan program dengan izin tersebut; payload V1 lama tetap dibaca dengan izin default.
- Test izin di evaluator dan VM, termasuk pewarisan izin ke tugas, handler HTTP, modul lokal, dan modul paket.

### Diubah (Keamanan)

- Paket dari `http:`/`https:` wajib memiliki `sha256` 64 digit hex; tanpa checksum `pasang` gagal sebelum mengunduh dan pesan error menjelaskan cara menambahkan checksum.
- URL `http://` ditolak secara bawaan, termasuk pengalihan `https://`/`http://` ke `http://`, kecuali dengan `idn paket pasang --izinkan-http`.
- Checksum tidak cocok menghasilkan pesan yang menyertakan perintah `idn paket tambah ... --sha256`.
- Panduan migrasi `docs/migrasi-v2-ke-v3.md` mencatat perubahan paket v3.3.0.
- Versi aplikasi, installer, dan dokumen rilis naik ke `3.3.0`.

## [3.2.1] - 2027-01-02

### Diperbaiki

- Data race dan hasil salah saat `tugas` atau handler HTTP mengakses environment, daftar, peta, field instans, closure bertingkat, dan modul bersama; evaluator dan VM kini memakai satu kunci eksekusi global per program.
- Kunci eksekusi dilepas saat operasi memblokir (`tunggu`, `batalkan`, `kirim`, `terima`, `waktu.tidur`, operasi berkas, HTTP, `masukan`, `cetak`) sehingga tugas dan handler tidak deadlock.
- Setiap handler HTTP mendapat konteks eksekusi sendiri (stack dan posisi error terpisah) dan error handler tidak merusak server.
- Batas ukuran kini menghasilkan error, bukan pemotongan diam-diam: isi permintaan HTTP 16 MiB (status 413), respons HTTP 64 MiB, arsip paket 64 MiB, berkas arsip 64 MiB, total ekstraksi 128 MiB, dan jumlah berkas arsip 4096.
- Server HTTP memakai timeout baca 15 detik, tulis 30 detik, header 5 detik, dan idle 60 detik.

### Diubah

- Versi aplikasi, installer, dan dokumen rilis naik ke `3.2.1`.

## [3.2.0] - 2027-01-01

### Ditambahkan

- LSP `textDocument/definition`, `textDocument/rename`, completion anggota kontekstual, dan diagnostik tipe warning; kapabilitas definition/rename/completion trigger.
- `idn dap`: server Debug Adapter Protocol minimal melalui stdio untuk breakpoint, langkah, stack trace, scopes, variables, continue/next/step/disconnect.
- `idn doc [path...]` untuk mengekstrak komentar dokumentasi deklarasi menjadi Markdown.
- Registry paket HTTP/HTTPS `.tar.gz` dengan verifikasi SHA-256 (`sha256` di manifest, `checksum` opsional di lock) dan `idn paket tambah --sha256`.
- Ekstensi VS Code (`editors/vscode/`), playground WebAssembly (`playground/`, `cmd/idn-playground`), dan situs statis (`site/`).

### Diubah

- Versi aplikasi, installer, dan dokumen rilis naik ke `3.2.0`.

## [3.1.0] - 2027-01-01

### Ditambahkan

- Constant folding bytecode untuk literal numerik/teks dan negasi bebas error; operasi yang dapat error (pembagian/modulus/overflow) tetap dieksekusi saat runtime.
- Perintah `idn build [-o keluaran] <berkas.idn>` menghasilkan binary mandiri berisi payload program yang dijalankan VM.
- `idn run` memakai VM secara default; flag `--evaluator` memilih evaluator; `--vm` tetap diterima.
- Dokumentasi profil performa `docs/performa.md`.

### Diubah

- Versi aplikasi, installer, dan dokumen rilis naik ke `3.1.0`.

## [3.0.0] - 2027-01-01

### Ditambahkan

- Tipe `Bulat` (`int64`) terpisah dari `Angka` (`float64`), literal bulat/desimal, `tipe` `"bulat"`/`"angka"`, `ke_bulat`, dan `KesalahanTimeout`/`KesalahanPembatalan`.
- Konkurensi `tugas`, `tunggu(tugas, detik?)`, `batalkan`, `kanal`, `kirim`, `terima`, dan `tutup` dengan eksekusi evaluator/VM per tugas.
- Sinkronisasi environment/koleksi/modul untuk keamanan data race.
- Panduan migrasi `docs/migrasi-v2-ke-v3.md`.

### Diubah (Breaking)

- Literal bulat menjadi `Bulat`; `/` selalu menghasilkan `Angka`; `%` hanya untuk `Bulat`; indeks daftar/rentang/enum hanya menerima `Bulat`; overflow `int64` menghasilkan error.
- `panjang`, `rentang`, `acak_angka`, `matematika.bulat`, `waktu.sekarang`, status `http`, `cari`, dan nilai integer JSON memakai/menghasilkan `Bulat`.
- Anotasi `Bulat` hanya menerima `Bulat`; anotasi `Angka` menerima `Bulat` dan `Angka`.
- Versi aplikasi, installer, dan dokumen naik ke `3.0.0`.

## [2.5.0] - 2027-01-01

### Ditambahkan

- Anotasi tipe opsional untuk variabel, konstanta, parameter, nilai kembalian, dan field dengan pemeriksaan runtime di evaluator dan VM.
- Perintah `idn cek [path...]` untuk pemeriksaan statis sintaks, anotasi tipe, impor lokal, dan parameter duplikat tanpa mengeksekusi kode.
- `antarmuka` struktural dengan deklarasi metode tanpa badan dan pemeriksaan pemenuhan metode pada anotasi tipe.
- Modifier `statis` dan `privat` untuk metode/field kelas, termasuk `privat statis`; akses privat hanya dari kelas yang sama dan refleksi menyembunyikan anggota privat.
- Tipe `enum` dengan anggota bernama, akses `Enum.ANGGOTA`, `panjang`, indeks, iterasi, dan perbandingan identitas.
- Hierarki kelas error bawaan (`Kesalahan`, `KesalahanTipe`, `KesalahanNilai`, `KesalahanIndex`, `KesalahanArgumen`, `KesalahanIzin`, `KesalahanBerkas`, `KesalahanJaringan`).
- Rantai `tangkap (e: TipeError)` berdasarkan tipe error, termasuk pewarisan kelas error; `e` tetap Teks pesan untuk error bawaan.
- Contoh `examples/tipe_oop.idn` beserta golden konformansi.

### Diperbaiki

- Parser menerima keyword sebagai nama field setelah `.` dan menangani keyword kontekstual `antarmuka`, `enum`, `statis`, `privat`.
- Evaluator dan VM memeriksa anotasi tipe pada deklarasi, assignment, parameter, default, variadik, dan nilai kembalian.
- Formatter menangani anotasi tipe, antarmuka, enum, modifier, dan `tangkap` bertipe secara idempoten.

### Diubah

- Versi aplikasi, installer, dan dokumen rilis naik ke `2.5.0`; tidak ada breaking change sintaks/semantik bahasa maupun skema `idn.toml`/`idn.lock` v1.

## [2.4.0] - 2027-01-01

### Ditambahkan

- Model izin `stdlib.Permissions` untuk berkas, jaringan, lingkungan, dan keluar proses dengan default permisif; pelanggaran menghasilkan error runtime.
- Modul `json` (`urai`, `susun`) dengan urutan kunci objek dipertahankan.
- Modul `sistem` (`argumen`, `lingkungan`, `atur_lingkungan`, `keluar`) serta dukungan argumen program pada `idn run`/`idn vm`; `sistem.keluar(kode)` menghentikan program dan tidak dapat ditangkap.
- Modul `path` (`gabung`, `nama`, `direktori`, `ekstensi`, `absolut`) dan perluasan `berkas` (`tambah`, `hapus`, `baris`, `direktori`).
- Modul `regex` (`cocok`, `cari`, `ganti`, `pisah`).
- Modul `http` (`get`, `post`, `server`) dengan timeout dan pemeriksaan izin jaringan.
- Modul `uji` (`sama`, `tidak_sama`, `benar`, `salah`, `gagal`) dan perintah `idn test [path...]` untuk berkas `*_uji.idn` dengan fungsi `uji_*`.
- Modul `kripto` (`sha256`, `sha512`, `acak`, `acak_angka`) memakai `crypto/rand`.
- Test modul baru, test izin, test `idn test`, dan contoh `examples/pustaka_standar.idn`.
- Akses field setelah `.` menerima keyword sebagai nama field agar fungsi modul seperti `uji.benar` dan `uji.salah` dapat dipanggil.

### Diubah

- CLI `run` dan `vm` menerima argumen setelah path berkas; `eval`, `repl`, dan `debug` meneruskan argumen kosong.
- LSP menambahkan dokumentasi modul/fungsi baru dan completion modul standar.
- Versi aplikasi, installer, dan dokumen rilis naik ke `2.4.0`; tidak ada breaking change sintaks/semantik bahasa maupun skema `idn.toml`/`idn.lock` v1.

## [2.3.0] - 2027-01-01

### Ditambahkan

- Operator assignment gabungan `+=`, `-=`, `*=`, `/=`, dan `%=` untuk variabel, field, dan indeks.
- Interpolasi teks `${...}` pada teks berkutip ganda/tunggal dan backtick dengan literal `\${` untuk teks berkutip.
- Parameter default, argumen bernama `nama = nilai`, dan parameter variadik `...nama`, termasuk untuk metode dan konstruktor `baru`.
- Blok `akhirnya` pada `coba`/`tangkap` yang selalu dijalankan; `kembalikan`, `berhenti`, dan `lanjutkan` di dalamnya ditolak sebagai error sintaks.
- Fungsi bawaan `rentang(awal, akhir, langkah?)` dengan tipe lazy `rentang` yang dapat diiterasi, diindeks, dan diukur dengan `panjang`; `tipe` mengembalikan `rentang`.
- Destrukturisasi daftar (termasuk `...sisa`) dan peta untuk `var`, `tetap`, dan assignment daftar.
- Percabangan `pilih`/`kasus`/`lainnya` dengan perbandingan `==` dan tanpa fallthrough; `pilih`, `kasus`, dan `akhirnya` bersifat keyword kontekstual.
- Test parser, evaluator, VM, formatter, contoh `kenyamanan_sintaks.idn`, dan seed fuzz diferensial untuk seluruh sintaks baru.

### Diperbaiki

- Paritas urutan evaluasi dan posisi error assignment gabungan indeks antara evaluator dan VM.
- Formatter menangani operator gabungan, `...`, interpolasi, postfix indeks, serta pola destrukturisasi peta tanpa merusak sintaks.
- LSP menambahkan dokumentasi keyword/bawaan baru dan document symbol variabel hasil destrukturisasi.

### Diubah

- Versi aplikasi, installer, dan dokumen rilis naik ke `2.3.0`; tidak ada breaking change sintaks/semantik bahasa maupun skema `idn.toml`/`idn.lock` v1.

## [2.2.0] - 2027-01-01

### Ditambahkan

- Test konformansi berbasis golden untuk seluruh contoh, program multi-berkas, paket, serta kasus error sintaks, runtime, `lempar`, impor melingkar, dan batas rekursi; output, pesan error, posisi, jejak pemanggilan, dan exit code dibandingkan antara evaluator dan VM.
- Fuzz diferensial evaluator dan VM dengan input acak deterministik, batas langkah, dan seed regresi untuk setiap perbedaan yang ditemukan.
- Job CI untuk race detector (`go test -race ./...`), `govulncheck` versi terkunci `v1.11.0`, matriks Linux/macOS/Windows, serta gate regresi benchmark `benchstat` minimal 5 sampel dengan ambang 20%.
- Benchmark pemanggilan fungsi, perulangan, daftar, peta, teks, dan metode untuk evaluator dan VM.

### Diubah

- Evaluator dan VM menyediakan `SetMaxSteps` untuk membatasi jumlah langkah eksekusi dan melaporkan error IDN alih-alih menggantung.
- `.gitattributes` menormalkan akhir baris LF dengan pengecualian CRLF untuk skrip Windows.
- Versi aplikasi, installer, dan dokumen rilis naik ke `2.2.0`; tidak ada breaking change sintaks/semantik bahasa maupun skema `idn.toml`/`idn.lock` v1.

### Diperbaiki

- Paritas evaluator dan VM untuk posisi error assignment field/indeks, pemanggilan field, `baru`, literal peta, parent/mixin kelas, pembacaan indeks, dan iterasi `untuk`.

## [2.1.0] - 2026-01-01

### Ditambahkan

- Sinkronisasi dokumen inkremental pada LSP (`textDocumentSync: 2`) dengan konversi posisi UTF-16 dan dukungan penggantian teks penuh.
- `textDocument/documentSymbol` untuk fungsi, kelas, metode, variabel, dan konstanta tingkat atas.
- Prosedur rilis patch `v2.x` di `docs/rilis-patch.md`.
- Test penolakan flag `--kompatibel-v1` pada `idn migrasi`.

### Diubah

- `Environment` memakai daftar binding berurutan dengan indeks nama lazy; environment pemanggilan fungsi dialokasikan sesuai kapasitas parameter.
- VM memakai view slice untuk `popValues` dan menyalin elemen pada `opArray` untuk mencegah aliasing.
- Dokumentasi CLI, arsitektur, instalasi, README, dan CONTRIBUTING diperbarui untuk v2.1.0.
- Versi aplikasi, installer, dan dokumen naik ke `2.1.0`; tidak ada perubahan breaking pada sintaks bahasa maupun skema `idn.toml`/`idn.lock` v1.

### Dioptimalkan

- Benchmark Fibonacci VM memakai sekitar setengah waktu dan alokasi lebih rendah dibanding v2.0.0; evaluator juga membaik karena optimasi `Environment`.

## [2.0.0] - 2026-12-31

### Ditambahkan

- Perintah `idn migrasi [--check] [path...]` untuk memeriksa dan memvalidasi `.idn`, `idn.toml`, dan `idn.lock`; mode `--check` tidak mengubah berkas dan pada v2.0.0 belum ada transformasi wajib.
- Fixture kompatibilitas v1 di `cmd/idn/testdata/v1/` untuk program, modul, manifest, lock, paket, rebuild cache, serta test migrasi dan error.
- Test end-to-end binary untuk `run`, `eval`, `repl`, `vm`, `fmt`, `debug`, `lsp`, `paket`, `migrasi`, `version`, dan skenario error.
- Gate `verify-version`: `TestVersionConsistency`, target Makefile `make verify-version`, dan langkah CI yang memeriksa sinkronisasi versi aplikasi, installer, serta dokumen kunci.
- Panduan migrasi `docs/migrasi-v1-ke-v2.md`, contoh `examples/kompatibel_v2.idn`, dan fixture/kompatibilitas v2.
- Kebijakan kompatibilitas v2 di `docs/bahasa.md`, `docs/paket.md`, `docs/arsitektur.md`, `CONTRIBUTING.md`, dan `AGENTS.md`.

### Diubah

- CI menjalankan `make verify-version` sebelum `go test ./...`.
- Dokumentasi README, tutorial, CLI, instalasi, paket, arsitektur, dan kontribusi diperbarui untuk transisi v1 ke v2.
- Tidak ada perubahan breaking pada sintaks bahasa, modul lokal, maupun skema `idn.toml`/`idn.lock` v1; cache `.idn/paket/` boleh dibangun ulang dan format bytecode/VM internal tidak dijamin kompatibel.

## [1.1.2] - 2026-12-31

### Diperbaiki

- Shortcut Start Menu dan Desktop pada installer Windows kini membuka REPL (`idn repl`), bukan menampilkan bantuan.

### Diubah

- Installer Windows menambahkan direktori instalasi ke `PATH` sistem secara otomatis dan menghapus entri tersebut saat uninstall.
- Versi CLI, LSP, dokumentasi rilis, dan tautan unduhan dinaikkan ke `1.1.2`; test memakai `version.Version` agar tidak perlu mengubah literal versi.

## [1.1.1] - 2026-12-31

### Ditambahkan

- Ikon resmi IDN di `assets/icon.svg`, `assets/icon.png`, dan `assets/icon.ico` dengan warna merah putih dan bendera Indonesia.
- Skrip installer Windows Inno Setup di `installer/idn.iss` beserta job workflow `installer` untuk membangun dan mengunggah `idn_1.1.1_windows_amd64_setup.exe`.
- Integrasi checksum installer ke `checksums.txt` pada GitHub Release.
- Dokumentasi `docs/instalasi.md`, `docs/cli.md`, dan `docs/paket.md`.
- Contoh `examples/mixin.idn`, `examples/refleksi.idn`, proyek `examples/paket/`, dan daftar lengkap di `examples/README.md`.
- Paket Go `version/` sebagai sumber tunggal versi CLI dan LSP.

### Diperbaiki

- `serverInfo.version` pada LSP kini mengikuti versi rilis (`1.1.1`), tidak lagi tertinggal di `1.0.0`.
- Test LSP menambahkan pemeriksaan `serverInfo.name` dan `serverInfo.version`.

### Diubah

- Versi CLI, LSP, dokumentasi rilis, dan tautan unduhan dinaikkan ke `1.1.1`.

## [1.1.0] - 2026-12-31

### Ditambahkan

- Mixin kelas dengan keyword `campur` dan urutan pencarian metode kelas sendiri, mixin, lalu induk.
- Modul bawaan `refleksi` (`nama_kelas`, `metode`, `punya_metode`, `field`, `atur_field`, `panggil`).
- Bytecode VM di `vm/` beserta perintah `idn vm` dan `idn run --vm`.
- Package manager di `paket/` dengan manifest `idn.toml`, lock `idn.lock`, cache `.idn/paket/`, dan perintah `idn paket`.
- Formatter `idn fmt` dengan opsi `--check`.
- Debugger `idn debug` dengan breakpoint, langkah, info jejak, dan hook `Evaluator.SetStepHook`.
- Server LSP `idn lsp` dengan diagnostik sintaks, hover, dan completion.
- Impor paket melalui `RegisterPackageModule` pada evaluator dan VM.

## [1.0.0] - 2026-12-30

### Ditambahkan

- Interpreter IDN tree-walking dengan sintaks bahasa Indonesia.
- Lexer dengan dukungan identifier Unicode, string escape, string backtick multi-baris, komentar `#` dan `//`, serta pelacakan baris/kolom.
- Parser Pratt dan recursive descent untuk statement, ekspresi, kelas, pewarisan, fungsi, metode, perulangan, penanganan error, dan impor.
- Nilai runtime `Angka`, `Teks`, `Boolean`, `Kosong`, `Daftar`, `Peta`, `Fungsi`, `Kelas`, `Instans`, `Modul`, dan `Builtin`.
- `Environment` dengan scope per blok, shadowing, konstanta, dan penolakan deklarasi ulang.
- Evaluator untuk operator, kontrol alur, closure, rekursi, OOP, `diri`, `induk`, `baru`, `coba`/`tangkap`/`lempar`, dan assignment field/indeks.
- Impor modul lokal relatif dengan cache path absolut dan deteksi impor melingkar.
- Stack trace runtime berbahasa Indonesia dan batas kedalaman rekursi/parsing.
- Pustaka bawaan: `cetak`, `masukan`, `panjang`, `tipe`, `ke_teks`, `ke_angka`, `ke_boolean`, fungsi daftar, teks, dan peta.
- Modul bawaan `matematika`, `waktu`, dan `berkas`.
- CLI `run`, `eval`, `repl`, `version`, dan `help`; REPL multi-baris dengan riwayat, perintah `keluar`, dan warna ANSI bersyarat TTY/`NO_COLOR`.
- Contoh program di `examples/` termasuk program multi-berkas `examples/modul/main.idn`.
- Dokumentasi `README.md`, `docs/bahasa.md`, `docs/tutorial.md`, dan `docs/arsitektur.md`.
- Test unit, integrasi, end-to-end, fuzz test lexer/parser, benchmark evaluator, dan CI GitHub Actions.
- Konfigurasi GoReleaser untuk Linux, macOS, dan Windows pada arsitektur amd64 dan arm64.

### Keamanan

- Workflow CI memakai izin minimal `contents: read`.
- Workflow rilis memakai `contents: write` hanya untuk publikasi rilis.

[3.3.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v3.3.0
[3.2.1]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v3.2.1
[3.2.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v3.2.0
[3.1.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v3.1.0
[3.0.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v3.0.0
[2.5.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.5.0
[2.4.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.4.0
[2.3.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.3.0
[2.2.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.2.0
[2.1.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.1.0
[2.0.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.0.0
[1.1.2]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.1.2
[1.1.1]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.1.1
[1.1.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.1.0
[1.0.0]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.0.0
