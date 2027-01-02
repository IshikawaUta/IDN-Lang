# Referensi Bahasa IDN

Dokumen ini menjelaskan sintaks, keyword, operator, tipe, semantik, dan keputusan desain interpreter IDN.

## Kompatibilitas Versi 2

Sintaks dan semantik dalam dokumen ini berlaku untuk IDN v1.x dan v2.x hingga v3.3.0. Rilis v2.3.0–v2.5.0 aditif; v3.0.0 membawa breaking change angka dan konkurensi; v3.1.0 menambah optimasi VM, default VM pada `idn run`, dan `idn build`; v3.2.1 memperkuat keamanan konkurensi dan batas ukuran; v3.3.0 menambah izin akses dari CLI dan verifikasi paket URL; program dan modul lokal v1.1.x yang kompatibel tetap berjalan tanpa perubahan. Fitur bahasa baru yang bersifat breaking ditunda sampai keputusan terpisah dan harus didokumentasikan di `docs/migrasi-v1-ke-v2.md`.

Panduan transisi tersedia di [`docs/migrasi-v1-ke-v2.md`](migrasi-v1-ke-v2.md) dan [`docs/migrasi-v2-ke-v3.md`](migrasi-v2-ke-v3.md). Tidak ada dual-runtime atau flag `--kompatibel-v1`; v3.3.0 adalah rilis aktif yang dipakai runtime default.

## 1. Berkas dan Komentar

Berkas sumber IDN berekstensi `.idn`. Komentar satu baris diawali `#` atau `//` dan berlaku sampai akhir baris.

```idn
# komentar
// komentar lain
cetak("halo")
```

Titik koma bersifat opsional. Baris baru memisahkan pernyataan. `(` atau `[` di awal baris baru **tidak** melanjutkan ekspresi sebelumnya; operator biner di awal baris baru melanjutkan ekspresi.

## 2. Keyword

```text
var tetap fungsi kembalikan jika lainnya selama untuk dalam
berhenti lanjutkan kelas induk campur baru diri coba tangkap lempar
impor benar salah kosong
```

Keyword tersebut tidak dapat dipakai sebagai nama variabel, fungsi, parameter, kelas, atau modul.

Mulai v2.3.0 ada keyword kontekstual `pilih`, `kasus`, dan `akhirnya`. Mulai v2.5.0 ada keyword kontekstual `antarmuka`, `enum`, `statis`, dan `privat`. Ketiganya tetap dapat dipakai sebagai identifier di luar posisi sintaksisnya; `lainnya` tetap keyword yang sudah ada dan dipakai sebagai cabang `pilih`. `rentang` adalah fungsi bawaan, bukan keyword.

## 3. Literal dan Tipe

- Angka: `Bulat` (`int64`) untuk literal tanpa titik dan `Angka` (`float64`) untuk literal dengan titik. `/` selalu menghasilkan `Angka`; `%` hanya `Bulat`; overflow menghasilkan error. `2.0` ditampilkan `2`.
- Teks: kutip ganda `"..."` atau tunggal `'...'` dengan escape `\n`, `\t`, `\r`, `\\`, `\"`, `\'`, dan `\$`. Escape lain menghasilkan error. Backtick `` `...` `` menghasilkan teks mentah multi-baris tanpa escape.
- Interpolasi teks: `${ekspresi}` di dalam teks berkutip ganda/tunggal dan backtick dievaluasi lalu dikonversi dengan aturan `ke_teks`. Pada teks berkutip, `${` selalu memulai interpolasi dan literal `${` ditulis `\${`; interpolasi yang tidak ditutup atau ekspresinya tidak valid menghasilkan error sintaks. Pada backtick, hanya `${` yang diikuti ekspresi valid yang diinterpolasi; `${` lain dianggap teks literal.
- Boolean: `benar`, `salah`.
- Kosong: `kosong`.
- Daftar: `[1, 2, 3]`. Koma di akhir diperbolehkan.
- Peta: `{"a": 1, 2: "dua"}`. Kunci berupa Teks, Angka, atau Boolean. Koma di akhir diperbolehkan. Urutan penyisipan dipertahankan.
- Rentang: `rentang(awal, akhir, langkah?)` menghasilkan tipe lazy `rentang` yang dapat diiterasi, diindeks, dan diukur dengan `panjang`.
- Fungsi: `fungsi nama(a, b) { ... }` atau anonim `fungsi(a) { ... }`.

`{` di awal pernyataan dibaca sebagai blok, bukan literal peta. Untuk memakai peta sebagai ekspresi di awal pernyataan, gunakan kurung atau inisialisasi variabel.

```idn
var p = {"a": 1}
# blok, bukan peta:
{
    cetak("di dalam blok")
}
```

