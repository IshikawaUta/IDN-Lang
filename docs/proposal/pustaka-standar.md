# Proposal Fase 24: Pustaka Standar (v2.4)

- **Tanggal:** 2027-01-01
- **Status:** Disetujui pengguna; diimplementasikan pada Fase 24
- **Baseline:** v2.3.0 (`ff0d3a8`)
- **Ruang lingkup:** Fase 24 saja; tidak ada perubahan sintaks bahasa dan tidak ada breaking change program v2 yang valid.

## Prinsip

- Modul baru tersedia melalui `impor "nama_modul"`.
- Semua akses berkas, jaringan, lingkungan, dan keluar proses melewati model izin di `stdlib.Config`.
- Perilaku default CLI tetap permisif agar program lama tidak rusak; embedder dapat membatasi lewat `stdlib.Permissions`.
- Semua fungsi memvalidasi jumlah/tipe argumen dan menghasilkan error IDN berbahasa Indonesia.
- Test tersedia untuk evaluator dan VM; modul tidak boleh mengimpor `evaluator`.

## 24.1 Model Izin

`stdlib.Config` mendapat field `Permissions *Permissions`. Jika `nil`, semua izin aktif (kompatibel dengan perilaku lama). Jika non-nil, akses diperiksa per kategori:

```go
type Permissions struct {
    Berkas      bool
    Jaringan    bool
    Lingkungan  bool
    Keluar      bool
}
```

- `berkas`: baca/tulis/tambah/hapus/daftar direktori dan pembacaan baris; juga modul `berkas` lama.
- `jaringan`: klien HTTP dan server HTTP.
- `lingkungan`: membaca/menulis variabel lingkungan dan argumen program? Usulan: argumen selalu boleh (tidak sensitif), `lingkungan` untuk `sistem.lingkungan` dan `sistem.atur_lingkungan`.
- `keluar`: `sistem.keluar(kode)`.
- Pelanggaran izin menghasilkan error runtime IDN yang tidak dapat ditangkap `coba`/`tangkap`? Usulan: dapat ditangkap seperti error runtime lain; hanya `sistem.keluar` yang tidak dapat ditangkap (menghentikan program dengan kode keluar).
- CLI menyediakan default permisif; opsi `idn run --izin=berkas,jaringan` tidak ditambahkan pada Fase 24 (embedder mengatur lewat API Go). Mohon setuju atau minta flag CLI.

## 24.2 Modul `json`

- `json.urai(teks)` -> nilai IDN: objek JSON menjadi `Peta` (urutan kunci dipertahankan), array menjadi `Daftar`, string `Teks`, angka `Angka`, boolean `Boolean`, `null` `Kosong`.
- `json.susun(nilai)` -> Teks JSON ringkas (tanpa indentasi); objek `Peta` disusun sesuai urutan penyisipan.
- Nilai yang tidak dapat disusun (fungsi, modul, instans, siklus, angka NaN/Inf) menghasilkan error.
- JSON tidak valid atau angka di luar jangkauan menghasilkan error.

## 24.3 Modul `sistem`

- `sistem.argumen()` -> `Daftar` Teks berisi argumen program (argumen setelah path berkas untuk `idn run`/`idn vm`; kosong untuk `eval`/`repl`/`debug`).
- `sistem.lingkungan(nama)` -> `Teks` atau `kosong` jika tidak ada.
- `sistem.atur_lingkungan(nama, nilai)` -> `Kosong`; menulis variabel lingkungan.
- `sistem.keluar(kode)` -> menghentikan program dengan exit code `kode` (bilangan bulat 0..255); tidak ditangkap `tangkap`; `kode` di luar rentang menghasilkan error.
- Argumen program diambil dari `Config.Args`; default `nil`. CLI mengisi dari argumen setelah path berkas.
- `Config.LookupEnv`/`SetEnv` dapat diinjeksi untuk test; default `os.LookupEnv`/`os.Setenv`.

## 24.4 Modul `path` dan Perluasan `berkas`

Modul baru `path` (operasi string path, tidak mengakses berkas):

- `path.gabung(a, b, ...)` -> gabungan segmen dengan separator OS.
- `path.nama(path)` -> nama berkas terakhir.
- `path.direktori(path)` -> direktori induk.
- `path.ekstensi(path)` -> ekstensi termasuk titik, atau string kosong.
- `path.absolut(path)` -> path absolut.

Perluasan modul `berkas` (tunduk izin `berkas`):

- `berkas.tambah(path, isi)` -> menambahkan isi ke akhir berkas (membuat jika belum ada).
- `berkas.hapus(path)` -> menghapus berkas.
- `berkas.baris(path)` -> `Daftar` Teks per baris (tanpa newline; baris kosong dipertahankan).
- `berkas.direktori(path)` -> `Daftar` Teks nama entri direktori (urut nama, tanpa `.`/`..`).
- Perilaku `baca`, `tulis`, `ada` dipertahankan dan tunduk izin `berkas`.

## 24.5 Modul `regex`

Menggunakan sintaks regexp Go (`regexp`):

