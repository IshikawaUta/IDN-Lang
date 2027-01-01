# Panduan Migrasi IDN v1 ke v2

**Rilis:** IDN v2.0.0 (31 Desember 2026)

Panduan ini menjelaskan kompatibilitas IDN v1.1.x dengan IDN v2.0.0, penggunaan perintah `idn migrasi`, langkah migrasi manual, dan daftar versi komponen.

> Catatan: rilis patch aktif saat ini adalah IDN **v2.1.0**. Panduan kompatibilitas dan `idn migrasi` untuk v2.0.0 tetap berlaku; v2.1.0 tidak membawa breaking change bahasa maupun skema `idn.toml`/`idn.lock`.

## 1. Ringkasan

IDN v2.0.0 adalah rilis default baru dengan **tidak ada breaking change pada sintaks, semantik bahasa, modul lokal, maupun skema `idn.toml`/`idn.lock`**. Program dan proyek v1.1.2 yang kompatibel tetap berjalan tanpa perubahan.

Perubahan utama v2.0.0:

- Versi aplikasi, CLI (`idn version`), dan `serverInfo.version` LSP menjadi `2.0.0`.
- Perintah resmi `idn migrasi [--check] [path...]` tersedia untuk memeriksa dan memvalidasi proyek.
- Gate `verify-version` memastikan versi aplikasi, installer, dan dokumen kunci sinkron.
- Panduan migrasi, fixture kompatibilitas, dan pengujian tambahan disediakan untuk transisi v1 ke v2.

IDN v2.0.0 adalah satu-satunya runtime default. Tidak ada dual-runtime permanen dan tidak ada flag `--kompatibel-v1`.

## 2. Breaking Change

Untuk v2.0.0:

- **Sintaks dan semantik bahasa:** tidak ada perubahan breaking.
- **Modul lokal dan impor:** tetap kompatibel.
- **`idn.toml` dan `idn.lock`:** tetap memakai skema v1.
- **Installer Windows:** shortcut Start Menu/Desktop tetap membuka REPL, direktori instalasi tetap ditambahkan ke `PATH` sistem, dan entri tersebut dihapus saat uninstall.
- **Cache `.idn/paket/`:** boleh dihapus dan dibangun ulang; jangan dianggap format permanen.
- **Format bytecode/VM internal:** tidak dijamin kompatibel antarversi dan bukan format publik.
- **API Go internal/ekspor:** bebas berubah tanpa jaminan kompatibilitas.
- **Output versi:** skrip yang membandingkan `idn version` atau `serverInfo.version` dengan string `1.1.x` perlu diperbarui ke `2.0.0`.

Jika perubahan breaking diperlukan pada rilis berikutnya, perubahan tersebut harus didokumentasikan di sini dan ditangani oleh `idn migrasi` atau langkah migrasi manual.

## 3. Matriks Kompatibilitas

| Area | v1.1.2 | v2.0.0 |
|---|---|---|
| Sintaks dan semantik bahasa | Berlaku | Tetap kompatibel; tidak ada breaking change |
| Program `.idn` | Berlaku | Berjalan tanpa perubahan |
| Modul lokal dan impor | Berlaku | Tetap kompatibel |
| `idn.toml` / `idn.lock` | Skema v1 | Tetap skema v1 |
| Cache `.idn/paket/` | Format v1 | Boleh dibangun ulang |
| Format bytecode/VM internal | Internal | Tidak dijamin kompatibel; tidak ada format publik |
| CLI `idn version` | `IDN v1.1.2` | `IDN v2.0.0` |
| LSP `serverInfo.version` | `1.1.2` | `2.0.0` |
| Protokol LSP | JSON-RPC/LSP stdio, kapabilitas yang sama | Tidak ada perubahan format protokol |
| Installer Windows | Shortcut REPL + `PATH` otomatis | Dipertahankan |
| API Go internal/ekspor | v1 | Bebas berubah |
| Target rilis | 6 target + installer | Dipertahankan |

## 4. Langkah Migrasi

### 4.1 Periksa proyek

Dari root proyek v1:

```bash
idn migrasi --check .
```