### Truthiness

Hanya `salah` dan `kosong` yang bernilai salah. Angka `0`, teks kosong, daftar kosong, dan peta kosong bernilai benar.

### Tampilan Nilai

`cetak` dan `ke_teks` memakai tampilan yang sama:

```text
benar
salah
kosong
[1, "a"]
{"a": 1}
<instans Nama>
```

Teks pada level atas ditampilkan tanpa kutip; teks di dalam daftar/peta ditampilkan dengan kutip dan escape. Struktur yang merujuk dirinya sendiri ditolak saat diformat dengan error IDN.

## 4. Operator

Presedensi dari terendah ke tertinggi:

| Level | Operator | Keterangan |
|---|---|---|
| 1 | `||` | short-circuit, menghasilkan Boolean |
| 2 | `&&` | short-circuit, menghasilkan Boolean |
| 3 | `==`, `!=` | kesamaan nilai atau referensi |
| 4 | `<`, `>`, `<=`, `>=` | sesama Angka atau sesama Teks |
| 5 | `+`, `-` | `+` untuk Angka, Teks, atau Daftar |
| 6 | `*`, `/`, `%` | khusus Angka |
| 7 | `!`, `-` | unary |
| 8 | `(...)`, `[...]`, `.` | pemanggilan, indeks, field |

Operator biner asosiatif kiri. Assignment adalah statement, bukan ekspresi. Mulai v2.3.0, `+=`, `-=`, `*=`, `/=`, dan `%=` didukung sebagai statement assignment gabungan untuk variabel, field, dan indeks; `++` dan `--` tetap tidak didukung. Target assignment gabungan dievaluasi sekali dan aturan tipe serta error mengikuti operator binernya.

- `+` pada Daftar menghasilkan daftar baru hasil penggabungan.
- `%` mengikuti `math.Mod`, sehingga `5.5 % 2` menghasilkan `1.5`.
- Pembagian atau modulus dengan nol menghasilkan error runtime.
- `==` dan `!=` membandingkan nilai untuk Angka, Teks, Boolean, Kosong; untuk tipe lainnya membandingkan referensi.

## 5. Variabel, Konstanta, dan Scope

```idn
var x = 1
tetap pi = 3.14
```

- Scope berlaku per blok. Shadowing diperbolehkan, termasuk terhadap fungsi bawaan.
- Deklarasi ulang dalam scope yang sama menghasilkan error.
- Assignment ke variabel yang belum dideklarasikan menghasilkan error.
- Assignment ke konstanta menghasilkan error.
- Isi daftar atau peta yang disimpan sebagai konstanta tetap dapat diubah.

## 6. Fungsi

```idn
fungsi tambah(a, b = 1) {
    kembalikan a + b
}

fungsi sapa(nama, sapaan = "Halo", ...sisa) {
    kembalikan sapaan + " " + nama
}

var kuadrat = fungsi(x) {
    kembalikan x * x
}

cetak(tambah(2))
cetak(sapa("Ani", sapaan = "Pagi"))
```

- Jumlah argumen harus sesuai dengan parameter wajib dan opsional. Parameter variadik `...nama` harus menjadi parameter terakhir dan menampung sisa argumen sebagai Daftar.
- Parameter default dievaluasi saat fungsi dipanggil, di scope pemanggilan, dan hanya jika argumen tidak diberikan.
- Parameter wajib tidak boleh berada setelah parameter default; parameter setelah parameter variadik ditolak.
- Argumen posisi mendahului argumen bernama `nama = nilai`; argumen bernama tidak boleh duplikat atau menyebut parameter yang tidak ada. Argumen bernama juga berlaku untuk metode dan `baru Kelas(...)`.
- Argumen dievaluasi dari kiri ke kanan.
- Daftar, peta, dan instans diteruskan sebagai referensi.
- Fungsi tanpa `kembalikan` menghasilkan `kosong`.
- `kembalikan` tanpa nilai pada baris yang sama menghasilkan `kosong`.
- Closure menangkap environment tempat fungsi dibuat.

## 7. Percabangan dan Perulangan

```idn
jika x > 0 {
    cetak("positif")
} lainnya jika x == 0 {
    cetak("nol")
} lainnya {
    cetak("negatif")
}
```

```idn
selama x < 10 {
    x = x + 1
}

untuk item dalam koleksi {
    cetak(item)
}
```

Percabangan `pilih`/`kasus`/`lainnya`:

```idn
pilih nilai {
kasus 1, 2 {
    cetak("satu atau dua")
}
kasus 3 {
    cetak("tiga")
}
lainnya {
    cetak("lain")
}
}
```

