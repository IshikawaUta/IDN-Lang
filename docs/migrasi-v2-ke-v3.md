# Panduan Migrasi IDN v2 ke v3

**Rilis:** IDN v3.0.0 (diperbarui untuk v3.3.0)

## 1. Ringkasan Breaking Change

- Literal tanpa titik desimal kini bertipe `Bulat` (`int64`); literal dengan titik bertipe `Angka` (`float64`).
- `tipe(1)` menghasilkan `"bulat"`; `tipe(1.0)` menghasilkan `"angka"`.
- `/` selalu menghasilkan `Angka` (`5 / 2 == 2.5`); `%` hanya untuk `Bulat`; overflow `int64` menghasilkan error.
- Indeks daftar/rentang/enum hanya menerima `Bulat`.
- `panjang`, `rentang`, `acak_angka`, `matematika.bulat`, `waktu.sekarang`, status `http`, `cari`, dan angka integer JSON memakai/menghasilkan `Bulat`.
- Anotasi `Bulat` hanya menerima `Bulat`; anotasi `Angka` menerima `Bulat` dan `Angka`.
- `ke_angka` selalu menghasilkan `Angka`; gunakan `ke_bulat` untuk `Bulat`.

## 2. Migrasi Manual

1. Jalankan `idn cek` dan `idn test` untuk menemukan anotasi/tipe yang perlu disesuaikan.
2. Ganti perbandingan `tipe(x) == "angka"` menjadi `tipe(x) == "angka" || tipe(x) == "bulat"` bila menerima angka bulat.
3. Ganti `%` pada `Angka` dengan operasi Bulat atau `ke_bulat`/`matematika` sesuai kebutuhan.
4. Ganti indeks `Angka` pecahan dengan `Bulat` (literal bulat/`ke_bulat`).
5. Perbarui `matematika.bulat`/`ke_angka` yang bergantung pada tipe hasil.
6. Proyek yang memakai konkurensi dapat memakai `tugas`, `tunggu(tugas, detik?)`, `batalkan`, `kanal`, `kirim`, `terima`, `tutup`.

`idn migrasi [--check] [path...]` tetap memvalidasi `.idn`, `idn.toml`, dan `idn.lock`; skema `idn.toml`/`idn.lock` v1 dipertahankan pada v3.0.0. Migrasi kode bersifat manual karena perubahan tipe angka membutuhkan peninjauan semantik.

## 3. Perubahan Keamanan v3.3.0

- Paket dari `http:`/`https:` kini wajib memiliki checksum `sha256` 64 digit hex. Tambahkan dengan `idn paket tambah <nama> <sumber> [versi] --sha256 <hex>` atau field `sha256 = "<hex>"` di `idn.toml`. Tanpa checksum, `idn paket pasang` gagal sebelum mengunduh.
- URL `http://` ditolak secara bawaan, termasuk pengalihan dari `https://`/`http://` ke `http://`. Bila memang diperlukan, jalankan `idn paket pasang --izinkan-http`. Disarankan tetap memakai `https://`.
- Checksum yang tidak cocok menghasilkan error beserta perintah `idn paket tambah ... --sha256 <checksum>` untuk memperbaruinya.
- Program dapat menolak akses lewat flag `--tolak=berkas,jaringan,lingkungan,keluar` pada `run`, `vm`, `eval`, `repl`, `test`, dan `build`; nilai bawaan tetap mengizinkan semua. Binary hasil `idn build --tolak=...` menyimpan kebijakan izin tersebut.
