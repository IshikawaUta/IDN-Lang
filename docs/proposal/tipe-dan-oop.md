# Proposal Fase 25: Tipe dan OOP (v2.5)

- **Tanggal:** 2027-01-01
- **Status:** Disetujui pengguna; diimplementasikan pada Fase 25
- **Baseline:** v2.4.0 (`c6c4b69`)
- **Ruang lingkup:** Fase 25 saja; fitur aditif dan tidak ada breaking change untuk program v2 yang valid.

## Prinsip

- Semua fitur baru berlaku di evaluator dan VM dengan test paritas dan seed fuzz.
- Program tanpa anotasi/antarmuka/enum/privat/statis tetap berjalan sama.
- Formatter, LSP, dokumentasi, contoh, dan `CHANGELOG.md` diperbarui.
- Error runtime tetap memakai format yang ada; `tangkap` berdasarkan tipe menambah perilaku baru tanpa mengubah `tangkap (e)` lama.

## 25.1 Anotasi Tipe Opsional

Usulan sintaks:

```idn
var x: Angka = 1
tetap nama: Teks = "IDN"
fungsi tambah(a: Angka, b: Angka): Angka { kembalikan a + b }
fungsi sapa(): Teks { kembalikan "hai" }
fungsi prosedur(): Kosong { }
fungsi umum(a: Angka, b = 2) { kembalikan a + b }
```

- Tipe yang dikenali: `Angka`, `Teks`, `Boolean`, `Kosong`, `Daftar`, `Peta`, `Fungsi`, `Kelas`, `Instans`, `Modul`, `Rentang`, plus nama kelas atau antarmuka yang dideklarasikan.
- Anotasi bersifat opsional; tanpa anotasi perilaku dinamis seperti sebelumnya.
- Pemeriksaan anotasi dilakukan saat **runtime** (type check dinamis): variabel/konstanta pada assignment, parameter saat fungsi dipanggil, dan nilai kembalian saat `kembalikan`/fungsi selesai. Pelanggaran menghasilkan error runtime dengan pesan `tipe ... tidak sesuai anotasi ...`.
- `var x: Angka = "a"` gagal saat deklarasi; assignment `x = "a"` berikutnya juga gagal.
- Fungsi tanpa `kembalikan` dengan anotasi `Kosong` atau tanpa anotasi valid; anotasi selain `Kosong` yang tidak mendapat nilai menghasilkan error runtime.
- Parameter default dan variadik `...sisa` dapat dianotasi; tipe variadik tetap `Daftar` (elemen tidak dianotasi pada Fase 25).
- Tipe anotasi dapat berupa nama antarmuka atau nama kelas (termasuk kelas error).

## 25.2 Perintah `idn cek`

```bash
idn cek program.idn
idn cek folder
```

- Memeriksa berkas `.idn` tanpa mengeksekusi kode (tanpa I/O, jaringan, atau efek samping).
- Pemeriksaan mencakup: sintaks, anotasi tipe yang tidak dikenal, nama tipe antarmuka/kelas yang belum dideklarasikan di berkas/modul, kesalahan statis sederhana (`kembalikan` di luar fungsi, `berhenti` di luar perulangan, impor melingkar, duplikasi parameter, `break`/`return` di `akhirnya`, jumlah argumen fungsi yang jelas salah bila pemanggilan langsung dengan literal dan deklarasi lokal), serta peringatan `pilih`/`kasus` tanpa `lainnya`? **Usulan:** tanpa lint tambahan; hanya error yang dapat dibuktikan statis.
- Keluaran: daftar error per berkas; exit code `0` bila tidak ada error, `1` bila ada error baca/parse/statis. Ringkasan `Diperiksa: N berkas, Kesalahan: M`.
- Tanpa path: direktori kerja saat ini; direktori `.git`, `.idn`, `vendor` dilewati. Path eksplisit dapat berupa berkas atau direktori.
- Jika nama antarmuka/kelas berasal dari `impor`, `idn cek` membaca modul lokal untuk mengetahui deklarasinya tetapi tidak mengeksekusi kode modul.

## 25.3 `antarmuka` (Interface)

```idn
antarmuka BisaBicara {
    fungsi bicara(): Teks
}

kelas Orang campur? {
    fungsi bicara(): Teks { kembalikan "hai" }
}

fungsi sapa(x: BisaBicara): Teks {
    kembalikan x.bicara()
}
```