- `pilih` mengevaluasi nilai sekali lalu membandingkan dengan setiap nilai `kasus` memakai aturan `==`.
- Setiap `kasus` menerima satu atau lebih ekspresi dipisah koma; `lainnya` opsional dan harus terakhir. Tidak ada fallthrough; hanya satu blok yang dijalankan.
- `pilih` adalah statement, bukan ekspresi. `berhenti`/`lanjutkan` di dalamnya hanya berlaku jika `pilih` berada di dalam perulangan.

- `untuk` pada daftar mengiterasi elemen, pada peta mengiterasi kunci sesuai urutan penyisipan, pada teks mengiterasi karakter Unicode, dan pada rentang mengiterasi angka secara lazy.
- Setiap iterasi `untuk` membuat variabel baru sehingga closure menangkap nilai iterasinya.
- Iterasi memakai snapshot koleksi; perubahan koleksi saat iterasi tidak memengaruhi iterasi yang sedang berjalan.
- `berhenti` dan `lanjutkan` hanya berlaku di dalam perulangan.
- `kembalikan` hanya berlaku di dalam fungsi.

## 7.1 Destrukturisasi

```idn
var [a, b] = [1, 2]
var [x, ...sisa] = [1, 2, 3]
var {"nama": nama, "umur": umur} = p
[a, b] = [3, 4]
```

- Destrukturisasi berlaku untuk `var`, `tetap`, dan assignment daftar.
- Pola daftar tanpa `...` membutuhkan jumlah elemen sama; dengan `...nama` menerima elemen sisa sebagai Daftar baru.
- Pola peta mengambil kunci yang disebutkan; kunci yang hilang menghasilkan error runtime dan kunci tambahan diabaikan.
- Fase 23 mendukung pola satu tingkat tanpa default; pola bersarang dan default ditunda.
- Aturan scope, deklarasi ulang, dan konstanta tetap mengikuti aturan variabel.

## 8. Daftar dan Peta

Indeks daftar dimulai dari 0. Indeks di luar batas, indeks pecahan, atau kunci peta yang tidak ada menghasilkan error runtime.

```idn
var d = [1, 2, 3]
d[1] = 20
cetak(d[1])

var p = {"a": 1}
p["b"] = 2
cetak(p["a"])
```

Kunci peta harus Teks, Angka, atau Boolean. `kunci`, `nilai`, dan `untuk` mempertahankan urutan penyisipan.

## 9. Kelas dan Pewarisan

```idn
kelas Anak induk Induk {
    fungsi init(n) {
        induk.init(n)
    }

    fungsi nama() {
        kembalikan "anak:" + diri.n
    }
}
```

- Pewarisan tunggal.
- `baru Kelas(args)` mengalokasikan instans lalu memanggil `init(args)` jika ada.
- Jika kelas tidak memiliki `init`, argumen harus kosong.
- Nilai kembalian `init` diabaikan.
- Field instans dibuat melalui `diri.nama = nilai`.
- Akses field mencari field instans, lalu metode di rantai induk.
- Metode yang diambil sebagai nilai tetap terikat pada `diri`.
- `diri` hanya berlaku di dalam metode.
- `induk` hanya berlaku di dalam metode kelas yang memiliki induk.
- `induk.nama(args)` memanggil metode induk pada `diri` yang sama.

### Mixin

```idn
kelas Sapa {
    fungsi sapa() {
        kembalikan "halo"
    }
}

kelas Orang campur Sapa {
    fungsi halo(nama) {
        kembalikan diri.sapa() + " " + nama
    }
}
```

- `campur` diletakkan setelah `induk` (jika ada) dan menerima satu atau lebih nama kelas dipisah koma.
- Pencarian metode: metode kelas sendiri, lalu mixin sesuai urutan penulisan, lalu rantai kelas induk.
- Metode mixin di-bind ke `diri` instans yang sama. Mixin tidak menyalin field.
- Nama mixin harus merujuk kelas yang sudah dideklarasikan; nilai non-kelas menghasilkan error.

## 10. Error

```idn
coba {
    lempar "gagal"
} tangkap (e) {
    cetak(e)
}
```

