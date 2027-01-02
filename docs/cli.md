# Referensi CLI IDN v3.3.0

Binary `idn` menyediakan perintah untuk menjalankan program, mengevaluasi kode, debugging, format, VM, LSP, DAP, package manager, test, pemeriksaan statis, build binary mandiri, dokumentasi, dan REPL.

```text
Penggunaan: idn <run|eval|repl|vm|fmt|debug|lsp|dap|paket|migrasi|test|cek|build|doc|version> [argumen]
```

`idn help`, `idn --help`, `idn -h`, dan `idn bantuan` menampilkan ringkasan. `idn version`, `idn --version`, dan `idn -v` menampilkan `IDN v3.3.0`.

Warna ANSI pada error (merah) dan hasil (hijau) hanya aktif jika stream tujuan adalah TTY dan variabel lingkungan `NO_COLOR` tidak diset. Error dan kesalahan penggunaan menghasilkan exit code non-nol.

## `run`

```bash
idn run program.idn
idn run program.idn argumen1 argumen2
idn run --vm program.idn
idn run --tolak=berkas,jaringan program.idn
```

Menjalankan berkas `.idn` dengan VM bytecode secara default. Opsi `--evaluator` memakai evaluator tree-walking; `--vm` tetap diterima sebagai alias eksplisit. Flag `--tolak=berkas,jaringan,lingkungan,keluar` (atau `--tolak nilai`) menolak izin yang disebut; tanpa flag semua izin diizinkan. Argumen setelah path berkas diteruskan ke `sistem.argumen()`; argumen untuk `eval`, `repl`, dan `debug` kosong.

- `idn run` membaca berkas, mem-parse, lalu mengevaluasi.
- Error baca berkas, sintaks, atau runtime ditulis ke stderr dan exit code `1`.
- Program tanpa `kembalikan` di tingkat atas selesai dengan exit code `0`.
- Package manager proyek otomatis dideteksi dengan mencari `idn.toml` dari direktori berkas ke atas; `idn.lock` dan `.idn/paket/` dipakai untuk `impor "nama_paket"`.

## `eval`

```bash
idn eval "1 + 2 * 3"
idn eval 'cetak("halo")'
idn eval --tolak=lingkungan "impor \"sistem\"\nsistem.lingkungan(\"X\")"
```

Mengevaluasi satu potong kode. Argumen harus satu string. Mendukung `--tolak=...`. Hasil yang bukan `kosong` ditampilkan ke stdout; `kosong` tidak ditampilkan. Error menghasilkan exit code `1`.

## `repl`

```bash
idn repl
idn repl --tolak=jaringan
```

Prompt `idn> ` dan lanjutan `...> `. Parser menjadi penentu input lengkap: jika error berisi `akhir berkas`, REPL meminta baris lanjutan.

Perintah REPL:

| Perintah | Fungsi |
|---|---|
| `keluar`, `exit`, `quit` | Keluar dari REPL |
| `riwayat` | Menampilkan riwayat input |
| `ulang N` | Menjalankan ulang input riwayat nomor `N` |
| `bantuan`, `help` | Menampilkan bantuan |

Riwayat disimpan in-memory. Error ditampilkan tanpa menghentikan sesi.

## `vm`

```bash
idn vm program.idn
idn vm program.idn argumen1 argumen2
idn vm --tolak=berkas program.idn
```

Menjalankan berkas dengan bytecode VM. Mendukung `--tolak=...`. Argumen setelah path diteruskan ke `sistem.argumen()`. Mendukung literal, operator, kontrol alur, fungsi/closures, kelas, mixin, refleksi, error, impor lokal/paket, dan modul bawaan. Format error dan stack trace sama dengan evaluator.

## `fmt`

```bash
idn fmt program.idn
idn fmt --check program.idn
idn fmt --check a.idn b.idn
idn fmt < program.idn
cat program.idn | idn fmt --check
```

