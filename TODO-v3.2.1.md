# Todo List Perbaikan IDN setelah v3.2.0

- **Posisi awal:** v3.2.0
- **Status:** v3.2.1 dan v3.3.0 selesai dan terverifikasi; tag `v3.2.1` terbit di `8bf97c1` dan tag `v3.3.0` terbit di `321b9e6`
- **Dasar:** temuan direproduksi dengan test `-race`, diperbaiki di `d4291ae`, dan diverifikasi pada rilis `v3.2.1`.

## Aturan Kerja

- Aturan di `AGENTS.md` tetap berlaku.
- Tidak ada fitur baru selain yang tercantum di sini.
- Tulis test yang gagal sebelum memperbaiki. Jika temuan tidak dapat direproduksi, laporkan beserta alasannya.
- Setiap perbaikan berlaku di evaluator **dan** VM.
- Minta persetujuan pengguna sebelum membuat atau mendorong tag.

## v3.2.1: Keamanan Konkurensi

### 1. Reproduksi
Berkas: `evaluator/concurrency_test.go`, `vm/concurrency_test.go`

- [x] 1.1 Kirim minimal 100 permintaan HTTP serentak ke handler yang memanggil fungsi dan mengubah data bersama.
- [x] 1.2 Jalankan beberapa tugas yang menambah elemen ke satu daftar.
- [x] 1.3 Jalankan beberapa tugas yang menulis field pada satu instans.
- [x] 1.4 Uji closure dengan scope bertingkat yang diakses dari beberapa tugas.
- [x] 1.5 Jalankan dengan `go test -race -count=20` dan catat hasilnya.

### 2. Perbaikan
Berkas: `evaluator/`, `vm/`, `object/`, `stdlib/http_module.go`

- [x] 2.1 Tulis proposal singkat model eksekusi. Usulan: satu kunci global per program, sehingga hanya satu tugas atau handler menjalankan kode IDN pada satu waktu.
- [x] 2.2 Lepaskan kunci saat `tunggu`, operasi kanal, `tidur`, I/O, HTTP, dan selama server menunggu permintaan.
- [x] 2.3 Beri setiap handler HTTP konteks eksekusi sendiri (call stack dan posisi error).
- [x] 2.4 Dokumentasikan jaminan dan batasannya di `docs/bahasa.md`, termasuk bahwa urutan antar tugas tidak dijamin.

**Lulus jika:** test 1.1 sampai 1.4 lulus 20 kali dengan `-race`, tanpa deadlock atau crash, dan hasil akhirnya sesuai harapan.

### 3. Batas Ukuran
Berkas: `stdlib/http_module.go`, `paket/paket.go`

- [x] 3.1 Hasilkan error, bukan memotong diam-diam, saat isi permintaan, respons, atau berkas dalam arsip melewati batas.
- [x] 3.2 Batasi total ukuran dan jumlah berkas hasil ekstraksi arsip.
- [x] 3.3 Tambahkan timeout baca, tulis, dan idle pada server HTTP.

**Lulus jika:** setiap batas memiliki test untuk nilai tepat di batas dan di atasnya.

### 4. Rilis
- [x] 4.1 Test, lint, fuzz diferensial 5 menit, benchmark, dan CI lulus.
- [x] 4.2 Perbarui `CHANGELOG.md`, versi, dan buat laporan.
- [x] 4.3 Setelah disetujui, buat tag `v3.2.1` (sudah terbit, annotated, menunjuk `8bf97c1`).

## v3.3.0: Pengetatan Keamanan

Dipisahkan karena menambah fitur dan mengubah perilaku.

### 5. Izin akses dari CLI
Berkas: `cmd/idn/`, `stdlib/config.go`

- [x] 5.1 Tambahkan flag, misalnya `--tolak=berkas,jaringan,lingkungan,keluar`, untuk `run`, `vm`, `eval`, `repl`, dan `test`.
- [x] 5.2 Nilai bawaan tetap mengizinkan semua agar program lama berjalan.
- [x] 5.3 Pastikan tugas, handler, modul, dan paket mewarisi izin yang sama.
- [x] 5.4 Tentukan dan dokumentasikan perilaku binary hasil `idn build`.

**Lulus jika:** setiap izin yang ditolak memiliki test di evaluator dan VM.

### 6. Verifikasi paket
Berkas: `paket/paket.go`, `docs/`

- [x] 6.1 Wajibkan `sha256` untuk paket dari URL.
- [x] 6.2 Tolak URL `http://`, termasuk lewat pengalihan, kecuali pengguna mengizinkannya secara eksplisit.
- [x] 6.3 Berikan pesan error yang menjelaskan cara menambahkan checksum, dan catat perubahan ini di panduan migrasi.

**Lulus jika:** paket tanpa checksum, dengan checksum salah, atau lewat `http://` ditolak.

### 7. Rilis
- [x] 7.1 Test, lint, benchmark, dan CI lulus.
- [x] 7.2 Perbarui `CHANGELOG.md`, versi, dan buat laporan.
- [x] 7.3 Setelah disetujui, buat tag `v3.3.0` (sudah terbit, annotated, menunjuk `321b9e6`).