- `antarmuka Nama { ... }` berisi deklarasi metode tanpa body (`fungsi nama(params): Tipe`); boleh ada anotasi tipe atau tanpa anotasi.
- Kelas dianggap memenuhi antarmuka jika memiliki semua metode yang dideklarasikan (nama dan jumlah parameter sama; anotasi tipe metode harus kompatibel bila ada) di kelas sendiri, mixin, atau induk.
- Implementasi dilakukan secara **struktural** tanpa perlu menyebut nama antarmuka pada kelas.
- Nilai yang dianotasi antarmuka diperiksa saat runtime: harus instans kelas yang memenuhi antarmuka; selain itu error runtime.
- `antarmuka` tidak dapat diinstansiasi (`baru` ditolak); `tipe` instans tetap `"instans"`; `tipe` antarmuka adalah `"antarmuka"`? **Usulan:** antarmuka adalah nilai kelas-erat; `tipe` mengembalikan `"antarmuka"`, dan `antarmuka` hanya dapat dirujuk sebagai nama tipe/ekspor modul.
- Metode antarmuka tidak memiliki body, sehingga `antarmuka` tidak dapat dipakai sebagai kelas induk/mixin.

## 25.4 Anggota Statis dan Privat

Usulan sintaks:

```idn
kelas Hitung {
    privat fungsi rahasia(): Angka { kembalikan 1 }
    privat nilai: Angka
    statis fungsi tambah(a: Angka, b: Angka): Angka { kembalikan a + b }
    statis versi: Teks

    fungsi init() { diri.nilai = 2 }
    fungsi hasil(): Angka { kembalikan diri.nilai + diri.rahasia() }
}

Hitung.tambah(2, 3)
Hitung.versi = "1"
```

- `statis` sebelum `fungsi` atau field: anggota milik kelas, diakses `Kelas.nama` (dan dapat diakses dari metode lewat `Kelas.nama`); field statis diinisialisasi `kosong` dan dapat diubah lewat assignment.
- `privat` sebelum `fungsi` atau field: hanya dapat diakses dari metode kelas yang sama (termasuk subkelas? **Usulan:** hanya di kelas tempat dideklarasikan, bukan subclass dan bukan luar) dan tidak muncul pada `refleksi.metode`/`refleksi.field`? **Usulan:** tetap tampil pada `refleksi` untuk inspeksi? Mohon setuju: privat dan statis tetap disembunyikan dari akses luar, tetapi `refleksi` tetap melihat nama untuk refleksi kelas? Usulan: `refleksi` melihat semua nama, tetapi pemanggilan/akses melalui `refleksi` juga harus memeriksa privat; jika tidak, privat dapat ditembus. **Usulan:** `refleksi` tidak mengembalikan anggota privat.
- Kombinasi `privat statis` diperbolehkan untuk fungsi/field statis privat.
- Field instans privat hanya dapat diakses dari metode kelas yang sama; akses dari luar atau `diri` di subclass menghasilkan error runtime.
- Pemberian statis/privat tidak mengubah akses lama untuk anggota publik; tanpa keyword perilaku sama.
- Aturan akses saat kompilasi/runtime: pelanggaran pada evaluator dan VM menghasilkan error runtime yang sama; `idn cek` dapat mendeteksinya jika nama kelas diketahui statis.

## 25.5 `enum`

```idn
enum Warna {
    MERAH
    HIJAU
    BIRU
}

Warna.MERAH
Warna.KE_teks? 
```

Usulan model:

- `enum Nama { NILAI1, NILAI2, ... }` (koma dan/atau baris baru; koma di akhir boleh). Nilai harus identifier valid; duplikat error sintaks.
- Setiap anggota adalah nilai unik `enum` dengan nama dan ordinal; `Warna.MERAH` mengakses anggota, `Warna` adalah objek enum.
- `tipe(Warna)` -> `"enum"`? Usulan: `"enum"` sebagai tipe baru; `ke_teks(Warna.MERAH)` -> `"Warna.MERAH"`; `==` membandingkan identitas anggota enum; dua enum berbeda tidak equal.
- `enum` tidak dapat diinstansiasi atau diubah; anggota tidak dapat di-assign.
- `Warna.MERAH` adalah nilai; `ambil?` tidak ditambahkan pada Fase 25 kecuali `panjang`? Usulan: `panjang(Warna)` -> jumlah anggota, `Warna[0]` -> anggota pertama, `untuk x dalam Warna` -> anggota berurutan. Mohon setuju.

## 25.6 Hierarki Error dan `tangkap` Berdasarkan Tipe

- Menambahkan kelas error bawaan yang tidak dapat diubah pengguna:
  - `Kesalahan` (induk, base)
  - `KesalahanTipe` induk `Kesalahan`
  - `KesalahanNilai` induk `Kesalahan`
  - `KesalahanIndex` induk `Kesalahan`
  - `KesalahanArgumen` induk `Kesalahan`? Usulan nama: `KesalahanArgumen`; error arity/tipe argumen runtime.
  - `KesalahanBerkas`, `KesalahanJaringan`, `KesalahanIzin` induk `Kesalahan`? Usulan minimal: `Kesalahan`, `KesalahanTipe`, `KesalahanNilai`, `KesalahanIndex`, `KesalahanIzin`, `KesalahanJaringan`, `KesalahanBerkas`, `KesalahanArgumen`.
