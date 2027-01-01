# Proposal Fase 26: Perubahan Mayor dan Konkurensi (v3.0)

- **Tanggal:** 2027-01-01
- **Status:** Disetujui pengguna (timeout bentuk `tunggu(tugas, detik?)`); diimplementasikan pada Fase 26
- **Baseline:** v2.5.0 (`b4e2969`)
- **Ruang lingkup:** Fase 26; breaking change mayor v3.0 dan fitur konkurensi.

## Prinsip

- v3.0 adalah rilis mayor; breaking change didokumentasikan di `docs/migrasi-v2-ke-v3.md` dan ditangani `idn migrasi`.
- Evaluator dan VM harus berperilaku sama untuk semua fitur; test paritas dan fuzz diferensial diperluas.
- Keamanan data race: `go test -race ./...` wajib lulus; environment/modul/koleksi yang dibagi antar tugas diamankan (mutex/salinan snapshot).
- Tidak ada dual-runtime permanen atau flag `--kompatibel-v2`; `idn migrasi` menjadi pintu migrasi resmi.

## 26.1 Tipe Bilangan Bulat Terpisah (Breaking Change)

Usulan model angka:

- Dua tipe angka: `Bulat` (bilangan bulat 64-bit, `int64`) dan `Pecahan`/`Angka` (float64).
- Literal tanpa titik desimal menjadi `Bulat`; literal dengan titik desimal menjadi `Angka` (float64). Contoh: `1` bertipe `Bulat`, `1.0` bertipe `Angka`.
- Operator:
  - `Bulat + - * % Bulat` menghasilkan `Bulat`; pembagian `/` pada dua `Bulat` menghasilkan `Bulat` dengan pembagian bulat truncating? **Usulan:** `/` selalu menghasilkan `Angka` (float64) agar `5 / 2 = 2.5` tetap seperti v2, sedangkan operator `//`? Tidak ditambahkan pada Fase 26? Mohon pilih: (A) `5 / 2` menghasilkan `Angka` 2.5 (kompatibel v2), `Bulat // Bulat`? atau (B) `/` pada dua Bulat menghasilkan Bulat (breaking lebih besar). Usulan: `/` selalu menghasilkan `Angka` 2.5 dan `%` hanya untuk `Bulat` (modulus bulat); `5.5 % 2` menjadi error atau dipertahankan? Usulan: `%` hanya `Bulat`; `Angka %` error tipe.
  - Campuran `Bulat` dan `Angka` dalam aritmetika menghasilkan `Angka` (promosi ke float64).
  - Perbandingan `Bulat` vs `Angka` membandingkan nilai numerik; `==` antara `1` dan `1.0` benar? Usulan: ya, numerik; `tipe(1)` = `"bulat"`, `tipe(1.0)` = `"angka"` (atau `"pecahan"`? usulan tetap `"angka"` untuk float64 agar `Angka` dipertahankan sebagai nama tipe Pecahan? Mohon pilih nama tipe: `Bulat` dan `Angka` (float64)).
  - Indeks daftar/peta/rentang/enum menerima `Bulat`; `Angka` pecahan pada indeks menghasilkan error (saat ini error "harus bilangan bulat"; sekarang `1.0` tidak diterima sebagai indeks? Usulan: terima `Angka` yang bernilai bulat? Untuk memudahkan kompatibilitas v2, terima `Bulat` dan `Angka` dengan nilai bulat? Tapi itu menghilangkan pemisahan; usulan: indeks hanya `Bulat`; `Angka` dengan nilai bulat ditolak "indeks harus bertipe Bulat".)
  - `panjang` mengembalikan `Bulat`; `rentang` menerima `Bulat`; `bulat()` di `matematika` menerima `Angka` dan mengembalikan `Bulat`? `bulat` existing returns Angka; v3 should return Bulat.
  - `ke_angka` mengembalikan `Angka` (float64) atau `Bulat` jika input Bulat; usulan: `ke_bulat` baru? Mohon setuju fungsi `ke_bulat(x)` dan `ke_angka` selalu `Angka` (float).
  - JSON: angka integer diurai menjadi `Bulat`, angka pecahan menjadi `Angka`; `susun` menyusun keduanya.
  - `acak_angka` mengembalikan `Bulat`.
  - `matematika.bulat` mengembalikan `Bulat`; `pi` tetap `Angka`.
  - `math.Mod` tidak lagi untuk Bulat; `%` Bulat memakai sisa bulat Go.
  - Overflow `int64` pada literal/operasi menghasilkan error runtime `nilai bulat di luar jangkauan` (bukan wrap-around).
  - `tipe` mengembalikan `"bulat"` untuk Bulat dan `"angka"` untuk float64; anotasi tipe `Bulat` dan `Angka` ditambahkan; anotasi `Angka` menerima `Bulat`? Usulan: `Angka` menerima hanya float64? Atau promosi? Mohon pilih: anotasi `Angka` menerima `Bulat` dan `Angka` (numerik), anotasi `Bulat` hanya `Bulat`.
