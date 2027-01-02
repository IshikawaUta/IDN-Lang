# Panduan Package Manager IDN

Package manager IDN tersedia melalui perintah `idn paket`. Implementasinya berada di paket Go `paket/` dan tidak memerlukan dependensi eksternal selain `git` untuk sumber `git:`.

Skema `idn.toml` dan `idn.lock` v1 tetap dipakai pada IDN v2.1.0. Cache `.idn/paket/` boleh dihapus dan dibangun ulang dengan `idn paket pasang`; jangan menyimpan data permanen di dalam cache.

Untuk memeriksa proyek sebelum upgrade ke v2.1.0:

```bash
idn migrasi --check .
idn migrasi .
```

`idn migrasi` memvalidasi manifest dan lock tanpa mengubah schema; lihat [`docs/migrasi-v1-ke-v2.md`](migrasi-v1-ke-v2.md).

## 1. Mulai Cepat

Dari direktori proyek:

```bash
idn paket init
idn paket tambah bantu path:deps/bantu 1.0.0
idn paket daftar
idn paket pasang
```

Setelah `pasang`, kode IDN dapat memakai paket:

```idn
impor "bantu"

cetak(bantu.sapa("IDN"))
```

Menjalankan `idn run main.idn` atau `idn vm main.idn` dari mana pun dalam proyek akan mencari `idn.toml` terdekat dari direktori berkas, lalu membaca `idn.lock` dan `.idn/paket/`.

## 2. Perintah

| Perintah | Keterangan |
|---|---|
| `idn paket init` | Membuat `idn.toml` di direktori kerja; gagal jika sudah ada |
| `idn paket tambah <nama> <sumber> [versi] [--sha256 <hex>]` | Menambah atau memperbarui dependensi di manifest |
| `idn paket hapus <nama>` | Menghapus dependensi dari manifest, lock, dan cache |
| `idn paket daftar` | Menampilkan dependensi terurut berdasarkan nama |
| `idn paket pasang [--izinkan-http]` | Memasang seluruh dependensi dan menulis `idn.lock` |
| `idn paket help` | Menampilkan bantuan |

`<sumber>` wajib diawali `path:`, `git:`, `http:`, atau `https:`. Untuk sumber `http:`/`https:`, checksum SHA-256 (64 digit hex) wajib diisi lewat `--sha256 <hex>` atau field `sha256` di manifest. URL `http://` dan pengalihan ke `http://` ditolak kecuali `idn paket pasang --izinkan-http`. Contoh:

```bash
idn paket tambah bantu path:deps/bantu 1.0.0
idn paket tambah alat git:https://github.com/contoh/alat.git v1.2.0
idn paket tambah lokal path:../paket-lokal
```

Jika versi tidak diberikan, kolom versi kosong. Untuk `git:`, nilai versi dipakai sebagai ref `git checkout` (tag, branch, atau commit).

## 3. Manifest `idn.toml`

`idn paket init` membuat manifest awal:

```toml
[paket]
nama = "proyek_saya"
versi = "1.0.0"
```

Bagian `[paket]` mendukung key:

| Key | Wajib | Keterangan |
|---|---|---|
| `nama` | Ya | Nama paket; harus identifier aman |
| `versi` | Ya | Versi paket |
| `deskripsi` | Tidak | Deskripsi singkat |
| `utama` | Tidak | Berkas utama relatif terhadap direktori paket |

Dependensi ditulis di `[dependensi]`:

```toml
[paket]
nama = "aplikasi"
versi = "1.0.0"
deskripsi = "Contoh aplikasi IDN"
utama = "main.idn"

[dependensi]
bantu = { path = "deps/bantu", versi = "1.0.0" }
alat = { git = "https://github.com/contoh/alat.git", versi = "v1.2.0" }
```

Bentuk ringkas juga diterima:

```toml
[dependensi]
bantu = "path:deps/bantu"
alat = "git:https://github.com/contoh/alat.git"
```

Aturan nama paket:

- Tidak kosong, bukan `.` atau `..`, tidak mengandung `/` atau `\`.
- Karakter pertama huruf (`a-z`, `A-Z`) atau `_`.
- Karakter berikutnya boleh huruf, angka, `_`, `-`, atau `.`.

Parser manifest mengabaikan baris kosong dan komentar `#`, hanya mengenal tabel `[paket]` dan `[dependensi]`, serta menolak key atau format yang tidak dikenal.

## 4. Berkas Utama Paket

Urutan pencarian berkas utama saat impor:

1. `utama` di `idn.toml` paket, jika diisi (harus berada di dalam direktori paket).
2. `index.idn`.
3. `main.idn`.
4. `<nama_paket>.idn`.

Paket dapat berada di subdirektori dan memiliki dependensi sendiri. `idn paket pasang` membaca manifest setiap dependensi, memasang dependensi transitif, dan mendeteksi siklus.

## 5. Cache dan Lock

- Cache: `.idn/paket/<nama>/`.
- Lock: `idn.lock` berisi entri terurut berdasarkan nama dengan kolom `nama`, `sumber`, `versi`, `revisi`, `path`, dan `depends`.

Contoh lock (kolom dipisah tab; kolom terakhir adalah daftar dependensi dipisah koma, atau kosong):

```text
# idn.lock
bantu	path:deps/bantu	1.0.0	<hash-sha256>	.idn/paket/bantu	
```

Setiap `pasang` membersihkan cache paket terkait sebelum menyalin/mengkloning ulang. Untuk sumber `path:`, `revisi` adalah hash SHA-256 isi direktori; untuk `git:`, `revisi` adalah commit HEAD setelah checkout.

Batasan keamanan dan perilaku:

- Sumber `path:` harus berupa direktori; symlink dan jenis berkas khusus ditolak.
- Saat menyalin, direktori `.git` dan `.idn` dilewati.
- Path dependensi tidak boleh keluar dari direktori tujuan.
- Dependensi dengan nama sama tetapi sumber/versi berbeda menghasilkan error konflik.
- Dependensi melingkar menghasilkan error yang menampilkan rantai siklus.

## 6. Impor Paket Saat Runtime

`idn run`, `idn vm`, dan `idn debug` memanggil pencarian proyek berbasis `idn.toml`:

- Modul dicari berurutan: modul lokal (`./`/`../`), paket dari `idn.lock`, lalu modul bawaan.
- Nama paket yang belum terpasang atau tidak ada di lock menghasilkan error impor.
- Relokasi proyek tidak memerlukan perubahan kode sumber; cukup jalankan `idn paket pasang` di lokasi baru.

## 7. Contoh Proyek

Direktori `examples/paket/` berisi contoh proyek dengan dependensi lokal:

```bash
cd examples/paket
idn paket pasang
idn run main.idn
```

Keluaran yang diharapkan:

```text
Halo dari paket, IDN!
Hasil 6 * 7: 42
```

## 8. Menghapus dan Membersihkan

```bash
idn paket hapus bantu
```

Perintah ini menghapus `bantu` dari `idn.toml`, menghapus entri `bantu` dari `idn.lock`, dan menghapus `.idn/paket/bantu/`. Untuk membersihkan seluruh cache proyek, hapus direktori `.idn/` (direktori ini diabaikan Git).