- `lempar nilai` melempar nilai apa pun.
- Untuk error runtime bawaan, `e` berisi Teks pesan error.
- Untuk `lempar`, `e` berisi nilai yang dilempar.
- `lempar` yang tidak ditangkap menghentikan program dengan error runtime.
- Mulai v2.5.0, `tangkap` dapat memeriksa tipe error: `tangkap (e: TipeError)`. Rantai `tangkap` dicocokkan berurutan; `tangkap (e)` tanpa tipe cocok untuk semua error. Untuk error runtime bawaan `e` tetap Teks pesan; untuk `lempar` nilai, `e` adalah nilai yang dilempar. Nilai `lempar` yang bukan instans kelas error hanya cocok dengan `tangkap` tanpa tipe.
- Mulai v2.3.0, `coba` dapat memiliki blok `akhirnya` setelah `tangkap` atau tanpa `tangkap`. `akhirnya` selalu dijalankan saat blok `coba`/`tangkap` selesai, termasuk saat normal, `kembalikan`, `berhenti`, `lanjutkan`, atau error; error di `akhirnya` menggantikan error sebelumnya. `kembalikan`, `berhenti`, dan `lanjutkan` di dalam `akhirnya` ditolak sebagai error sintaks. Minimal satu dari `tangkap` atau `akhirnya` harus ada.

Format error sintaks:

```text
Kesalahan Sintaks pada main.idn baris 12, kolom 5:
  diharapkan ')' tetapi menemukan '}'
```

Format error runtime:

```text
Kesalahan Runtime pada titik.idn baris 8, kolom 12:
  tidak dapat memanggil metode 'jarak' pada nilai bertipe Teks
Jejak pemanggilan:
  di metode Titik.hitung (titik.idn:8)
  di program utama (main.idn:20)
```

## 11. Impor

```idn
impor "matematika"
impor "./bantu"
```

- Modul bawaan: `matematika`, `waktu`, `berkas`, `refleksi`, `json`, `sistem`, `path`, `regex`, `http`, `uji`, `kripto`.
- Modul lokal diawali `./` atau `../`, relatif terhadap berkas yang mengimpor.
- Nama modul lokal adalah nama berkas tanpa ekstensi dan harus identifier valid.
- Semua definisi tingkat atas modul diekspor dan diakses dengan `nama_modul.nama`.
- Modul di-cache berdasarkan path absolut.
- Impor melingkar menghasilkan error.
- `impor` hanya boleh di tingkat atas.
- Impor dengan nama modul yang sama di scope yang sama menghasilkan error deklarasi ulang.
- Paket dari package manager diimpor dengan `impor "nama_paket"` setelah `idn paket pasang`. Package manager membaca `idn.toml`, menulis `idn.lock`, dan memasang dependensi ke `.idn/paket/`.

## 12. Fungsi Bawaan

Kontrak fungsi dan modul bawaan di bagian ini dipertahankan dan diperluas pada IDN v2.4.0 dan v2.5.0.

### Umum

- `cetak(...)` - mencetak argumen dipisah spasi dan diakhiri baris baru; menghasilkan `kosong`.
- `masukan(prompt)` - membaca satu baris; prompt opsional bertipe Teks. Menghasilkan Teks atau `kosong` saat EOF.
- `panjang(x)` - panjang karakter Unicode Teks, elemen Daftar, entri Peta, atau jumlah elemen Rentang.
- `tipe(x)` - nama tipe: `angka`, `teks`, `boolean`, `kosong`, `daftar`, `peta`, `rentang`, `fungsi`, `kelas`, `instans`, `modul`.
- `rentang(awal, akhir, langkah?)` - membuat tipe lazy `rentang`; `langkah` default 1 dan tidak boleh 0; arah langkah harus sesuai `awal` dan `akhir`. Rentang dapat diiterasi, diindeks, dan diukur dengan `panjang`; `ke_teks` menampilkan `<rentang awal..akhir>`. `petakan`/`saring` atas rentang menghasilkan Daftar.
- `ke_teks(x)` - format tampilan nilai.
- `ke_angka(x)` - Angka; Teks parsial desimal; Boolean menjadi 1/0. Teks tidak valid menghasilkan error.
- `ke_boolean(x)` - mengikuti aturan truthiness.

### Daftar

- `tambah(d, x)` - menambah elemen di akhir; mengubah daftar asli dan mengembalikan daftar.
- `hapus(d, i)` - menghapus elemen indeks `i`; mengembalikan elemen yang dihapus.
- `sisip(d, i, x)` - menyisipkan di posisi `i`; mengubah daftar asli dan mengembalikan daftar.
- `urutkan(d)` - mengurutkan daftar berisi semua Angka atau semua Teks; mengembalikan daftar.
- `balik(d)` - membalik urutan; mengembalikan daftar.
- `petakan(d, f)` - menghasilkan daftar baru hasil pemetaan.
- `saring(d, f)` - menghasilkan daftar baru berisi elemen yang `f`-nya truthy.

### Teks

- `pisah(t, pemisah)` - memecah teks menjadi Daftar Teks.
- `gabung(d, pemisah)` - menggabungkan Daftar Teks.
- `potong(t, awal, akhir)` - potongan berdasarkan indeks karakter Unicode; `akhir` tidak disertakan.
- `besar(t)` - huruf besar.
- `kecil(t)` - huruf kecil.
- `ganti(t, lama, baru)` - mengganti semua kemunculan.
- `cari(t, sub)` - indeks karakter pertama atau `-1`.

