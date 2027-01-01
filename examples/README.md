# Contoh Program IDN

Semua contoh `.idn` di direktori ini dijalankan otomatis oleh `examples/examples_test.go` dengan input dan sumber acak deterministik. Proyek package manager di `paket/` diuji dengan menyalinnya ke direktori sementara, menjalankan `paket.Install`, lalu mengeksekusi `main.idn`.

Jalankan dari root repositori:

```bash
idn run examples/halo.idn
idn vm examples/halo.idn
```

Atau dari direktori `examples/`:

```bash
idn run halo.idn
```

## Daftar Contoh

| Berkas | Topik |
|---|---|
| `halo.idn` | Program pertama dan `cetak` |
| `faktorial.idn` | Rekursi dan fungsi |
| `fibonacci.idn` | Perulangan dan deret Fibonacci |
| `fizzbuzz.idn` | Percabangan dan modulus |
| `kelas_dasar.idn` | Kelas, field, metode, dan `init` |
| `pewarisan.idn` | Pewarisan kelas dan `induk` |
| `polimorfisme.idn` | Override metode dan pemanggilan polimorfik |
| `closure.idn` | Closure dan variabel tertangkap |
| `daftar_peta.idn` | Operasi daftar dan peta |
| `penanganan_error.idn` | `coba`, `tangkap`, `lempar`, dan error runtime |
| `stack.idn` | Implementasi struktur data tumpukan |
| `urutkan.idn` | `urutkan` untuk Angka dan Teks |
| `kalkulator.idn` | Program interaktif dengan `masukan` |
| `kalkulator_matematika.idn` | Modul `matematika` |
| `tebak_angka.idn` | Program acak interaktif |
| `lingkaran.idn` | Perhitungan geometri dan konstanta |
| `kendaraan.idn` | Kelas, pewarisan, dan polimorfisme |
| `bank.idn` | Simulasi rekening dan validasi saldo |
| `json_sederhana.idn` | Representasi data bersarang dan `ke_teks` |
| `mixin.idn` | Mixin kelas dengan `campur` |
| `refleksi.idn` | Modul `refleksi` untuk inspeksi dan pemanggilan metode |
| `kompatibel_v2.idn` | Contoh program yang tetap kompatibel di IDN v2.0.0 |
| `kenyamanan_sintaks.idn` | Operator gabungan, interpolasi, parameter default/bernama/variadik, `akhirnya`, `rentang`, destrukturisasi, dan `pilih`/`kasus` |
| `pustaka_standar.idn` | Modul standar `json`, `path`, `regex`, `kripto`, `sistem`, dan `uji` |
| `tipe_oop.idn` | Anotasi tipe, antarmuka, enum, anggota statis/privat, dan `tangkap` bertipe |
| `modul/main.idn` | Impor modul lokal `./bantu` |
| `paket/` | Proyek package manager dengan dependensi `path:` |

## Menjalankan Contoh Interaktif

```bash
printf '12\n4\n+\n' | idn run examples/kalkulator.idn
printf '3\n8\n6\n' | idn run examples/tebak_angka.idn
```

## Contoh Proyek Package Manager

```bash
cd examples/paket
idn paket pasang
idn run main.idn
```

Lihat `docs/paket.md` untuk penjelasan lengkap.