- Tanpa berkas, membaca stdin dan menulis hasil ke stdout.
- Dengan berkas, menulis ulang berkas di tempat (in-place) dengan mode berkas yang dipertahankan.
- `--check` atau `-c` tidak menulis; menampilkan nama berkas yang belum terformat ke stdout dan keluar dengan kode `1` jika ada yang belum terformat.
- `--help` atau `-h` menampilkan bantuan formatter.
- Format kanonik: indentasi empat spasi, normalisasi spasi operator, penghapusan titik koma, komentar dan baris kosong dipertahankan.

## `debug`

```bash
idn debug program.idn
```

Menjalankan program dengan debugger interaktif. Debugger berhenti sebelum statement pertama dan pada setiap statement saat mode langkah aktif.

Perintah debugger:

| Perintah | Fungsi |
|---|---|
| `langkah`, `s`, `n`, `next` | Lanjut ke statement berikutnya |
| `lanjut`, `c`, `continue` | Lanjut sampai breakpoint atau program selesai |
| `b <baris>`, `break <baris>`, `breakpoint <baris>` | Pasang breakpoint pada baris |
| `hapus <baris>`, `delete <baris>` | Hapus breakpoint |
| `info`, `i` | Tampilkan jejak pemanggilan dan daftar breakpoint |
| `bantuan`, `h`, `help` | Tampilkan bantuan |
| `keluar`, `q`, `quit` | Hentikan sesi debug |

Menekan Enter tanpa perintah mengulang perintah terakhir; jika belum ada, menjalankan `langkah`. Stdin dibagi per baris antara perintah debugger dan `masukan` program sehingga keduanya tidak saling merebut input.

## `lsp`

```bash
idn lsp
```

Menjalankan server Language Server Protocol melalui stdin/stdout dengan framing `Content-Length`. Kemampuan:

- Sinkronisasi dokumen inkremental (`textDocumentSync: 2`) dengan rentang posisi UTF-16 dan dukungan penggantian penuh.
- Diagnostik sintaks melalui `textDocument/publishDiagnostics`.
- Hover untuk keyword dan fungsi bawaan.
- Completion untuk keyword dan fungsi bawaan.
- `textDocument/documentSymbol` untuk fungsi, kelas, metode, variabel, dan konstanta di tingkat atas.
- `initialize` melaporkan `serverInfo: {"name":"idn-lsp","version":"3.3.0"}`.

## `paket`

```bash
idn paket init
idn paket tambah <nama> <sumber> [versi] [--sha256 <hex>]
idn paket hapus <nama>
idn paket daftar
idn paket pasang [--izinkan-http]
idn paket help
```

`<sumber>` harus diawali `path:`, `git:`, `http:`, atau `https:`. Paket URL wajib memiliki `sha256` 64 digit hex; `http://` dan pengalihan ke `http://` ditolak kecuali `--izinkan-http`. Lihat `docs/paket.md` untuk format manifest, lock, cache, dan alur lengkap.

## `migrasi`

```bash
idn migrasi --check .
idn migrasi .
idn migrasi --check main.idn idn.toml
```

Memeriksa dan memigrasikan berkas `.idn`, `idn.toml`, dan `idn.lock` ke format IDN v2. Tanpa path, direktori kerja saat ini diperiksa secara rekursif; direktori `.git`, `.idn`, dan `vendor` dilewati.

- `--check` atau `-c` hanya memeriksa dan tidak mengubah berkas.
- Untuk migrasi v2 ke v3, laporan menyertakan baris `potensi v3:` untuk pola rawan (`%`, `tipe(...) == "angka"`, `ke_angka`, `matematika.bulat`); lihat [`docs/migrasi-v2-ke-v3.md`](migrasi-v2-ke-v3.md).
- Untuk IDN v3.3.0, skema `idn.toml`/`idn.lock` dan sintaks bahasa masih kompatibel dengan v1.1.x, sehingga belum ada transformasi wajib; perintah melaporkan berkas yang kompatibel atau error sintaks/manifest/lock.
- Berkas yang tidak didukung atau error validasi menghasilkan exit code `1`.
- Perintah dapat dijalankan berulang (idempoten); pada v3.3.0 tidak ada transformasi wajib sehingga laporan menunjukkan `0 diubah`.
- Lihat [`docs/migrasi-v1-ke-v2.md`](migrasi-v1-ke-v2.md) untuk langkah migrasi lengkap, matriks kompatibilitas, dan daftar versi komponen.

