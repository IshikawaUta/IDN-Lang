# Proposal: Model Eksekusi dan Keamanan Konkurensi (v3.2.1)

- **Status:** Disetujui (perbaikan rilis patch)
- **Tanggal:** 2027-01-02

## Masalah

Setiap `tugas(...)` dan setiap handler HTTP saat ini menjalankan evaluator/VM anak di goroutine terpisah secara paralel. Evaluator/VM anak berbagi:

- `Environment` (termasuk closure bersarang),
- `Daftar` (`Elements`), `Peta`, `Instans` (field), `Kelas`/`Modul`,
- callback `stdlib.Config.Call`/`Spawn`,
- stack dan variabel modul yang dimuat.

`Environment` hanya memakai `syncMode` lazy/`RWMutex`; `Daftar`, `Instans`, `Peta` dan banyak operasi baca-ubah tidak menerapkan transaksi atomik. Akibatnya terjadi data race, hasil akhir salah, dan potensi crash. Proposal v3.0 hanya mensyaratkan skeleton echo; keamanan konkurensinya belum dijamin.

## Keputusan

1. **Satu kunci eksekusi global per program** (`object.ExecLock`, mutex eksklusif). Hanya satu goroutine yang menjalankan kode IDN pada satu waktu. Ini berlaku untuk evaluator dan VM, sehingga semua nilai bersama diamankan tanpa menambahkan mutex ke setiap operasi atau mengubah semantik referensi.
2. **Pelepasan kunci saat menunggu.** Kunci dilepas sebelum operasi yang dapat memblokir dan diambil lagi setelah selesai:
   - `tunggu`, `batalkan`, `kirim`, `terima` (kanal),
   - `waktu.tidur`,
   - operasi berkas (`berkas.*`),
   - operasi HTTP (`http.get`, `http.post`, `http.server` saat menunggu permintaan),
   - `masukan` dan `cetak` (I/O).
   Tujuannya agar tugas lain dapat berjalan, `tunggu` tidak deadlock saat menunggu tugas yang butuh kunci, dan server dapat melayani permintaan.
3. **Konteks handler HTTP sendiri.** Setiap permintaan HTTP menjalankan handler lewat konteks eksekusi baru (evaluator/VM anak dengan stack, posisi error, dan variabel yang terisolasi dari stack server) sambil berbagi lock yang sama. Error handler dilaporkan ke klien tanpa merusak konteks server.
4. **Urutan tidak dijamin.** Penjadwalan antar tugas bergantung pada goroutine scheduler Go. Program tidak boleh bergantung pada urutan eksekusi antar tugas tanpa sinkronisasi eksplisit (`tunggu`/kanal). Namun karena kunci global, setiap operasi IDN bersifat atomik terhadap operasi IDN lain; hasil akhir operasi non-komutatif sesuai urutan perolehan kunci.
5. **Batas ukuran.** Permintaan/respons HTTP, berkas arsip, serta ekstraksi paket dibatasi dan menghasilkan error (bukan pemotongan diam-diam). Server HTTP memakai timeout baca/tulis/idle.

## Konsekuensi

- Eksekusi paralel kode IDN tidak menguntungkan performa CPU; konkurensi IDN adalah konkurensi I/O dan penjadwalan. Ini konsisten dengan interpreter tree-walking/VM single-thread.
- Kode yang memanggil `tunggu` pada tugas yang sedang menunggu tugas lain tetap aman karena kunci dilepas saat `tunggu`.
- Handler HTTP berbagi data global secara aman karena setiap pemanggilan kode IDN memegang kunci; data tetap dapat diakses secara berurutan setelah permintaan selesai.
- `syncMode` pada `Environment` dipertahankan sebagai lapisan pengaman tambahan; tidak ada API baru yang memerlukannya.

## Uji

- Test reproduksi 1.1–1.4 di `evaluator/concurrency_test.go` dan `vm/concurrency_test.go`.
- Dijalankan dengan `go test -race -count=20` tanpa race, deadlock, atau crash.
