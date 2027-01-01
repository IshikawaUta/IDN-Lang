# Proposal Fase 27: Performa (v3.x)

- **Tanggal:** 2027-01-01
- **Status:** Disetujui pengguna; diimplementasikan pada Fase 27
- **Baseline:** v3.0.0 (`65a4a98`)
- **Ruang lingkup:** Fase 27; optimasi performa tanpa mengubah semantik bahasa v3 (kecuali default backend CLI yang berubah menjadi VM).

## Prinsip

- Paritas evaluator dan VM tetap wajib; golden konformansi, test paritas, dan fuzz diferensial harus tetap lulus.
- Optimasi tidak boleh mengubah hasil, error, posisi, jejak pemanggilan, atau urutan efek samping.
- Benchmark gate CI memakai `benchstat` commit dasar vs commit baru; target peningkatan atau minimal tidak regresi >20%.
- Versi rilis patch/minor `v3.1.0` untuk Fase 27; perubahan sintaks tidak dilakukan pada Fase 27.

## 27.1 Profil Evaluator dan VM

- Tambahkan benchmark/profiling yang menandai titik lambat: `benchstat`, `go test -cpuprofile/-memprofile` pada `BenchmarkFibonacci`, `BenchmarkVMFibonacci`, pemanggilan fungsi, loop, daftar, peta, teks, metode.
- Dokumentasikan hasil baseline (sebelum optimasi) dan sesudah di laporan fase; tidak menambah paket dependensi eksternal.

## 27.2 Resolusi Variabel ke Indeks Slot

- Untuk VM: nama lokal pada scope statis dapat dipetakan ke indeks slot pada kompilasi? Karena binding dinamis (deklarasi kondisional dalam blok) dan `Environment` publik tetap harus mendukung lookup nama untuk closure/modul/debugger/refleksi.
- Usulan minimal aman: tambahkan fast path cache indeks nama pada `Environment` (`index map[string]int` sudah ada untuk scope besar; turunkan ambang indeks dari 16 ke 1 atau gunakan slice linear untuk scope kecil) dan opcode resolusi nama yang menghindari alokasi/string map pada kasus umum. Untuk slot VM penuh, diperlukan analisis scope statis yang aman terhadap `var` kondisional; usulan Fase 27: implementasikan slot indexing untuk variabel lokal top-level/parameter/for-loop yang tidak di-shadow secara dinamis, dengan fallback lookup nama bila tidak dapat dijamin.
- Mohon setuju pendekatan hybrid (slot untuk binding yang terbukti statis, fallback nama untuk sisanya) agar semantik tetap 100% sama.

## 27.3 Kurangi Alokasi Nilai dan Optimalkan Pemanggilan Fungsi

- Evaluator/VM: kurangi alokasi `callEnv`/`callFrame`, gunakan kapasitas slice yang tepat, hindari map parameter binding untuk fungsi sederhana (sudah ada fast path), hindari `Environment.Names`/Snapshot saat tidak perlu, reuse `Daftar`/nilai kecil bila aman, optimasi binding `Peta` (mis. pre-size), dan kurangi alokasi pada `evalCallExpr`/`opCall`.
- Pastikan `SetMaxSteps`, `SetMaxDepth`, stack trace, dan debugger hook tetap berfungsi identik.
- Ukur dengan benchmark evaluator/VM dan laporkan sebelum/sesudah.

## 27.4 Constant Folding dan Optimasi Bytecode

- `vm/compiler.go`: lipat ekspresi konstan aman (Angka/Bulat aritmetika dengan overflow check, Teks/Daftar literal statis? Daftar/Peta literal referensi harus tetap dibuat baru tiap evaluasi agar semantik mutasi sama; hanya fold skalar murni seperti `1+2`, `true && false`, `!false`, string concat literal) tanpa mengubah error runtime (mis. `1/0` tetap error saat dieksekusi? Usulan: jangan fold operasi yang dapat error seperti pembagian/modulus nol; hanya fold operasi bebas error seperti tambah/kurang/kali Bulat/Angka/string literal dan perbandingan literal).
- Peephole sederhana: `opConstant`+`opPop` drop, `opNil` redundan, optimasi `jika` konstan? Hati-hati efek samping; hanya lakukan bila operan murni.
- Tambahkan test paritas dan seed fuzz; pastikan evaluator dan VM tetap sama.

