# Laporan Fase 9: Rilis v1.0.0

- **Tanggal:** 2026-12-30
- **Status:** Selesai

## Pekerjaan Selesai

- Membuat `CHANGELOG.md` dengan entri `v1.0.0`.
- Membuat `.goreleaser.yml` untuk Linux, macOS, dan Windows pada amd64 dan arm64.
- Membuat workflow rilis `.github/workflows/release.yml` yang dipicu tag `v*`, dengan izin `contents: write`.
- Membuat `LICENSE` Apache License 2.0.
- Membuat `CONTRIBUTING.md`.
- Menambahkan pengumuman rilis `v1.0.0` di `README.md`.
- Memvalidasi konfigurasi dengan `goreleaser check`.
- Menjalankan `goreleaser release --snapshot --clean`: berhasil membangun 6 target dan 6 arsip.
- Membuat dan mendorong tag anotasi `v1.0.0` setelah mendapat persetujuan pengguna. Tag tetap menunjuk commit `8dc8ebe`; tag tidak dipindahkan.
- Workflow Release berhasil pada run `52826408508`.
- GitHub Release `v1.0.0` berhasil dibuat dengan 6 arsip target dan `checksums.txt`.
- Semua checksum aset GitHub Release diunduh dan diverifikasi; semua cocok.
- Binary Linux amd64 dari aset Release dijalankan: `idn version` menghasilkan `IDN v1.0.0`, dan `idn eval "6 * 7"` menghasilkan `42`.

## Kendala dan Perbaikan

- Run awal `52714383651` gagal karena GoReleaser mendeteksi working tree kotor: workflow mengunduh `goreleaser.tar.gz` ke root repository.
- Diagnosis diperkuat dengan workflow diagnostik dan log GoReleaser.
- Perbaikan: unduhan GoReleaser dipindahkan ke `/tmp/goreleaser`; working tree tetap bersih.
- Run `52826408508` pada branch sementara `release-v1.0.0` berhasil mempublikasikan Release `v1.0.0` tanpa memindahkan tag.
- Workflow pada `master` dirapikan setelah publikasi; commit workflow terakhir adalah `0766267`.
- Branch `release-v1.0.0` dibiarkan tersedia sebagai jejak recovery; tidak ada force push atau perubahan riwayat.

## Berkas yang Dibuat atau Diubah

- `CHANGELOG.md`
- `.goreleaser.yml`
- `.github/workflows/release.yml`
- `LICENSE`
- `CONTRIBUTING.md`
- `README.md`
- `docs/laporan/fase-09-rilis.md`

## Hasil Test

- `go test ./...`: lulus semua paket.
- `golangci-lint run`: 0 isu.
- Coverage total terakhir: **86,8%**.
- CI `master` terakhir: run `52826718644`, sukses.
- Release workflow: run `52826408508`, sukses.
- Aset Release:
  - `idn_1.0.0_linux_amd64.tar.gz`
  - `idn_1.0.0_linux_arm64.tar.gz`
  - `idn_1.0.0_darwin_amd64.tar.gz`
  - `idn_1.0.0_darwin_arm64.tar.gz`
  - `idn_1.0.0_windows_amd64.tar.gz`
  - `idn_1.0.0_windows_arm64.tar.gz`
  - `checksums.txt`
- Release URL: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v1.0.0`

## Bug yang Diperbaiki

- Memperbaiki workflow rilis yang membuat repository dirty karena artefak unduhan berada di dalam working tree.
- Memperbaiki workflow agar memakai token GitHub Actions yang tersedia dan menyimpan log diagnostik di `/tmp`.
- Menjaga agar workflow rilis tidak mengunggah artefak diagnostik ke Release dan tetap memakai izin minimal.

## Commit

- `8dc8ebe` - `chore(release): v1.0.0`
- `f52fbb5` - `fix(release): perbaiki token dan diagnostik workflow`
- `a79505b` - `fix(release): unggah log diagnostik GoReleaser`
- `eb3951e` - `fix(release): tangkap error GoReleaser tanpa keluar dini`
- `5196796` - `fix(release): gabungkan log diagnostik GoReleaser`
- `6927a03` - `fix(release): simpan unduhan GoReleaser di luar repo`
- `0766267` - `fix(release): rapikan workflow rilis setelah publikasi`

## Kendala atau Pertanyaan

Tidak ada blocker. Release `v1.0.0` dan artefaknya sudah terverifikasi.

## Langkah Berikutnya

Buat `docs/laporan/laporan-akhir.md`, commit dan push tanpa memindahkan tag `v1.0.0`.