### Peta

- `kunci(p)` - Daftar kunci sesuai urutan penyisipan.
- `nilai(p)` - Daftar nilai sesuai urutan penyisipan.
- `punya(p, k)` - Boolean apakah kunci ada.

### Modul `matematika`

- `akar(x)`, `pangkat(x, y)`, `bulat(x)`, `acak()`, dan konstanta `pi`.
- `acak()` menghasilkan angka 0 sampai kurang dari 1.
- `akar` bilangan negatif menghasilkan error.

### Modul `waktu`

- `sekarang()` - Unix timestamp dalam detik.
- `tidur(detik)` - menunda eksekusi.
- `format(timestamp, pola)` - placeholder `YYYY`, `MM`, `DD`, `HH`, `mm`, `ss` dalam zona waktu lokal.

### Modul `berkas`

- `baca(path)` - membaca isi berkas.
- `tulis(path, isi)` - menimpa berkas.
- `ada(path)` - Boolean keberadaan berkas.
- Path relatif dihitung dari direktori kerja.

### Modul `refleksi`

- `nama_kelas(instans)` - nama kelas instans.
- `metode(instans)` - Daftar nama metode (termasuk mixin dan induk), terurut.
- `punya_metode(instans, nama)` - Boolean keberadaan metode.
- `field(instans)` - Daftar nama field instans, terurut.
- `atur_field(instans, nama, nilai)` - mengatur field; nama tidak boleh kosong.
- `panggil(instans, nama, ...nilai)` - memanggil metode dengan argumen tambahan.

### Modul `json`

- `json.urai(teks)` - mengurai JSON menjadi nilai IDN: objek menjadi `Peta` dengan urutan kunci dipertahankan, array menjadi `Daftar`, string `Teks`, angka `Angka`, boolean `Boolean`, dan `null` `Kosong`.
- `json.susun(nilai)` - menyusun nilai menjadi Teks JSON ringkas; kunci `Peta` harus Teks; nilai yang tidak dapat disusun (fungsi, modul, instans, siklus, angka tidak valid) menghasilkan error.
- JSON tidak valid atau data tambahan setelah nilai menghasilkan error.

### Modul `sistem`

- `sistem.argumen()` - `Daftar` Teks argumen program setelah path berkas pada `idn run`/`idn vm`; kosong untuk `eval`/`repl`/`debug`.
- `sistem.lingkungan(nama)` - Teks nilai variabel lingkungan atau `kosong`.
- `sistem.atur_lingkungan(nama, nilai)` - mengatur variabel lingkungan; menghasilkan `kosong`.
- `sistem.keluar(kode)` - menghentikan program dengan exit code `0..255`; tidak dapat ditangkap `coba`/`tangkap`.

### Modul `path` dan perluasan `berkas`

- `path.gabung(a, b, ...)`, `path.nama(path)`, `path.direktori(path)`, `path.ekstensi(path)`, `path.absolut(path)` - operasi string path memakai aturan sistem operasi.
- `berkas.tambah(path, isi)` - menambahkan isi ke akhir berkas (membuat berkas jika belum ada).
- `berkas.hapus(path)` - menghapus berkas.
- `berkas.baris(path)` - `Daftar` Teks per baris tanpa newline; baris kosong dipertahankan.
- `berkas.direktori(path)` - `Daftar` Teks nama entri direktori terurut.
- Semua fungsi `berkas` tunduk izin `berkas`.

### Modul `regex`

- `regex.cocok(pola, teks)` - Boolean apakah pola ditemukan.
- `regex.cari(pola, teks)` - Teks kecocokan pertama atau `kosong`.
- `regex.ganti(pola, teks, pengganti)` - mengganti semua kecocokan.
- `regex.pisah(pola, teks)` - `Daftar` Teks hasil pemisahan.
- Sintaks mengikuti regexp Go; pola tidak valid menghasilkan error.

### Modul `http`

- `http.get(url, timeout?)` dan `http.post(url, isi, timeout?)` - mengembalikan `Peta` `{"status": Angka, "isi": Teks}`; `timeout` dalam detik, default 10 dan harus positif.
- `http.server(port, handler)` - server HTTP sederhana yang blocking; `handler` menerima `Peta` `{"metode", "path", "isi"}` dan mengembalikan Teks atau `Peta` `{"status", "isi"}`.
- Error jaringan/timeout dan port tidak valid menghasilkan error; semua akses tunduk izin `jaringan`.

### Modul `uji`

