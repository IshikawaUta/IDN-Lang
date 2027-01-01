# Tutorial IDN

Tutorial ini memperkenalkan IDN secara bertahap. Semua contoh dapat dijalankan dengan `idn run`.

## 1. Halo Dunia

Buat berkas `halo.idn`:

```idn
cetak("Halo, dunia!")
```

Jalankan:

```bash
idn run halo.idn
```

## 2. Variabel dan Operator

```idn
var nama = "IDN"
tetap tahun = 2026
var umur = tahun - 2020

cetak(nama, "berumur", umur)
cetak(5 / 2)
cetak(5.5 % 2)
```

Semua angka adalah `float64`, sehingga `5 / 2` menghasilkan `2.5`. Konstanta tidak dapat diubah, tetapi isi daftar atau peta di dalamnya tetap dapat dimutasi.

## 3. Percabangan dan Perulangan

```idn
var i = 1
selama i <= 15 {
    jika i % 15 == 0 {
        cetak("FizzBuzz")
    } lainnya jika i % 3 == 0 {
        cetak("Fizz")
    } lainnya jika i % 5 == 0 {
        cetak("Buzz")
    } lainnya {
        cetak(i)
    }
    i = i + 1
}
```

`berhenti` menghentikan perulangan dan `lanjutkan` melompat ke iterasi berikutnya. Keduanya hanya boleh di dalam perulangan.

```idn
untuk nama dalam ["Ani", "Budi", "Citra"] {
    cetak("Halo,", nama)
}
```

## 4. Fungsi dan Closure

```idn
fungsi faktorial(n) {
    jika n <= 1 {
        kembalikan 1
    }
    kembalikan n * faktorial(n - 1)
}

cetak(faktorial(5))

fungsi buat_penghitung(mulai) {
    var nilai = mulai
    kembalikan fungsi() {
        nilai = nilai + 1
        kembalikan nilai
    }
}

var hitung = buat_penghitung(10)
cetak(hitung())
cetak(hitung())
```

Fungsi yang tidak memiliki `kembalikan` menghasilkan `kosong`.

## 5. Daftar dan Peta

```idn
var buah = ["jeruk", "apel"]
tambah(buah, "mangga")
sisip(buah, 1, "anggur")
cetak(buah)
cetak(panjang(buah))

var dihapus = hapus(buah, 0)
cetak("Dihapus:", dihapus)
cetak(buah)

var skor = {"budi": 80, "ani": 95}
skor["budi"] = 85
cetak(kunci(skor))
cetak(nilai(skor))
cetak(punya(skor, "ani"))
```

Gunakan `petakan` dan `saring` untuk mengolah daftar:

```idn
var angka = [1, 2, 3, 4, 5]
var ganda = petakan(angka, fungsi(x) { kembalikan x * 2 })
var genap = saring(angka, fungsi(x) { kembalikan x % 2 == 0 })
cetak(ganda)
cetak(genap)
```

## 6. Teks

```idn
var teks = "Halo, dunia!"
cetak(besar(teks))
cetak(kecil(teks))
cetak(pisah(teks, ", "))
cetak(gabung(["a", "b", "c"], "-"))
cetak(potong("héllo", 1, 4))
cetak(ganti("a-b-a", "a", "x"))
cetak(cari("héllo", "l"))
```

Posisi dan panjang teks dihitung per karakter Unicode.

## 7. Kelas dan Pewarisan

```idn
kelas Hewan {
    fungsi init(nama) {
        diri.nama = nama
    }

    fungsi suara() {
        kembalikan "..."
    }

    fungsi perkenalan() {
        kembalikan diri.nama + " bersuara " + diri.suara()
    }
}

kelas Kucing induk Hewan {
    fungsi init(nama) {
        induk.init(nama)
    }

    fungsi suara() {
        kembalikan "meong"
    }
}

var kucing = baru Kucing("Milo")
cetak(kucing.perkenalan())
```

Metode yang diambil sebagai nilai tetap terikat pada `diri`:

```idn
var sapa = kucing.perkenalan
cetak(sapa())
```

## 8. Penanganan Error

