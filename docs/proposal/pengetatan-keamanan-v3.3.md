# Proposal: Pengetatan Keamanan v3.3.0

- **Status:** Diimplementasikan dan dirilis pada `v3.3.0`
- **Tanggal:** 2027-01-02
- **Dasar:** `TODO-v3.2.1.md` bagian v3.3.0

## 1. Izin akses dari CLI

Menambahkan flag `--tolak=<daftar>` pada perintah `run`, `vm`, `eval`, `repl`, `test`, dan `build`. Daftar izin: `berkas`, `jaringan`, `lingkungan`, `keluar` (dipisah koma). Bentuk `--tolak nilai` juga diterima. Flag boleh muncul sebelum argumen perintah; nama tidak dikenal atau daftar kosong menghasilkan error penggunakan dengan exit code non-nol.

- Nilai bawaan tanpa flag tetap mengizinkan semua izin agar program lama berjalan.
- Bila flag diberikan, izin yang disebut ditolak dan sisanya diizinkan. Beberapa `--tolak` digabung.
- `stdlib.Permissions` yang sama diteruskan ke konfigurasi runtime sehingga tugas, handler HTTP, modul lokal, modul paket, dan modul bawaan mewarisi kebijakan yang sama.
- Perilaku binary hasil `idn build`: `idn build --tolak=...` menanam kebijakan izin ke payload binary (format `<<IDN_PAYLOAD_V2>>`); binary menjalankan program dengan kebijakan itu. Tanpa `--tolak`, binary memakai nilai bawaan (mengizinkan semua). Binary format payload V1 lama tetap dibaca dengan izin default. Binary hasil build tidak menerima `--tolak` saat runtime (argumen diteruskan ke program).
- Pemeriksaan izin tetap dilakukan di `stdlib` seperti v2.4.0: `berkas`, `jaringan`, `lingkungan`, `keluar` menghasilkan error runtime `akses <jenis> tidak diizinkan oleh kebijakan izin` (kelas `KesalahanIzin`).

## 2. Verifikasi paket

- Paket dari `http:`/`https:` wajib memiliki `sha256` 64 digit hex di manifest. Tanpa checksum atau checksum tidak valid, `pasang` gagal sebelum mengunduh. Pesan error menjelaskan cara menambahkan: `idn paket tambah <nama> <sumber> --sha256 <sha256>` atau field `sha256` di `idn.toml`.
- URL `http://` ditolak secara bawaan, termasuk pengalihan dari `https://` ke `http://` atau dari `http://`. Pengguna dapat mengizinkannya secara eksplisit dengan `idn paket pasang --izinkan-http` (berlaku untuk URL awal dan seluruh pengalihan). Pengalihan dibatasi maksimal 10.
- Checksum tidak cocok menghasilkan error yang menyertakan checksum yang diharapkan dan perintah untuk memperbaruinya.
- Perubahan perilaku ini dicatat di panduan migrasi `docs/migrasi-v2-ke-v3.md` bagian v3.3.0 dan `docs/cli.md`.

## Kompatibilitas

- Tidak ada perubahan sintaks bahasa atau skema `idn.toml`/`idn.lock`; hanya perilaku pemasangan paket URL yang lebih ketat dan flag CLI baru.
- Program lama tanpa `--tolak` dan tanpa paket URL tetap berjalan seperti sebelumnya.