- `uji.sama(aktual, harapan)`, `uji.tidak_sama(aktual, harapan)`, `uji.benar(kondisi)`, `uji.salah(kondisi)`, dan `uji.gagal(pesan)` - asersi; kegagalan menghasilkan error `asersi gagal: ...`.
- Perintah `idn test` menjalankan fungsi berawalan `uji_` pada berkas `*_uji.idn`.

### Modul `kripto`

- `kripto.sha256(teks)` dan `kripto.sha512(teks)` - hash dalam Teks hex huruf kecil.
- `kripto.acak(banyak)` - Teks hex berisi `banyak` byte acak aman.
- `kripto.acak_angka(maks)` - Angka bulat acak seragam `0..maks-1`.
- Sumber acak memakai `crypto/rand`; kegagalan sumber acak menghasilkan error.

### Izin Akses

`stdlib.Config.Permissions` dapat membatasi akses `Berkas`, `Jaringan`, `Lingkungan`, dan `Keluar`. Nilai `nil` (default CLI) mengizinkan semuanya agar program lama tetap berjalan. Pelanggaran izin menghasilkan error runtime `akses <jenis> tidak diizinkan oleh kebijakan izin`; `sistem.keluar` yang diizinkan tidak dapat ditangkap.

Sejak v3.3.0, pengguna CLI dapat menolak izin dengan `--tolak=berkas,jaringan,lingkungan,keluar` (atau `--tolak nilai`) pada `run`, `vm`, `eval`, `repl`, `test`, dan `build`. Nama izin tidak dikenal atau daftar kosong menghasilkan error penggunaan. Kebijakan izin yang sama diwarisi oleh tugas, handler HTTP, modul lokal, modul paket, dan modul bawaan. Binary hasil `idn build --tolak=...` menyimpan kebijakan izin tersebut dan menerapkannya saat dijalankan; tanpa `--tolak`, binary memakai izin bawaan (mengizinkan semua).

## 12.1 Tipe dan OOP (v2.5)

### Anotasi Tipe

```idn
var x: Angka = 1
tetap nama: Teks = "IDN"
fungsi tambah(a: Angka, b: Angka = 1): Angka { kembalikan a + b }
kelas Titik { nilai: Angka }
```

- Tipe yang dikenali: `Angka`, `Teks`, `Boolean`, `Kosong`, `Daftar`, `Peta`, `Fungsi`, `Kelas`, `Instans`, `Modul`, `Rentang`, `Enum`, `Antarmuka`, kelas/antarmuka/enum yang dideklarasikan, dan kelas error bawaan.
- Anotasi bersifat opsional. Pemeriksaan dilakukan saat runtime pada deklarasi variabel/konstanta, assignment variabel/field, parameter (termasuk default/variadik), dan nilai kembalian. Pelanggaran menghasilkan error runtime `tipe <tipe> tidak sesuai anotasi <anotasi>`.
- Anotasi yang tidak dikenal menghasilkan error runtime `tipe anotasi '<nama>' tidak dikenal`.
- Variadic `...sisa` bertipe `Daftar`; elemen variadik tidak dianotasi pada Fase 25.
- Fungsi beranotasi selain `Kosong` yang selesai tanpa `kembalikan` menghasilkan error runtime.

### `antarmuka`

```idn
antarmuka BisaBicara {
    fungsi bicara(): Teks
}
```

- `antarmuka` berisi deklarasi `fungsi` tanpa badan; badan metode menghasilkan error sintaks.
- Kelas memenuhi antarmuka secara struktural jika memiliki semua metode yang dideklarasikan dengan jumlah parameter dan anotasi tipe yang kompatibel.
- `tipe(antarmuka)` = `"antarmuka"`; antarmuka tidak dapat diinstansiasi dengan `baru` dan bukan kelas induk/mixin.

### `enum`

```idn
enum Warna { MERAH, HIJAU, BIRU }
```

- Anggota enum harus identifier unik; duplikat menghasilkan error sintaks. Koma di akhir diperbolehkan.
- `Warna.MERAH` menghasilkan nilai enum; `==`/`!=` membandingkan identitas anggota; dua enum berbeda tidak equal.
- `tipe(Warna)` dan `tipe(Warna.MERAH)` = `"enum"`; `ke_teks(Warna.MERAH)` = `"Warna.MERAH"`; `ke_teks(Warna)` = `"<enum Warna>"`.
- `panjang(Warna)` = jumlah anggota; `Warna[i]` = anggota ke-i; `untuk x dalam Warna` mengiterasi anggota berurutan. Enum tidak dapat diubah atau diinstansiasi.

### Anggota Statis dan Privat