- String tampilan `Bulat` tanpa `.0`; `Angka` `2.0` ditampilkan `2` seperti v2 (perlu keputusan: `2.0` di v3 tampil `2` atau `2.0`? Usulan `2` untuk kompatibilitas tampilan).

## 26.2 Model Konkurensi

Pilihan:
- **Opsi A (usulan):** `async fungsi`? / tugas ringan dengan `tugas fungsi() { ... }` dan `tunggu`? Sintaks keyword `async`/`tunggu` vs `tugas`/`tunggu`? Usulan sintaks IDN: `tugas fungsi(...) { ... }`? Lebih ringkas: `mulai fungsi() { ... }`? 
- **Opsi B:** keyword `async`/`tunggu` (istilah umum, tapi bukan bahasa Indonesia).
- **Usulan:** `tugas { ... }`? Perlu nilai tugas yang dapat ditunggu:
  ```idn
  var t = tugas(fungsi() { kembalikan 1 + 2 })
  var hasil = tunggu t
  ```
  `tugas(expr)` menerima fungsi tanpa parameter dan mengembalikan nilai tugas; `tunggu t` menunggu selesai dan mengembalikan hasil atau melempar error. `tugas` dan `tunggu` adalah keyword kontekstual (identifier tetap valid di luar posisi).
  Kanal: `kanal()` membuat kanal; `kirim(k, nilai)`, `terima(k)` (blocking), `tutup(k)`? Usulan minimal Fase 26: `tugas`, `tunggu`, `kanal`, `kirim`, `terima`, `tutup` (opsional).
- Timeout/pembatalan: `tunggu t, timeout`? Usulan: `tunggu(t, detik?)`? atau fungsi bawaan `tunggu(tugas, detik?)`? Keyword vs fungsi. Usulan `tunggu tugas` (tanpa timeout) dan `tunggu tugas, 1.5`? Mohon pilih sintaks.
- Batalkan: `batal(t)`? Usulan `batalkan(t)`; `tunggu` mengembalikan error `KesalahanPembatalan` jika dibatalkan.
- Error antar tugas: error di tugas disimpan dan dilempar ulang saat `tunggu`; error tidak tertangani tidak menghentikan program utama.
- Konteks: tugas berjalan dengan salinan/snapshot environment? Mutasi variabel global dari tugas? Usulan: closure menangkap environment yang sama tetapi akses environment/daftar/peta/modul dilindungi mutex; nilai primitif immutable; `Daftar`/`Peta` dilindungi lock. Atau usulan lebih sederhana: tugas hanya boleh mengakses nilai yang ditangkap dan tidak berbagi mutasi? **Usulan:** lock pada `Environment`, `Daftar`, `Peta`, `Modul` untuk operasi baca/tulis; test race wajib.
- Evaluator tree-walking saat ini tidak thread-safe (stack, steps, builtinCallNode); tugas harus membuat evaluator/VM baru atau mengeksekusi fungsi dengan state terpisah; evaluator/VM harus mendukung goroutine dengan sinkronisasi.
- `http`/berkas tetap blocking di dalam tugas; operasi I/O non-blocking untuk tugas lain karena tugas berjalan goroutine terpisah (Go scheduler) — memenuhi 26.5.
- Batas jumlah tugas/kanal? usulan tidak ada batas keras, tapi `SetMaxSteps` per tugas.

## 26.3 Data Race

- Tambahkan sinkronisasi pada `Environment` (mutex/RWMutex), `Daftar`, `Peta`, `Modul` untuk akses bersamaan.
- `Evaluator`/`VM` state per eksekusi tugas; modul cache/import map perlu mutex.
- Jalankan `go test -race ./...` termasuk test konkurensi baru.

## 26.4 Timeout, Pembatalan, Error