- `regex.cocok(pola, teks)` -> Boolean apakah pola ditemukan.
- `regex.cari(pola, teks)` -> Teks kecocokan pertama atau `kosong`.
- `regex.ganti(pola, teks, pengganti)` -> Teks dengan semua kecocokan diganti.
- `regex.pisah(pola, teks)` -> `Daftar` Teks hasil pemisahan.
- Pola tidak valid menghasilkan error.

## 24.6 Modul `http`

- Klien:
  - `http.get(url, timeout?)` -> `Peta` `{"status": Angka, "isi": Teks}`.
  - `http.post(url, isi, timeout?)` -> `Peta` yang sama.
  - `timeout` dalam detik (Angka), default 10; harus positif.
  - Error jaringan/timeout menghasilkan error runtime IDN.
- Server sederhana:
  - `http.server(port, handler)` mendengarkan di `port` (0..65535) dan memanggil `handler` untuk setiap request.
  - `handler` menerima `Peta` `{"metode": Teks, "path": Teks, "isi": Teks}` dan mengembalikan Teks (body, status 200) atau Peta `{"status": Angka, "isi": Teks}`.
  - `http.server` blocking sampai server dihentikan proses; error bind/port menghasilkan error.
- Semua akses tunduk izin `jaringan`. Test memakai `httptest` dari Go untuk klien; server diuji dengan port tidak valid dan validasi izin (tidak menjalankan server tanpa batas di unit test).

## 24.7 Modul `uji` dan Perintah `idn test`

Modul `uji` (asersi):

- `uji.sama(aktual, harapan)` -> `Kosong`, error jika `aktual != harapan` memakai aturan `==`.
- `uji.tidak_sama(aktual, harapan)`.
- `uji.benar(kondisi)` -> error jika kondisi salah.
- `uji.salah(kondisi)` -> error jika kondisi benar.
- `uji.gagal(pesan)` -> selalu error.
- Pesan error asersi berbahasa Indonesia dan menyertakan nilai aktual/harapan.

Perintah CLI `idn test [path...]`:

- Tanpa argumen, memindai direktori kerja saat ini. Path dapat berupa berkas atau direktori.
- Berkas uji yang dijalankan adalah berkas `.idn` dengan akhiran `_uji.idn`; direktori dipindai rekursif dengan melewati `.git`, `.idn`, dan `vendor`.
- Setiap berkas dijalankan di evaluator terisolasi dengan environment stdlib; fungsi tingkat atas bernama berawalan `uji_` yang dapat dipanggil tanpa argumen dijalankan sebagai test.
- Test yang selesai tanpa error dihitung lulus; error runtime/sintaks dihitung gagal dan ditampilkan.
- Ringkasan: `Lulus: N, Gagal: M`; exit code 0 jika semua lulus, 1 jika ada kegagalan atau error baca/parse.
- Jika tidak ada berkas uji ditemukan: exit code 1 dengan pesan jelas.
- `idn test` tidak memakai VM pada Fase 24; evaluator dijalankan dengan izin default CLI.
- Perlu keputusan: apakah konvensi nama berkas `_uji.idn` dan prefix `uji_` disetujui, atau pakai `_test.idn`/`test_`?

## 24.8 Modul `kripto`

- `kripto.sha256(teks)` -> Teks hex huruf kecil.
- `kripto.sha512(teks)` -> Teks hex huruf kecil.
- `kripto.acak(banyak)` -> Teks berisi `banyak` byte acak aman dalam bentuk hex (panjang `2*banyak`); `banyak` harus bilangan bulat non-negatif.
- `kripto.acak_angka(maks)` -> Angka bulat acak seragam `0..maks-1`; `maks` harus bilangan bulat positif.
- Menggunakan `crypto/sha256`, `crypto/sha512`, dan `crypto/rand`; kegagalan sumber acak menghasilkan error.

## Pertanyaan Persetujuan

1. Setujui model izin `stdlib.Permissions` dengan default permisif dan tanpa flag CLI baru pada Fase 24?
2. Setujui daftar fungsi modul `json`, `sistem`, `path`, `berkas`, `regex`, `http`, `uji`, `kripto` seperti di atas?
3. Setujui konvensi test `*_uji.idn` dan fungsi `uji_*` untuk `idn test`?
4. Setujui `sistem.keluar` tidak dapat ditangkap `tangkap` dan menghentikan program dengan exit code?

## Rencana Verifikasi Setelah Persetujuan

- Implementasi modul di `stdlib/` tanpa impor `evaluator`; test unit per modul dengan injeksi `Config` (args, env, izin, httptest).
- Test evaluator dan VM untuk modul baru, `idn test` end-to-end, dan error izin.
- Formatter/LSP: tidak ada sintaks baru; tambahkan dokumentasi completion/hover modul dan fungsi baru.
- Perbarui `docs/bahasa.md`, `docs/cli.md`, `docs/tutorial.md`, `docs/arsitektur.md`, `README.md`, `CHANGELOG.md`, versi `2.4.0`, contoh, `TODO-v3.md`, dan laporan fase.
- Jalankan `make verify-version`, `go test ./...`, `go test -race ./...`, `golangci-lint run`, fuzz diferensial 5 menit, coverage minimal 80%, dan benchmark gate.
- Tag `v2.4.0` hanya dibuat setelah persetujuan pengguna.