## 27.5 VM Menjadi Default

- `idn run file.idn` memakai VM secara default; `idn run --evaluator file.idn` (atau `--eval`?) tersedia untuk evaluator; `idn vm` tetap ada sebagai alias eksplisit.
- Usulan flag: `idn run --evaluator <berkas>` untuk memilih evaluator; `idn run --vm` tetap diterima agar skrip lama tidak rusak.
- `idn debug`? Debugger saat ini memakai hook evaluator; usulan tetap memakai evaluator eksplisit sampai debugger VM setara (didokumentasikan); `idn debug --vm` tidak ditambahkan pada fase ini? Mohon keputusan: apakah debugger juga pindah ke VM default? Usulan: debugger tetap evaluator pada Fase 27 agar hook/breakpoint tidak berubah; dokumentasikan.
- Test e2e/CLI/golden harus menjalankan kedua backend dan default baru; `idn run` default VM harus menghasilkan output identik.

## 27.6 Kompilasi Program Menjadi Satu Binary

- Usulan: perintah `idn build <berkas.idn> [-o keluaran]` menghasilkan executable mandiri yang menyematkan bytecode/sumber program dan menjalankan VM (tanpa membutuhkan binary `idn` terpisah).
- Implementasi minimal: generate file Go sementara? Atau embed di binary `idn` yang sama dengan subcommand? **Usulan paling sederhana & deterministik:** `idn build` menghasilkan salinan binary `idn` saat ini ditambah payload program (atau membangun binary Go dengan `go build` membutuhkan Go toolchain). Mahal dan rapuh. Usulan: compiler Go internal via `go:embed`? 
  - Opsi A: binary hasil `idn build` adalah salinan binary `idn` + file `.idn` yang di-append dengan trailer marker; `cmd/idn/main.go` memeriksa apakah executable memiliki trailing payload berisi sumber/bytecode, jika ada jalankan program itu dengan VM; mendukung lintas OS dan tanpa Go toolchain. Ini sederhana, tetapi ukuran binary ~ binary `idn` + payload; Windows/macOS/ELF trailer? Menambah data ke akhir ELF/PE/Mach-O umumnya tetap executable (PE overlay, ELF trailing bytes, Mach-O trailing data), tetapi code signing Windows/macOS dapat terganggu.
  - Opsi B: `idn build` membuat binary kecil dengan `go build` (requires Go SDK, tidak portable untuk pengguna non-dev).
  - Usulan: Opsi A dengan trailer `IDN_PAYLOAD_V1:<length>:<sha256>:<source>`; verifikasi checksum; `idn version`/normal behavior tidak terpengaruh; jika trailer ada, `idn` menjalankan program embedded dengan VM default (flag argumen diteruskan ke `sistem.argumen`). Kompilasi bytecode? Proposal 27.6 "Kompilasi program menjadi satu binary" — payload dapat berupa bytecode VM hasil serialize atau sumber; usulan minimal Fase 27: payload sumber (`source`) dijalankan lewat VM; serializer bytecode ditunda kecuali diminta.
- Perlu keputusan: setuju trailer payload di binary `idn` (Opsi A) atau `go build` (Opsi B)? Usulan saya Opsi A.

## Pertanyaan Persetujuan

1. Setujui pendekatan hybrid slot/fallback nama untuk 27.2 (bukan rewrite penuh)?
2. Setujui constant folding terbatas pada operasi bebas error (tidak fold pembagian/modulus/error yang dapat terjadi), plus peephole aman?
3. Setujui `idn run` default VM, tambah flag `--evaluator` (dan pertahankan `--vm`), debugger tetap evaluator pada Fase 27?
4. Setujui `idn build` dengan trailer payload sumber ke salinan binary `idn` (Opsi A), bukan `go build`?
5. Versi rilis Fase 27 = `v3.1.0` (bukan `v4.0.0`)?

## Rencana Verifikasi Setelah Persetujuan

- Profil baseline dan sesudah; benchmark evaluator/VM + benchstat gate.
- Test paritas, golden, fuzz diferensial 5 menit, race, coverage ≥80%, lint, verify-version.
- Perbarui CLI/docs/tutorial/arsitektur/CHANGELOG/versi 3.1.0, laporan fase, `TODO-v3.md`.
- Tag `v3.1.0` hanya setelah persetujuan pengguna.
