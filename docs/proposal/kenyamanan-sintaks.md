# Proposal Fase 23: Kenyamanan Sintaks (v2.3)

- **Tanggal:** 2027-01-01
- **Status:** Disetujui pengguna; diimplementasikan di Fase 23
- **Baseline:** v2.2.0 (`32873ca`)
- **Ruang lingkup:** Fase 23 saja; tidak mengubah semantik runtime yang sudah ada kecuali dinyatakan di bawah.

## Prinsip

- Tidak ada breaking change untuk program v2 yang valid.
- Setiap fitur berlaku di evaluator dan VM dengan test paritas dan seed fuzz.
- Formatter, LSP, dokumentasi, dan contoh diperbarui untuk sintaks baru.
- Keyword baru ditangani sebagai keyword kontekstual agar identifier lama tetap valid.

## 23.0 Penanganan Keyword Baru

**Keputusan yang diusulkan:** keyword kontekstual, bukan keyword tetap.

Kata berikut hanya menjadi keyword ketika muncul pada posisi sintaksis yang tidak valid sebagai identifier biasa:

- `akhirnya` setelah blok `coba`/`tangkap`.
- `pilih` pada awal statement yang diikuti ekspresi dan blok `kasus`/`lainnya`.
- `kasus` dan `lainnya` di dalam blok `pilih`.
- `rentang` tetap fungsi bawaan biasa, bukan keyword; tidak ada keyword baru untuk 23.5.

Dengan demikian `var kasus = 1`, `kasus = 2`, `fungsi pilih() {}`, dan identifier lain tetap valid seperti sebelumnya. Di dalam `pilih`, `kasus` dan `lainnya` dikenali dari posisi statement.

## 23.1 Operator Penugasan Gabungan

Menambahkan `+=`, `-=`, `*=`, `/=`, `%=` sebagai **statement assignment**, bukan ekspresi. Presedensi dan asosiasi kiri mengikuti operator biner biasa.

- `x += y` setara dengan `x = x + y`, dengan evaluasi target hanya sekali.
- Berlaku untuk variabel, field (`diri.x += 1`, `obj.x += 1`), dan indeks (`d[i] += 1`, `p["a"] += 1`).
- Aturan tipe, pembagian/modulus nol, dan pesan error mengikuti operator biner yang sesuai.
- `++` dan `--` tetap tidak didukung.
- Target yang tidak valid (misalnya `1 += 2`) menghasilkan error sintaks.

## 23.2 Interpolasi Teks

Menambahkan interpolasi `${ekspresi}` di dalam teks berkutip ganda dan tunggal, serta di dalam teks backtick.

- Teks lama yang tidak memiliki `${` berperilaku sama persis.
- `${` diikuti ekspresi valid dan `}` dievaluasi; hasilnya dikonversi dengan aturan `ke_teks`.
- Rekomendasi: `${` selalu memulai interpolasi pada teks berkutip ganda/tunggal; literal `${` ditulis `\${`. Interpolasi yang tidak ditutup atau ekspresinya tidak valid menghasilkan error sintaks. Teks backtick tidak memproses escape, sehingga hanya `${` diikuti ekspresi valid yang ditafsirkan sebagai interpolasi; `${` lain dianggap teks literal untuk menjaga kompatibilitas.
- Escape `\n`, `\t`, `\r`, `\\`, `\"`, `\'` tetap berlaku.
- Interpolasi dapat memuat ekspresi apa pun yang valid sampai `}` berpasangan, termasuk pemanggilan, indeks, field, dan operator.
- Kesalahan evaluasi di dalam interpolasi membawa posisi ekspresi di dalam teks.

## 23.3 Parameter Default, Argumen Bernama, Parameter Variadik

Usulan sintaks:

```idn
fungsi sapa(nama, sapaan = "Halo", ...sisa) { ... }
sapa("Ani", sapaan = "Selamat pagi")
```

- Parameter default dievaluasi saat fungsi dipanggil, di scope pemanggilan fungsi, dan hanya jika argumen tidak diberikan.
- Argumen bernama hanya untuk parameter yang punya nama; argumen posisi harus mendahului argumen bernama; argumen bernama tidak boleh menduplikasi parameter. Rekomendasi sintaks: `nama = nilai`.
- Parameter variadik `...nama` menampung sisa argumen sebagai Daftar dan harus menjadi parameter terakhir. Argumen bernama setelah variadik ditolak.
- Jumlah argumen wajib dan opsional diperiksa; kelebihan argumen tanpa variadik menghasilkan error runtime seperti sekarang.
- Deklarasi parameter default/variadik yang tidak valid menghasilkan error sintaks.
- Alternatif yang ditolak untuk Fase 23: `nama: nilai`, karena titik dua sudah dipakai literal peta dan memperbesar ambiguitas parser.

## 23.4 Blok `akhirnya`

Menambahkan `akhirnya { ... }` setelah `coba { ... } tangkap (e) { ... }` atau setelah `coba { ... }` tanpa `tangkap`.

