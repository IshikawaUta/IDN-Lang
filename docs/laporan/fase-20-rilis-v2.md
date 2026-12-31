# Laporan Fase 20: Rilis v2.0.0

- **Tanggal:** 2026-12-31
- **Status:** Sebagian — commit rilis, verifikasi lokal, dan snapshot selesai; menunggu persetujuan pengguna sebelum membuat/mendorong tag `v2.0.0`.

## Pekerjaan Selesai

- Menjalankan ulang seluruh verifikasi rilis:
  - `make verify-version`: lulus.
  - `go test ./... -count=1 -coverprofile=coverage.out`: seluruh paket lulus, coverage total **84,4%**.
  - `golangci-lint run`: **0 isu**.
  - Fuzz lexer 30 detik: lulus, 365.698 eksekusi, 42 interesting baru.
  - Fuzz parser 30 detik: lulus, 184.626 eksekusi, 32 interesting baru.
  - Benchmark evaluator/VM: alokasi tetap sama dengan baseline; waktu pada mesin uji sekitar 33,8 ms/op evaluator dan 31,1 ms/op VM (variasi beban mesin, tanpa perubahan kode produksi pada fase ini).
- Menaikkan `version/version.go` menjadi `2.0.0`.
- Memperbarui default `AppVersion` di `installer/idn.iss` menjadi `2.0.0`.
- Memperbarui versi terbaru dan tautan/aset `idn_2.0.0_*` di:
  - `README.md` (fitur v2, instalasi, bagian rilis v2.0.0; pengumuman rilis lama tetap),
  - `CHANGELOG.md` (entri `[2.0.0] - 2026-12-31` dan tautan rilis),
  - `CONTRIBUTING.md` (contoh commit rilis v2.0.0),
  - `docs/cli.md` (judul, output versi, `serverInfo.version`),
  - `docs/instalasi.md` (judul, URL rilis, seluruh aset, output verifikasi, `/DAppVersion=2.0.0`),
  - `docs/arsitektur.md` (versi 2.0.0, guard workflow Release, verifikasi),
  - `docs/migrasi-v1-ke-v2.md` (status rilis 2.0.0),
  - `AGENTS.md` (rilis aktif v2.0.0 dan guard yang sudah diterapkan).
- Menambahkan guard rilis di `.github/workflows/release.yml`:
  - job `guard` membaca `const Version` dari `version/version.go` dan gagal jika `GITHUB_REF_NAME` tidak sama dengan `v` + `version.Version`;
  - job `release` bergantung pada `guard`, menjalankan `make verify-version`, test, lalu GoReleaser;
  - job `installer` tetap bergantung pada `release`;
  - izin workflow minimal (`contents: read` di level atas; `contents: write` hanya pada job rilis/installer);
  - simulasi lokal: `v2.0.0` diterima, `v1.1.2` dan `v2.0.1` ditolak; YAML valid.
- Memperbarui template snapshot `.goreleaser.yml` agar membaca versi secara dinamis dari `version/version.go`; `goreleaser check` valid dan `goreleaser release --snapshot --clean` membangun 6 arsip `idn_2.0.0-next_*` dengan metadata versi `2.0.0-next`.
- Binary snapshot Linux amd64 diverifikasi: `idn version` → `IDN v2.0.0`, `idn eval "6 * 7"` → `42`.
- `cmd/idn` dan `lsp` tetap tidak memiliki versi literal; test CLI/LSP/e2e memakai `version.Version`.

## Berkas yang Dibuat atau Diubah

Dibuat:

- `docs/laporan/fase-20-rilis-v2.md` (status sebagian; akan diperbarui setelah rilis).

Diubah:

- `version/version.go`
- `installer/idn.iss`
- `.github/workflows/release.yml`
- `.goreleaser.yml`
- `README.md`
- `CHANGELOG.md`
- `CONTRIBUTING.md`
- `AGENTS.md`
- `docs/arsitektur.md`
- `docs/cli.md`
- `docs/instalasi.md`
- `docs/migrasi-v1-ke-v2.md`
- `TODO-v2.md`

## Hasil Test

- `make verify-version`: lulus untuk versi `2.0.0`.
- `go test ./... -count=1 -coverprofile=coverage.out`: lulus semua; coverage **84,4%**.
- `golangci-lint run`: 0 isu.
- `git diff --check`: bersih.
- Fuzz lexer: 30 detik, lulus (365.698 eksekusi, 42 interesting).
- Fuzz parser: 30 detik, lulus (184.626 eksekusi, 32 interesting).
- Benchmark evaluator median sekitar 33,8 ms/op; VM median sekitar 31,1 ms/op; allocs evaluator 155.590 dan VM 128.663 (tidak ada regresi alokasi).
- `goreleaser check`: valid.
- `goreleaser release --snapshot --clean`: sukses, 6 arsip `idn_2.0.0-next_*`, `checksums.txt` berisi 6 checksum; binary snapshot melaporkan `IDN v2.0.0`.
- Guard workflow: validasi YAML dan simulasi tag cocok/tidak cocok lulus.

## Bug yang Diperbaiki

- Snapshot GoReleaser awal menghasilkan `1.1.3-next` karena mengambil versi dari tag terakhir; template snapshot diubah untuk membaca `version/version.go` sehingga menghasilkan `2.0.0-next` tanpa tag lebih awal.
- Tidak ada bug kode lain yang ditemukan.

## Commit

- `1c55955` — `chore(release): v2.0.0`
- Laporan fase 20 (status sebagian) dibuat terpisah dengan pesan `docs(laporan): laporan fase 20`.

## Kendala atau Pertanyaan

- **Menunggu persetujuan pengguna sebelum membuat dan mendorong tag `v2.0.0`.** Sesuai aturan proyek, tag tidak dibuat sebelum persetujuan.
- Belum ada push tag, workflow Release, verifikasi aset rilis, branch `release-v2.0.0`, atau pembaruan `laporan-akhir.md`; langkah tersebut akan dilakukan setelah persetujuan.

## Langkah Berikutnya

1. Setelah pengguna menyetujui: buat tag anotasi `v2.0.0` pada commit `1c55955`, push `master` dan tag.
2. Pantau workflow Release; verifikasi job `release` dan `installer`.
3. Verifikasi 6 arsip target, installer `idn_2.0.0_windows_amd64_setup.exe`, checksum, binary Linux (version/eval/LSP), dan installer Windows.
4. Buat branch `release-v2.0.0`, push, verifikasi CI.
5. Perbarui laporan fase 20 menjadi Selesai dan `docs/laporan/laporan-akhir.md`, commit, push, verifikasi CI.
