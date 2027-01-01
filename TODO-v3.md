# Todo List IDN: Menuju Kelas Bahasa Pemrograman Umum

- **Posisi awal:** v2.1.0
- **Mulai dari:** Fase 22
- **Status:** Fase 26 selesai diimplementasikan; verifikasi coverage 76,8% (di bawah 80%) dan fuzz/CI/tag v3.0.0 belum selesai

## Tujuan dan Batasan

Menutup kesenjangan fitur terbesar antara IDN dan bahasa dinamis populer seperti Python atau JavaScript. Kesetaraan penuh dalam ekosistem dan performa bukan target yang realistis dalam satu rilis.

## Aturan Kerja

- Aturan eksekusi, keamanan, dan laporan di `AGENTS.md` tetap berlaku.
- Fase dikerjakan berurutan.
- Hanya fase yang akan dikerjakan yang dirinci. Rinci fase berikutnya setelah fase sebelumnya selesai, dan minta persetujuan pengguna sebelum memulainya.
- Setiap fitur bahasa berlaku di evaluator **dan** VM, disertai test paritas.
- Setiap fitur memperbarui `docs/bahasa.md`, formatter, LSP, dan contoh bila terdampak.
- Tulis proposal singkat di `docs/proposal/` dan minta persetujuan sebelum mengubah sintaks.

## Fase 22: Fondasi Mutu (v2.2.0)

Tujuan: membuktikan evaluator dan VM berperilaku sama sebelum fitur baru ditambahkan. Fase ini tidak menambah fitur bahasa.

### 22.1 Test konformansi
Berkas: `examples/examples_test.go`, `examples/testdata/`

- [x] Jalankan setiap contoh, termasuk program multi-berkas dan paket, di evaluator dan VM.
- [x] Simpan output dan exit code yang diharapkan sebagai berkas *golden*.
- [x] Tambahkan kasus error: sintaks, runtime, `lempar` tak tertangkap, impor melingkar, dan batas rekursi.
- [x] Gunakan input simulasi, serta kendalikan angka acak dan waktu.

**Lulus jika:** output, pesan error, baris, kolom, jejak pemanggilan, dan exit code identik. Contoh baru tanpa berkas *golden* menggagalkan test.

### 22.2 Fuzz diferensial
Berkas: `vm/differential_fuzz_test.go`

- [x] Jalankan program yang sama di evaluator dan VM, lalu bandingkan hasilnya.
- [x] Nonaktifkan akses berkas, jaringan, `tidur`, dan sumber acak selama fuzz.
- [x] Beri batas langkah atau waktu agar perulangan tak berujung tidak menggantung test.
- [x] Jadikan setiap perbedaan yang ditemukan sebagai seed regresi.

**Lulus jika:** fuzz berjalan 5 menit tanpa perbedaan, panic, atau hang.

### 22.3 Pemeriksaan di CI
Berkas: `.github/workflows/ci.yml`

- [x] Jalankan `go test -race ./...`.
- [x] Jalankan `govulncheck ./...` dengan versi yang dikunci.

**Lulus jika:** tidak ada *data race* dan tidak ada kerentanan yang terjangkau kode.

### 22.4 Lintas sistem operasi
Berkas: `.github/workflows/ci.yml`, `.gitattributes`

- [x] Jalankan test di Linux, macOS, dan Windows.
- [x] Tangani perbedaan akhir baris dan pemisah path.

**Lulus jika:** ketiga sistem operasi lulus tanpa melewati test paritas.

### 22.5 Baseline benchmark
Berkas: `evaluator/benchmark_test.go`, `vm/benchmark_test.go`, `.github/workflows/ci.yml`

- [x] Tambahkan benchmark pemanggilan fungsi, perulangan, daftar, peta, teks, dan metode.
- [x] Bandingkan commit dasar dan commit baru pada runner yang sama, minimal 5 kali, dengan `benchstat`.

**Lulus jika:** CI gagal bila median waktu atau alokasi memburuk lebih dari 20%.

### 22.6 Penutupan
- [x] Perbaiki semua perbedaan evaluator dan VM. Jika perilaku yang benar tidak jelas dari `docs/bahasa.md`, tanyakan.
- [x] Perbarui `CHANGELOG.md` dan buat laporan fase.
- [x] Minta persetujuan sebelum membuat tag `v2.2.0`.