```idn
kelas Hitung {
    privat nilai: Angka
    privat fungsi rahasia(): Angka { kembalikan 1 }
    statis fungsi tambah(a: Angka, b: Angka): Angka { kembalikan a + b }
    statis versi: Teks
}
```

- `statis` sebelum `fungsi`/field membuat anggota milik kelas yang diakses melalui `Kelas.nama`; field statis awalnya `kosong`.
- `privat` sebelum `fungsi`/field membuat anggota hanya dapat diakses dari metode kelas yang sama (bukan subclass atau luar). `privat statis` diperbolehkan.
- Field instans yang dideklarasikan diinisialisasi `kosong` pada `baru`; deklarasi field wajib memiliki `: Tipe`.
- Refleksi (`refleksi.metode`, `refleksi.field`, `refleksi.punya_metode`) tidak menampilkan anggota privat/statis; `refleksi.panggil` dan `refleksi.atur_field` menolak anggota privat.

### Hierarki Error

Kelas error bawaan (tidak dapat diubah pengguna):

- `Kesalahan` (induk semua)
- `KesalahanTipe`, `KesalahanNilai`, `KesalahanIndex`, `KesalahanArgumen`, `KesalahanIzin`, `KesalahanBerkas`, `KesalahanJaringan`

Error runtime bawaan diklasifikasikan ke kelas turunan yang sesuai (misalnya operator/tipe -> `KesalahanTipe`, indeks/kunci -> `KesalahanIndex`, pembagian nol -> `KesalahanNilai`, izin -> `KesalahanIzin`). `tangkap (e: TipeError)` mencocokkan kelas turunan beserta rantai induknya; `tangkap (e)` tetap sebagai catch-all. Kelas pengguna dapat mewarisi kelas error bawaan: `kelas ErrNilai induk KesalahanNilai { }`.

### Pemeriksaan Statis `idn cek`

- `idn cek [path...]` memeriksa `.idn` tanpa mengeksekusi: sintaks, anotasi tipe tidak dikenal, impor lokal, dan parameter duplikat.
- Direktori `.git`, `.idn`, dan `vendor` dilewati; ringkasan `Diperiksa: N berkas, Kesalahan: M`; exit code 1 bila ada kesalahan.

## 12.2 Bulat, Konkurensi, dan Migrasi (v3.0)

- `Bulat` (`tipe` `"bulat"`) dan `Angka` (`"angka"`); campuran aritmetika menghasilkan `Angka`; perbandingan/`==` numerik lintas tipe; indeks hanya `Bulat`; `ke_bulat` mengonversi `Angka` integral/teks/bool.
- Konkurensi: `tugas(fungsi())` menjalankan fungsi di tugas terpisah dan mengembalikan `tugas`; `tunggu(tugas, detik?)` menunggu hasil/timeout; `batalkan(tugas)`; `kanal(kapasitas?)`, `kirim`, `terima`, `tutup`. Timeout menghasilkan `KesalahanTimeout`; pembatalan `KesalahanPembatalan`.
- Model eksekusi v3.2.1: setiap program memiliki satu kunci eksekusi global. Hanya satu goroutine yang menjalankan kode IDN pada satu waktu, baik pada evaluator maupun VM. Kunci dilepas sebelum operasi yang dapat memblokir (`tunggu`, `batalkan`, `kirim`, `terima`, `waktu.tidur`, operasi berkas, HTTP, `masukan`, dan `cetak`) dan diambil kembali setelah selesai. Setiap handler HTTP berjalan pada konteks eksekusi sendiri (stack dan posisi error terpisah) sambil berbagi kunci yang sama. Urutan eksekusi antar tugas tidak dijamin; program tidak boleh bergantung pada urutan tanpa sinkronisasi eksplisit (`tunggu` atau kanal). Akses bersama terhadap environment, daftar, peta, field instans, dan modul aman dari data race.
- Verifikasi paket v3.3.0: paket dari `http:`/`https:` wajib memiliki `sha256` 64 digit hex; URL `http://` dan pengalihan ke `http://` ditolak kecuali `idn paket pasang --izinkan-http`.
- Batas ukuran v3.2.1: isi permintaan HTTP server maksimum 16 MiB (status 413 bila lebih), respons `http.get`/`http.post` maksimum 64 MiB (error runtime bila lebih), arsip paket maksimum 64 MiB, satu berkas arsip maksimum 64 MiB, total ekstraksi arsip maksimum 128 MiB, dan jumlah berkas arsip maksimum 4096; pelanggaran menghasilkan error (tidak dipotong diam-diam). Server HTTP memakai timeout baca 15 detik, tulis 30 detik, header 5 detik, dan idle 60 detik.
- Migrasi v2→v3: lihat `docs/migrasi-v2-ke-v3.md`; `idn migrasi` tetap memvalidasi proyek dan skema manifest/lock v1 dipertahankan.