```idn
fungsi bagi(a, b) {
    jika b == 0 {
        lempar "tidak bisa dibagi nol"
    }
    kembalikan a / b
}

coba {
    cetak(bagi(10, 2))
    cetak(bagi(10, 0))
} tangkap (e) {
    cetak("Ditangkap:", e)
}

coba {
    var x = 1 / 0
} tangkap (e) {
    cetak("Error runtime:", e)
}
```

Error runtime bawaan ditangkap sebagai Teks pesan. Nilai dari `lempar` dipertahankan apa adanya.

## 9. Modul

Program utama `main.idn`:

```idn
impor "matematika"
impor "./bantu"

cetak(matematika.akar(144))
cetak(bantu.sapa("IDN"))
```

Berkas `bantu.idn` di direktori yang sama:

```idn
fungsi sapa(nama) {
    kembalikan "Halo, " + nama + "!"
}
```

Path modul lokal dihitung relatif terhadap berkas yang mengimpor. Semua definisi tingkat atas diekspor.

## 10. Input dan Berkas

```idn
var nama = masukan("Nama: ")
jika nama != kosong {
    cetak("Halo,", nama)
}
```

```idn
impor "berkas"

berkas.tulis("catatan.txt", "isi baru")
cetak(berkas.ada("catatan.txt"))
cetak(berkas.baca("catatan.txt"))
```

## 11. REPL

```bash
idn repl
```

Contoh sesi:

```text
idn> var x = 10
idn> x * 2
20
idn> fungsi kali(a, b) {
...>     kembalikan a * b
...> }
idn> kali(6, 7)
42
idn> riwayat
1. x * 2
2. fungsi kali(a, b) {
    kembalikan a * b
}
3. kali(6, 7)
idn> keluar
```

Perintah REPL: `keluar`/`exit`/`quit`, `riwayat`, `ulang N`, dan `bantuan`.

## 12. Mixin, Refleksi, dan Perkakas

Mixin menambahkan metode dari kelas lain tanpa pewarisan berganda. Contoh lengkap tersedia di `examples/mixin.idn`:

```idn
kelas Sapa {
    fungsi sapa() { kembalikan "halo" }
}

kelas Orang campur Sapa {
    fungsi init(nama) { diri.nama = nama }
    fungsi perkenalan() { kembalikan diri.sapa() + " " + diri.nama }
}

cetak((baru Orang("IDN")).perkenalan())
```

Modul `refleksi` memeriksa dan memanggil metode secara dinamis. Contoh lengkap tersedia di `examples/refleksi.idn`:

```idn
impor "refleksi"

kelas Contoh {
    fungsi init() { diri.x = 1 }
    fungsi halo() { kembalikan "hai" }
}

var c = baru Contoh()
cetak(refleksi.nama_kelas(c))
cetak(refleksi.metode(c))
cetak(refleksi.panggil(c, "halo"))
```

Perkakas pasca-1.0:

```bash
idn vm program.idn          # jalankan dengan bytecode VM
idn fmt program.idn         # format sumber
idn fmt --check program.idn # cek format tanpa menulis
idn debug program.idn       # debugger interaktif
idn lsp                     # server LSP melalui stdio
```

Package manager:

```bash
idn paket init
idn paket tambah bantu path:deps/bantu 1.0.0
idn paket pasang
```

Setelah `pasang`, kode dapat memakai `impor "bantu"`. Contoh proyek siap pakai ada di `examples/paket/`:

```bash
cd examples/paket
idn paket pasang
idn run main.idn
```

## 13. Migrasi ke IDN v2 dan v3

IDN v3.1.0 mempertahankan modul lokal serta skema `idn.toml`/`idn.lock` v1, dan membawa breaking change tipe angka (`Bulat` vs `Angka`) serta konkurensi v3.0.0. Untuk proyek v2, lihat [`docs/migrasi-v2-ke-v3.md`](migrasi-v2-ke-v3.md). Gunakan perintah migrasi untuk memeriksa proyek sebelum atau sesudah upgrade:

```bash
idn migrasi --check .
idn migrasi .
```

`--check` tidak mengubah berkas. Pada v2.0.0 dan v2.1.0 belum ada transformasi wajib; perintah memvalidasi `.idn`, `idn.toml`, dan `idn.lock`, lalu melaporkan berkas yang kompatibel atau error yang perlu diperbaiki.