Perintah memeriksa `.idn`, `idn.toml`, dan `idn.lock` secara rekursif. Direktori `.git`, `.idn`, dan `vendor` dilewati. Mode `--check`/`-c` tidak pernah mengubah berkas.

Contoh keluaran:

```text
kompatibel: /proyek/main.idn
kompatibel: /proyek/idn.toml
kompatibel: /proyek/idn.lock
Selesai: 3 berkas kompatibel dengan IDN v2 (mode --check, tidak ada perubahan).
```

Jika ada error sintaks, manifest, atau lock, perintah keluar dengan kode `1` dan melaporkan berkas bermasalah:

```text
Kesalahan migrasi pada /proyek/main.idn: Kesalahan Sintaks pada /proyek/main.idn baris 2, kolom 1:
  diharapkan ekspresi tetapi menemukan akhir berkas
```

Perbaiki error tersebut, lalu ulangi `--check`. Pada v2.0.0 tidak ada transformasi otomatis yang diperlukan bila semua berkas sudah valid.

### 4.2 Jalankan migrasi

```bash
idn migrasi .
```

Pada v2.0.0 perintah ini memvalidasi semua berkas dan melaporkan `0 diubah` karena skema dan sintaks belum berubah. Perintah bersifat idempoten; menjalankannya berulang tidak menghasilkan perubahan tambahan.

### 4.3 Bangun ulang cache dan verifikasi

```bash
idn paket pasang
idn run main.idn
idn vm main.idn
```

Jika proyek memakai cache `.idn/paket/` dari versi lama, hapus direktori tersebut lalu jalankan `idn paket pasang`. Lock v1 tidak perlu diedit. Untuk program interaktif, siapkan input yang sama seperti pengujian v1; perilaku bahasa dan stdlib dipertahankan.

## 5. Langkah Migrasi Manual

1. **Perbaiki error validasi** yang dilaporkan `idn migrasi --check`, misalnya sintaks `.idn`, tabel/key manifest, atau format baris lock.
2. **Perbarui skrip yang membaca versi** agar menerima `IDN v2.0.0` dan `serverInfo.version: "2.0.0"`; jangan menulis versi literal di kode Go internal, gunakan `version.Version` untuk CLI/LSP.
3. **Bangun ulang dependensi**: hapus `.idn/paket/` bila diperlukan dan jalankan `idn paket pasang`. Jika lock rusak, perbaiki barisnya sesuai `docs/paket.md` atau hapus lock lalu pasang ulang.
4. **Perbarui CI/pipeline** yang memanggil `idn version`, `idn lsp`, atau installer. Nama aset rilis v2 menjadi `idn_2.0.0_*` setelah rilis; versi default installer di `installer/idn.iss` juga `2.0.0`.
5. **Jalankan pengujian proyek** dengan `idn run` dan `idn vm`; evaluator dan VM mempertahankan perilaku dan format error yang sama.

## 6. Batas `--kompatibel-v1`

Flag `--kompatibel-v1` dan mode dual-runtime tidak diimplementasikan. Proyek lama yang belum siap bermigrasi dapat tetap memakai binary rilis v1.1.2 atau tag `v1.1.2`; proyek yang ingin melanjutkan ke v2 harus lulus `idn migrasi --check` dan pengujian proyek pada v2.0.0.

## 7. Daftar Versi Komponen

| Komponen | Versi v2.0.0 |
|---|---|
| Aplikasi/CLI (`version.Version`) | `2.0.0` |
| `idn version` | `IDN v2.0.0` |
| LSP `serverInfo.version` | `2.0.0` |
| Skema manifest `idn.toml` | v1 (tidak berubah) |
| Skema lock `idn.lock` | v1 (tidak berubah) |
| Protokol LSP | JSON-RPC/LSP stdio; kapabilitas tidak berubah |
| Format bytecode/VM | Internal, tidak dijamin stabil |
| Cache `.idn/paket/` | Boleh rebuild |

## 8. Verifikasi

Sebelum menganggap migrasi selesai:

```bash
idn migrasi --check .
idn version
idn eval "6 * 7"
```

Pada repositori pengembangan, gate versi dijalankan dengan:

```bash
make verify-version
go test ./...
```