## 13. Batas Eksekusi

- Kedalaman rekursi default 10.000. Pelanggaran menghasilkan error IDN.
- Kedalaman parsing maksimum 1.000.
- Struktur data yang merujuk dirinya sendiri ditangani dengan deteksi siklus dan batas kedalaman format.
- Batas ukuran HTTP dan arsip paket dijelaskan pada bagian 12.2; pelanggaran selalu menghasilkan error IDN atau status HTTP 413.

## 14. Keputusan Desain

Keputusan untuk hal yang ambigu:

- Map literal di awal statement dibaca sebagai blok sesuai spesifikasi; ekspresi peta perlu kurung atau variabel.
- `tambah`, `sisip`, `urutkan`, dan `balik` mengembalikan daftar asli setelah mutasi. `hapus` mengembalikan elemen yang dihapus.
- `urutkan` pada daftar kosong berhasil; daftar satu elemen tetap divalidasi harus Angka atau Teks.
- `ke_angka` menerima Angka, Teks, dan Boolean (1/0).
- `masukan` hanya menerima prompt bertipe Teks.
- `cetak` mengembalikan `kosong`. CLI `eval` dan REPL tidak menampilkan hasil `kosong`.
- REPL menyimpan riwayat in-memory dan menyediakan perintah `riwayat` serta `ulang N`; navigasi tombol panah tidak memakai dependensi terminal eksternal.
- Modul lokal hanya dikenali dari awalan `./` atau `../`; nama modul lain dicari di registry modul bawaan.
- Kelas tanpa `init` menerima nol argumen saat `baru`.
- `diri` dan `induk` adalah keyword sehingga tidak dapat dipakai sebagai nama variabel/parameter/fungsi.
- `campur` ditempatkan setelah `induk`; bila beberapa mixin memiliki metode sama, mixin yang ditulis lebih dahulu menang.
- Package manager menyimpan dependensi di `.idn/paket/<nama>`. Berkas utama paket diambil dari `utama` pada `idn.toml`, lalu `index.idn`, `main.idn`, atau `<nama>.idn`.
- Formatter `idn fmt` memakai indentasi empat spasi, menghapus titik koma, mempertahankan komentar dan baris kosong, serta dapat memeriksa format dengan `--check`.
- LSP `idn lsp` menyediakan sinkronisasi dokumen inkremental, diagnostik sintaks, hover, completion, dan document symbol.
- Debugger `idn debug` memakai hook per statement dengan perintah `langkah`, `lanjut`, breakpoint, `info`, dan `keluar`.
- VM bytecode tersedia melalui `idn vm <berkas>` atau `idn run --vm <berkas>`.
- Migrasi v2 memakai `idn migrasi [--check]`; tidak ada `--kompatibel-v1` atau dual-runtime. Rincian ada di `docs/migrasi-v1-ke-v2.md`.
- Keyword baru v2.3.0 (`pilih`, `kasus`, `akhirnya`) bersifat kontekstual; `lainnya` tetap keyword lama. `rentang` adalah fungsi bawaan, bukan keyword.
- Interpolasi teks v2.3.0: `${...}` selalu interpolasi pada teks berkutip dengan literal `\${`; pada backtick hanya `${...}` berisi ekspresi valid yang diinterpolasi.
- `pilih`/`kasus` hanya statement; destrukturisasi Fase 23 dibatasi satu tingkat tanpa default; `rentang` adalah tipe lazy baru `rentang`.
- Anotasi tipe v2.5.0 diperiksa dinamis (runtime) untuk variabel/konstanta/assignment, parameter/default/variadik, field, dan nilai kembalian; `idn cek` hanya memeriksa sintaks, anotasi tidak dikenal, impor lokal, dan parameter duplikat.
- `antarmuka` v2.5.0 bersifat struktural; `enum` bertipe `enum` dengan identitas anggota; `privat` hanya kelas yang sama dan refleksi menyembunyikan privat/statis; `tangkap (e: TipeError)` mencocokkan rantai kelas error, sedangkan `e` tetap Teks pesan untuk error bawaan.
- Model izin v2.4.0 default permisif; embedder dapat membatasi lewat `stdlib.Config.Permissions`. Akses field setelah `.` menerima token keyword sebagai nama field agar `uji.benar`/`uji.salah` dapat dipakai.
- Konvensi `idn test` v2.4.0: berkas direktori `*_uji.idn`, fungsi tingkat atas `uji_*`, berkas `.idn` eksplisit juga dijalankan; tidak ada fallthrough/perubahan sintaks bahasa. `sistem.keluar` tidak dapat ditangkap dan menghentikan program.