- Error runtime bawaan menjadi instans kelas error turunan yang sesuai; `e` pada `tangkap (e)` untuk error bawaan tetap dapat diperlakukan sebagai Teks? **Breaking risk:** program v2 lama melakukan `cetak(e)` atau `e + "..."` mengharapkan Teks. Usulan: `e` tetap Teks pada `tangkap (e)` lama, dan sintaks baru `tangkap TipeError (e)` atau `tangkap (e: TipeError)`? Proposal: `tangkap (e: KesalahanTipe) { ... }` memfilter berdasarkan tipe; `e` tetap nilai error (Teinstans/objek) atau Teks? Usulan: untuk error bawaan `e` adalah Teks pesan seperti lama (kompatibel), tetapi tipe error runtime dapat diperiksa dengan `e`? Tidak mungkin jika Teks. Alternatif: `tangkap Tipe (e)` di mana `e` adalah objek error dengan metode `pesan()`? Hmm.
  Usulan jelas: `tangkap (e)` -> `e` tetap Teks pesan untuk error bawaan (kompatibel); `tangkap (e: TipeError)` -> `e` tetap Teks; filter berdasarkan tipe error runtime. Untuk `lempar` nilai non-error, tipe hanya cocok dengan `Kesalahan`? Usulan: lempar nilai biasa tidak cocok filter turunan; hanya cocok `lainnya`/tanpa tipe.
  `tangkap (e: KesalahanTipe) { }` memanggil blok hanya jika error runtime bertipe tersebut (atau turunannya); `tangkap (e: Izin) ... lainnya ...`? Bisa memiliki beberapa `tangkap` bertipe berurutan setelah satu `coba`:
  ```idn
  coba { ... } tangkap (e: KesalahanTipe) { ... } tangkap (e) { ... } akhirnya { ... }
  ```
  Usulan mendukung rantai `tangkap` bertipe (first match), satu `tangkap` tanpa tipe sebagai catch-all, dan `akhirnya` tetap.
- Klasifikasi error: error tipe/anotasi/operator tipe -> `KesalahanTipe`; indeks/rentang/kunci -> `KesalahanIndex`; arity/argumen -> `KesalahanArgumen`; izin -> `KesalahanIzin`; berkas -> `KesalahanBerkas`; jaringan -> `KesalahanJaringan`; pembagian nol/konversi/JSON/regex -> `KesalahanNilai`; lainnya `Kesalahan`.
- Kelas error bawaan dapat diwarisi pengguna? `kelas Turunan induk KesalahanTipe`? Usulan: ya, kelas bisa mewarisi kelas error; `lempar` instans error cocok filter berdasarkan rantai induk. `lempar "pesan"` tetap nilai Teks dan hanya cocok catch-all.
- `tipe(e)`? Jika `e` Teks, tetap `teks`; untuk filter tipe tidak terlihat di kode; cukup perilaku baru.

## Pertanyaan Persetujuan

1. Setujui anotasi tipe dinamis (runtime check) untuk variabel/param/kembalian dengan nama tipe bawaan + kelas/antarmuka?
2. Setujui `idn cek` sebagai pemeriksa statis tanpa eksekusi untuk sintaks, anotasi, impor, dan error statis sederhana?
3. Setujui `antarmuka` struktural (kelas memenuhi jika punya semua metode) dan tipe `antarmuka`?
4. Setujui `statis`, `privat`, `privat statis` dengan akses kelas-only untuk privat dan `refleksi` tidak menampilkan privat?
5. Setujui model `enum` dengan tipe baru `enum`, akses `Warna.MERAH`, `panjang`/indeks/iterasi, dan identitas?
6. Setujui hierarki kelas error bawaan dan sintaks filter `tangkap (e: TipeError)` (rantai catch bertipe), `e` tetap Teks pesan untuk error bawaan?
7. Setujui daftar kelas error awal (`Kesalahan`, `KesalahanTipe`, `KesalahanNilai`, `KesalahanIndex`, `KesalahanArgumen`, `KesalahanIzin`, `KesalahanBerkas`, `KesalahanJaringan`)?

## Rencana Verifikasi Setelah Persetujuan

- Parser/AST untuk anotasi, antarmuka, enum, modifier, catch bertipe; keyword kontekstual agar identifier lama aman.
- Evaluator dan VM wajib sama untuk seluruh fitur; test paritas dan seed fuzz.
- Formatter, LSP (hover/completion/document symbol), `idn cek`, dokumentasi, contoh, `CHANGELOG.md`, versi `2.5.0`, `TODO-v3.md`, laporan fase.
- Verifikasi: `make verify-version`, `go test ./...`, `go test -race ./...`, `golangci-lint run`, fuzz 5 menit, coverage >=80%, benchmark gate.
- Tag `v2.5.0` hanya setelah persetujuan pengguna.