## `test`

```bash
idn test
idn test folder
idn test contoh_uji.idn
idn test --tolak=lingkungan folder
```

Menjalankan test IDN dengan evaluator. Tanpa path, direktori kerja saat ini dipindai rekursif; direktori `.git`, `.idn`, dan `vendor` dilewati. Berkas uji di direktori adalah `*_uji.idn`; berkas `.idn` yang diberikan eksplisit juga dijalankan. Setiap berkas dijalankan di environment terisolasi dan setiap fungsi tingkat atas berawalan `uji_` yang dapat dipanggil tanpa argumen dijalankan sebagai test.

- Test lulus dicetak `lulus: <berkas>::<fungsi>`; kegagalan dicetak `gagal: ...` dengan pesan error.
- Ringkasan dicetak `Lulus: N, Gagal: M`.
- Exit code `0` jika semua lulus; `1` jika ada kegagalan, error baca/parse, atau tidak ada berkas uji.
- Modul `uji` menyediakan `sama`, `tidak_sama`, `benar`, `salah`, dan `gagal`.

## `doc`

```bash
idn doc program.idn
idn doc folder
```

Mengekstrak komentar `#`/`//` tepat sebelum deklarasi tingkat atas (fungsi, kelas, metode, variabel, konstanta, antarmuka, enum) menjadi Markdown ke stdout. Tanpa path, direktori kerja dipindai rekursif (`.git`, `.idn`, `vendor` dilewati).

## `dap`

```bash
idn dap
```

Server Debug Adapter Protocol melalui stdio (framing `Content-Length`). Mendukung `initialize`, `launch` (path program), `setBreakpoints`, `configurationDone`, `threads`, `stackTrace`, `scopes`, `variables`, `continue`, `next`, `stepIn`, `stepOut`, `disconnect`, dan `terminate`; eksekusi memakai evaluator dan breakpoint/langkah per statement.

## `build`

```bash
idn build program.idn
idn build -o program program.idn
idn build --tolak=berkas,jaringan -o program program.idn
```

Membuat binary mandiri dari berkas `.idn` dengan menyematkan payload program ke salinan binary `idn`; saat dijalankan, binary menjalankan program dengan VM dan meneruskan argumen CLI ke `sistem.argumen()`. Keluaran default adalah nama berkas tanpa ekstensi di direktori kerja. Opsi `--tolak=...` menanam kebijakan izin ke payload V2; tanpa `--tolak`, binary memakai izin bawaan (mengizinkan semua). Binary hasil build tidak menerima `--tolak` saat runtime; argumen diteruskan ke program.

## `cek`

```bash
idn cek program.idn
idn cek folder
```

Memeriksa berkas `.idn` secara statis tanpa mengeksekusi kode: sintaks, anotasi tipe yang tidak dikenal, impor lokal, dan parameter duplikat. Tanpa path, direktori kerja saat ini dipindai rekursif; direktori `.git`, `.idn`, dan `vendor` dilewati. Setiap kesalahan dicetak sebagai `Kesalahan Statis pada <berkas> baris X, kolom Y:` dan ringkasan `Diperiksa: N berkas, Kesalahan: M`; exit code `0` bila tidak ada kesalahan, `1` bila ada kesalahan atau berkas tidak ditemukan.

## Exit Code

| Kode | Arti |
|---|---|
| `0` | Berhasil |
| `1` | Kesalahan penggunaan, berkas tidak ditemukan, error sintaks/runtime, check format gagal, error LSP/paket, validasi migrasi gagal, test IDN gagal, atau pemeriksaan `idn cek` gagal |
| `0..255` | Nilai `sistem.keluar(kode)` yang menghentikan program tanpa mencetak error |