Setelah lolos `--check`, bangun ulang cache bila perlu dan verifikasi program di kedua backend:

```bash
idn paket pasang
idn run main.idn
idn vm main.idn
```

Jika memakai proyek paket, hapus `.idn/paket/` sebelum `idn paket pasang` saat ragu terhadap cache lama. Langkah lengkap migrasi v1 ke v2 ada di [`docs/migrasi-v1-ke-v2.md`](migrasi-v1-ke-v2.md); migrasi v2 ke v3 ada di [`docs/migrasi-v2-ke-v3.md`](migrasi-v2-ke-v3.md). Contoh program v2 yang tetap kompatibel tersedia di [`examples/kompatibel_v2.idn`](../examples/kompatibel_v2.idn).

## 14. Kenyamanan Sintaks (v2.3)

```idn
fungsi sapa(nama, sapaan = "Halo", ...sisa) {
    kembalikan sapaan + " " + nama + ":" + ke_teks(panjang(sisa))
}

cetak(sapa("Ani"))
cetak(sapa("Budi", sapaan = "Pagi", 1, 2))

var nama = "Dina"
cetak("Halo, ${nama}!")

var nilai = 5
nilai += 3

var [a, b, ...sisa] = [1, 2, 3, 4]
cetak(a, b, sisa)

var total = 0
untuk n dalam rentang(0, 5) {
    total += n
}

coba {
    lempar "boom"
} tangkap (e) {
    cetak(e)
} akhirnya {
    cetak("selesai")
}

pilih total {
kasus 10 {
    cetak("sepuluh")
}
lainnya {
    cetak("lain")
}
}
```

Lihat [`docs/bahasa.md`](bahasa.md) dan `examples/kenyamanan_sintaks.idn` untuk aturan lengkap.

## 15. Pustaka Standar (v2.4)

```idn
impor "json"
impor "regex"
impor "kripto"
impor "uji"

var data = json.urai("{\"a\": [1, true]}")
cetak(json.susun(data))
cetak(regex.ganti("[0-9]+", "a1b2", "#"))
cetak(kripto.sha256("abc"))
uji.sama(1 + 1, 2)
```

Buat berkas `contoh_uji.idn`:

```idn
impor "uji"
fungsi uji_jumlah() { uji.sama(1 + 1, 2) }
```

Jalankan `idn test`. Modul `berkas`, `path`, `sistem`, dan `http` juga tersedia; lihat [`docs/bahasa.md`](bahasa.md) dan [`docs/cli.md`](cli.md).

## 16. Tipe dan OOP (v2.5)

```idn
var x: Angka = 2
fungsi tambah(a: Angka, b: Angka = 1): Angka { kembalikan a + b }

antarmuka BisaBicara { fungsi bicara(): Teks }
kelas Orang { fungsi bicara(): Teks { kembalikan "hai" } }
fungsi sapa(p: BisaBicara): Teks { kembalikan p.bicara() }

enum Warna { MERAH, HIJAU }

kelas Hitung {
    privat nilai: Angka
    statis fungsi ganda(a: Angka): Angka { kembalikan a * 2 }
    fungsi init(v: Angka) { diri.nilai = v }
}
```

Jalankan `idn cek program.idn` untuk pemeriksaan statis. Error runtime dapat ditangkap berdasarkan tipe: `coba { 1 / 0 } tangkap (e: KesalahanNilai) { cetak(e) }`.

## 17. Lanjut Membaca

- `docs/instalasi.md` untuk instalasi dari rilis, installer Windows, checksum, dan build dari sumber.
- `docs/cli.md` untuk referensi lengkap seluruh perintah CLI, REPL, debugger, formatter, VM, dan LSP.
- `docs/paket.md` untuk panduan package manager.
- `docs/migrasi-v1-ke-v2.md` untuk panduan migrasi v1 ke v2 dan matriks kompatibilitas.
- `docs/bahasa.md` untuk referensi bahasa lengkap.
- `docs/arsitektur.md` untuk kontributor.
- `examples/README.md` untuk daftar seluruh contoh yang sudah diverifikasi.