- `akhirnya` selalu dijalankan saat blok `coba`/`tangkap` selesai, baik normal, `kembalikan`, `berhenti`, `lanjutkan`, maupun error yang tidak tertangkap.
- Jika `akhirnya` melempar error, error itu menggantikan hasil/error sebelumnya.
- Rekomendasi: `kembalikan`, `berhenti`, dan `lanjutkan` di dalam `akhirnya` dilarang dengan error sintaks agar semantik sederhana dan deterministik.
- `tangkap` tetap opsional; `coba` harus memiliki minimal satu dari `tangkap` atau `akhirnya`.

## 23.5 Rentang Angka

Menambahkan fungsi bawaan `rentang(awal, akhir, langkah?)` yang menghasilkan **objek rentang lazy**, bukan Daftar penuh.

- `rentang(0, 10)` menghasilkan bilangan bulat `0..9`; `rentang(10, 0, -2)` menghasilkan `10, 8, 6, 4, 2`.
- `langkah` default `1`, tidak boleh `0`; arah langkah harus sesuai `awal` dan `akhir`.
- Rekomendasi: `rentang` menjadi tipe baru `"rentang"` yang dapat diiterasi dengan `untuk`, memiliki `panjang`, dan dapat diindeks; tidak otomatis menjadi Daftar. `tipe(rentang(...))` mengembalikan `"rentang"`.
- `petakan`/`saring` atas rentang menghasilkan Daftar; `ke_teks(rentang(...))` menampilkan `<rentang 0..10>` agar tidak mematerialisasi.
- Batas angka mengikuti aturan angka yang ada; tidak ada alokasi daftar penuh.

## 23.6 Destrukturisasi Daftar dan Peta

Usulan sintaks untuk deklarasi dan assignment:

```idn
var [a, b] = [1, 2]
var [x, ...sisa] = [1, 2, 3]
var {"nama": n, "umur": u} = p
[a, b] = [3, 4]
```

- Deklarasi `var`/`tetap` dan assignment mendukung pola daftar dan peta.
- Pola daftar tanpa `...` memerlukan jumlah elemen sama; dengan `...nama` menerima elemen sisa sebagai Daftar baru.
- Pola peta mengambil kunci yang disebutkan; kunci yang hilang menghasilkan error runtime; kunci tambahan diabaikan.
- Rekomendasi Fase 23: hanya pola satu tingkat tanpa default; pola bersarang dan default ditunda ke fase berikutnya.
- Variabel yang sudah ada di assignment harus sudah dideklarasikan; deklarasi ulang tetap error sesuai aturan scope.

## 23.7 Percabangan `pilih`/`kasus`

Usulan sintaks:

```idn
pilih nilai {
kasus 1, 2 {
    cetak("satu atau dua")
}
kasus 3 {
    cetak("tiga")
}
lainnya {
    cetak("lain")
}
}
```

- `pilih` mengevaluasi ekspresi sekali, lalu membandingkan dengan setiap nilai `kasus` memakai aturan `==` yang ada.
- `kasus` menerima satu atau lebih ekspresi dipisah koma; `lainnya` opsional dan harus terakhir.
- Tidak ada fallthrough; hanya satu blok yang dijalankan.
- `berhenti`/`lanjutkan` di dalam `pilih` hanya berlaku jika `pilih` berada di dalam perulangan; `berhenti` di dalam `pilih` tidak berarti keluar dari `pilih`.
- Rekomendasi Fase 23: `pilih` hanya statement, bukan ekspresi.
- Blok `kasus`/`lainnya` wajib `{ }`; `kasus` tanpa blok error sintaks.

## Pertanyaan yang Perlu Dijawab Sebelum Implementasi

1. Setuju dengan keyword kontekstual untuk `akhirnya`, `pilih`, `kasus`, `lainnya`, dan `rentang` tetap fungsi bawaan?
2. Setuju dengan aturan interpolasi: `${` selalu memulai interpolasi pada teks berkutip dengan literal `\${`, sedangkan pada backtick hanya `${` yang diikuti ekspresi valid yang diinterpolasi?
3. Setuju argumen bernama memakai `nama = nilai`?
4. Setuju `kembalikan`/`berhenti`/`lanjutkan` di `akhirnya` dilarang dengan error sintaks?
5. Setuju `rentang` menjadi tipe lazy baru `"rentang"` dengan iterasi, indeks, dan `panjang`?
6. Setuju destrukturisasi Fase 23 dibatasi satu tingkat tanpa default?
7. Setuju `pilih`/`kasus` hanya statement?

## Rencana Verifikasi Setelah Persetujuan

- Parser + AST untuk seluruh sintaks baru, termasuk error sintaks dan posisi.
- Evaluator dan VM wajib sama untuk semua fitur; tambahkan kasus golden/paritas dan seed fuzz diferensial.
- Formatter dan LSP menangani token/keyword baru tanpa merusak kode lama.
- Perbarui `docs/bahasa.md`, `docs/tutorial.md`, `docs/cli.md` bila terdampak, contoh, `CHANGELOG.md`, dan `TODO-v3.md`.
- Jalankan `make verify-version`, `go test ./...`, `go test -race ./...`, `golangci-lint run`, fuzz diferensial 5 menit, dan coverage minimal 80%.
- Buat laporan fase terpisah; tag `v2.3.0` hanya dibuat setelah persetujuan pengguna.
