# Laporan Fase 9: Rilis v1.0.0

- **Tanggal:** 2026-12-30
- **Status:** Sebagian (menunggu persetujuan pengguna untuk membuat dan mendorong tag `v1.0.0`)

## Pekerjaan Selesai

- Membuat `CHANGELOG.md` dengan entri `v1.0.0`.
- Membuat `.goreleaser.yml` untuk Linux, macOS, dan Windows pada amd64 dan arm64.
- Membuat workflow rilis `.github/workflows/release.yml` yang dipicu tag `v*`, dengan izin `contents: write`.
- Membuat `LICENSE` Apache License 2.0.
- Membuat `CONTRIBUTING.md`.
- Menambahkan pengumuman rilis `v1.0.0` di `README.md`.
- Memvalidasi konfigurasi dengan `goreleaser check`.
- Menjalankan `goreleaser release --snapshot --clean`: berhasil membangun 6 target dan 6 arsip.
- Commit rilis `chore(release): v1.0.0` sudah dibuat dan di-push ke `master`.

## Berkas yang Dibuat atau Diubah

- `CHANGELOG.md`
- `.goreleaser.yml`
- `.github/workflows/release.yml`
- `LICENSE`
- `CONTRIBUTING.md`
- `README.md`

## Hasil Test

- `go test ./...`: lulus semua paket.
- `golangci-lint run`: 0 isu.
- `goreleaser check`: konfigurasi valid.
- `goreleaser release --snapshot --clean`: sukses, menghasilkan:
  - `idn_0.0.1-next_linux_amd64.tar.gz`
  - `idn_0.0.1-next_linux_arm64.tar.gz`
  - `idn_0.0.1-next_darwin_amd64.tar.gz`
  - `idn_0.0.1-next_darwin_arm64.tar.gz`
  - `idn_0.0.1-next_windows_amd64.tar.gz`
  - `idn_0.0.1-next_windows_arm64.tar.gz`
  - `checksums.txt`

## Bug yang Diperbaiki

Tidak ada.

## Commit

- `8dc8ebe` - `chore(release): v1.0.0`

## Kendala atau Pertanyaan

Sesuai aturan proyek, pembuatan dan pendorongan tag `v1.0.0` menunggu persetujuan pengguna. Workflow rilis dan artefak GitHub Release belum dapat diverifikasi karena tag belum dibuat.

## Langkah Berikutnya

Setelah pengguna menyetujui:

1. Buat dan dorong tag `v1.0.0` tanpa force push.
2. Verifikasi workflow Release dan artefak rilis.
3. Perbarui laporan ini menjadi Selesai, commit dan push laporan tanpa memindahkan tag.
4. Jalankan ulang seluruh test dan lint, lalu buat `docs/laporan/laporan-akhir.md`.