## Fase 23: Kenyamanan Sintaks (v2.3)
- [x] 23.0 Putuskan penanganan keyword baru agar kode lama tidak rusak: keyword kontekstual, atau tunda ke v3.
- [x] 23.1 Operator `+=`, `-=`, `*=`, `/=`, `%=`.
- [x] 23.2 Interpolasi teks, misalnya `"Halo ${nama}"`, tanpa mengubah arti teks lama yang memuat `${`.
- [x] 23.3 Parameter default, argumen bernama, dan parameter variadik.
- [x] 23.4 Blok `akhirnya` pada `coba`/`tangkap`.
- [x] 23.5 Rentang angka, misalnya `rentang(0, 10)`, tanpa membuat daftar penuh.
- [x] 23.6 Destrukturisasi daftar dan peta.
- [x] 23.7 Percabangan `pilih`/`kasus`.

## Fase 24: Pustaka Standar (v2.4)
- [x] 24.1 Rancang model izin untuk akses berkas, jaringan, dan lingkungan, termasuk perilaku bawaan yang tidak merusak program lama.
- [x] 24.2 `json`: urai dan susun.
- [x] 24.3 `sistem`: argumen program, variabel lingkungan, dan exit code.
- [x] 24.4 `path` dan `berkas`: direktori, tambah isi, hapus, dan pembacaan per baris.
- [x] 24.5 `regex`.
- [x] 24.6 `http`: klien dengan timeout, lalu server sederhana.
- [x] 24.7 `uji`: asersi dan perintah `idn test`.
- [x] 24.8 `kripto` dasar: hash dan acak yang aman.

## Fase 25: Tipe dan OOP (v2.5)
- [x] 25.1 Anotasi tipe opsional untuk variabel, parameter, dan nilai kembalian.
- [x] 25.2 Perintah `idn cek` untuk pemeriksaan tipe statis.
- [x] 25.3 `antarmuka` (interface).
- [x] 25.4 Anggota statis dan anggota privat.
- [x] 25.5 `enum`.
- [x] 25.6 Hierarki error: kelas error bawaan dan `tangkap` berdasarkan tipe.

## Fase 26: Perubahan Mayor dan Konkurensi (v3.0)
- [x] 26.1 Tipe bilangan bulat terpisah (*breaking change*).
- [x] 26.2 Putuskan model konkurensi: `async`/`tunggu` atau tugas ringan dengan kanal.
- [x] 26.3 Pastikan environment, modul, dan koleksi aman dari *data race*.
- [x] 26.4 Timeout, pembatalan, dan penanganan error antar tugas.
- [x] 26.5 Operasi I/O dan HTTP yang tidak memblokir tugas lain.
- [x] 26.6 Perbarui `idn migrasi` untuk v2 ke v3.

## Fase 27: Performa (v3.x)
- [ ] 27.1 Profil evaluator dan VM untuk mencari titik lambat.
- [ ] 27.2 Resolusi variabel ke indeks slot saat kompilasi.
- [ ] 27.3 Kurangi alokasi nilai dan optimalkan pemanggilan fungsi.
- [ ] 27.4 Constant folding dan optimasi bytecode.
- [ ] 27.5 Jadikan VM default setelah paritasnya terbukti.
- [ ] 27.6 Kompilasi program menjadi satu binary.

## Fase 28: Tooling dan Ekosistem (v3.x)
- [ ] 28.1 LSP: autocomplete, go to definition, rename, dan diagnostik tipe.
- [ ] 28.2 Ekstensi VS Code dengan syntax highlighting.
- [ ] 28.3 Debugger melalui Debug Adapter Protocol.
- [ ] 28.4 `idn doc` untuk membuat dokumentasi dari kode.
- [ ] 28.5 Package registry dengan versi semantik dan verifikasi checksum.
- [ ] 28.6 Playground web berbasis WebAssembly.
- [ ] 28.7 Situs dokumentasi dan tutorial bertahap.

## Definisi Selesai per Fase

- [ ] Test, lint, dan fuzz lulus.
- [ ] Paritas evaluator dan VM terverifikasi.
- [ ] Dokumentasi, contoh, dan `CHANGELOG.md` diperbarui.
- [ ] Laporan fase dibuat di `docs/laporan/`.
- [ ] Rilis hanya setelah pengguna menyetujui tag.