- `tunggu tugas` menunggu; `tunggu tugas, detik` (atau `tunggu(tugas, detik)`?) menunggu dengan timeout; timeout menghasilkan `KesalahanTimeout` (kelas error baru? turunan `Kesalahan`).
- `batalkan(tugas)` membatalkan; hasil `tunggu` error `KesalahanPembatalan`.
- Error tugas diteruskan ke `tunggu` sebagai error; `tangkap` dapat menangkapnya.
- `tugas` yang sudah selesai dapat ditunggu berulang? usulan hasil disimpan dan dikembalikan sama.

## 26.5 I/O Non-blocking

- Karena tugas berjalan di goroutine terpisah, `http.get`/`berkas` blocking tidak memblokir tugas lain; tidak perlu API async terpisah. Pastikan I/O aman race dan `tidur` di tugas tidak memblokir tugas lain.

## 26.6 `idn migrasi` v2 ke v3

- `idn migrasi [--check] [path...]` mendeteksi proyek v2 (`idn.toml`/`idn.lock` skema v1, `.idn` v2) dan melaporkan perubahan yang diperlukan untuk v3:
  - Literal/operasi angka: apakah ada perubahan sintaks? Jika `/` tetap menghasilkan Angka 2.5, kode lama tetap berjalan; breaking change utama adalah tipe `tipe(1)` berubah `"angka"` -> `"bulat"`, `%` pada Angka error, indeks `Angka` pecahan/float error, `bulat()` return Bulat. Migrasi otomatis sulit; `idn migrasi --check` melaporkan peringatan/daftar lokasi yang perlu ditinjau (misalnya `tipe(...)`, `%`, indeks `Angka`, `matematika.bulat`), bukan mengubah otomatis? Usulan: `--check` melaporkan potensi breaking; `idn migrasi` tanpa `--check` hanya menulis ulang manifest/lock versi jika perlu? `idn.toml`/`idn.lock` schema v1 dipertahankan atau naik v3? Usulan: skema manifest/lock tetap kompatibel (v1) di v3; migrasi hanya memeriksa kode dan melaporkan; tidak ada perubahan manifest wajib. Mohon setuju.
  - `idn migrasi` idempoten; `--check` tidak menulis.
- Dokumentasi `docs/migrasi-v2-ke-v3.md` berisi matriks breaking change, daftar migrasi manual, dan contoh sebelum/sesudah.

## Pertanyaan Persetujuan

1. Setujui tipe `Bulat` (int64) terpisah dari `Angka` (float64), literal bulat/desimal, `tipe` `"bulat"`/`"angka"`, `panjang`/`rentang`/`acak_angka`/`matematika.bulat` memakai Bulat, `ke_bulat` baru, dan `/` selalu menghasilkan `Angka` (5/2=2.5) serta `%` hanya Bulat?
2. Setujui anotasi `Bulat` (hanya Bulat) dan `Angka` (numerik: Bulat+Angka) serta indeks hanya `Bulat`?
3. Setujui model konkurensi `tugas(fungsi)`/`tunggu` dengan keyword kontekstual `tugas`/`tunggu`, `kanal`/`kirim`/`terima`/`tutup`, timeout `tunggu(tugas, detik?)` (atau `tunggu tugas, detik`), dan `batalkan(tugas)`? Mohon pilih sintaks timeout yang diinginkan.
4. Setujui sinkronisasi mutex pada `Environment`/`Daftar`/`Peta`/`Modul` dan evaluator/VM per tugas dengan test `-race`?
5. Setujui `idn migrasi` v2→v3 melaporkan potensi breaking tanpa mengubah kode otomatis, skema `idn.toml`/`idn.lock` tetap v1?
6. Setujui kelas error baru `KesalahanTimeout` dan `KesalahanPembatalan` (turunan `Kesalahan`)?

## Rencana Verifikasi Setelah Persetujuan

- Parser/AST/evaluator/VM untuk Bulat, tugas/tunggu/kanal/timeout/batal; test paritas dan fuzz.
- Sinkronisasi dan `go test -race ./...`.
- `idn migrasi` v2→v3 + `docs/migrasi-v2-ke-v3.md`.
- Dokumentasi, contoh, `CHANGELOG.md`, versi `3.0.0`, `TODO-v3.md`, laporan fase.
- Verifikasi: `make verify-version`, `go test ./...`, `go test -race ./...`, `golangci-lint run`, fuzz 5 menit, coverage >=80%, benchmark gate.
- Tag `v3.0.0` hanya setelah persetujuan pengguna.
