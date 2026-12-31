# Spesifikasi Upgrade IDN v2

- **Versi target:** `2.0.0`
- **Baseline:** rilis `v1.1.2` (tag `v1.1.2` pada commit `abc04a3`)
- **Status:** Disetujui untuk implementasi bertahap sesuai `TODO-v2.md`

## 1. Keputusan Pengguna

1. **Cakupan:** minimal, breaking change terbatas.
2. **Skema `idn.toml`/`idn.lock`:** pertahankan skema v1 bila memungkinkan.
3. **Kompatibilitas v1:** cukup melalui `idn migrasi`; tidak membuat dual-runtime permanen dan tidak menambahkan `--kompatibel-v1`.
4. **API Go internal/ekspor:** bebas berubah tanpa jaminan kompatibilitas.
5. **Branding dan pipeline rilis:** ikon/nama IDN, GoReleaser, Inno Setup 6.7.1, serta target Linux/macOS/Windows amd64+arm64 dipertahankan.

## 2. Ruang Lingkup v2.0.0

### 2.1 Bahasa dan Runtime

- Tidak ada perubahan sintaks atau semantik bahasa yang direncanakan untuk v2.0.0.
- Program, modul lokal, dan contoh v1.1.2 harus tetap berjalan tanpa perubahan.
- Jika implementasi menemukan bug atau kebutuhan breaking change, perubahan harus dicatat di matriks kompatibilitas dan ditangani `idn migrasi` atau panduan migrasi manual.
- Evaluator dan VM wajib mempertahankan parity perilaku dan stack trace.

### 2.2 Package Manager

- Skema `idn.toml` dan `idn.lock` v1 dipertahankan; tidak ada versi skema baru pada v2.0.0.
- Proyek v1 dapat dibuka dan dipasang tanpa migrasi paksa.
- Cache `.idn/paket/` boleh dibangun ulang dan tidak dijamin kompatibel antarversi.
- Field opsional baru, bila benar-benar diperlukan, harus kompatibel dengan pembaca v1 dan tidak mengubah arti field lama.

### 2.3 Versi dan Migrasi

- `version/version.go` menjadi sumber tunggal versi aplikasi `2.0.0`.
- CLI (`idn version`) dan LSP (`serverInfo.version`) mengikuti `version.Version`.
- Tambahkan `idn migrasi [--check]` sebagai pintu migrasi resmi:
  - memeriksa kode `.idn`, `idn.toml`, dan `idn.lock`;
  - tidak mengubah berkas saat `--check`;
  - melaporkan berkas yang sudah kompatibel dengan v2 dan menolak perubahan yang tidak dapat dimigrasi otomatis dengan pesan jelas;
  - untuk v2.0.0 tidak ada transformasi wajib karena tidak ada breaking change yang direncanakan.
- Jangan menambahkan `--kompatibel-v1` atau dual-runtime.
- Format bytecode/VM internal tidak dijamin kompatibel dan tidak diekspos sebagai format publik.

### 2.4 Tooling, Installer, dan Dokumentasi

- Perilaku installer Windows dipertahankan: shortcut Start Menu/Desktop membuka REPL, direktori instalasi masuk `PATH` sistem, dan entri `PATH` dihapus saat uninstall.
- Tambahkan gate `verify-version` (Makefile/test Go + CI) dan guard workflow Release agar tag `vX.Y.Z` harus sama dengan `v` + `version.Version`.
- Perbarui `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `AGENTS.md`/`AGENTS-v2.md`, dan dokumentasi di `docs/` pada tahap dokumentasi.
- Buat `docs/migrasi-v1-ke-v2.md` yang menjelaskan kompatibilitas, `idn migrasi`, dan batas dukungan v1.

## 3. Matriks Kompatibilitas

| Area | v1.1.2 | v2.0.0 |
|---|---|---|
| Sintaks dan semantik bahasa | Berlaku | Tetap kompatibel; tidak ada breaking change terencana |
| Modul lokal dan impor | Berlaku | Tetap kompatibel |
| `idn.toml` / `idn.lock` | Skema v1 | Tetap skema v1 |
| Cache `.idn/paket/` | Format v1 | Boleh dibangun ulang |
| Format bytecode/VM internal | Internal | Tidak dijamin kompatibel |
| CLI `idn version` | `IDN v1.1.2` | `IDN v2.0.0` |
| LSP `serverInfo.version` | `1.1.2` | `2.0.0` |
| Installer Windows | Shortcut REPL + `PATH` otomatis | Dipertahankan |
| Go internal/ekspor API | v1 | Bebas berubah |
| Target rilis | 6 target + installer | Dipertahankan |

## 4. Di Luar Ruang Lingkup v2.0.0

- Fitur bahasa baru berskala besar atau redesign tata bahasa.
- Skema manifest/lock v2.
- Mode `--kompatibel-v1` atau dual-runtime.
- Perubahan nama/ikon aplikasi, pipeline GoReleaser, atau target arsitektur.
- Refleksi/LSP/VM generasi baru di luar perbaikan yang diperlukan untuk kompatibilitas.

## 5. Kriteria Rilis v2.0.0

- Semua test, lint, fuzz, benchmark, dan `verify-version` lulus.
- Fixture v1.1.2 non-breaking lulus tanpa perubahan; `idn migrasi --check` melaporkan kompatibilitas dengan benar.
- Coverage minimal 80%.
- Snapshot GoReleaser sukses untuk 6 target; tag `v2.0.0` cocok dengan `version.Version` dan dipasang pada commit rilis.
- Workflow Release sukses pada job `release` dan `installer`; seluruh checksum diverifikasi.
- Binary Linux melaporkan `IDN v2.0.0`, LSP melaporkan `2.0.0`, dan installer Windows terverifikasi.
- `docs/laporan/fase-11-audit-v2.md` sampai `docs/laporan/fase-20-rilis-v2.md` serta `docs/laporan/laporan-akhir.md` diperbarui.
