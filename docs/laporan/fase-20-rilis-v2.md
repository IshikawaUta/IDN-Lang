# Laporan Fase 20: Rilis v2.0.0

- **Tanggal:** 2026-12-31
- **Status:** Selesai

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
  - job `installer` bergantung pada `release`;
  - izin workflow minimal (`contents: read` di level atas; `contents: write` hanya pada job rilis/installer);
  - simulasi lokal: `v2.0.0` diterima, `v1.1.2` dan `v2.0.1` ditolak; YAML valid.
- Memperbarui template snapshot `.goreleaser.yml` agar membaca versi secara dinamis dari `version/version.go`; `goreleaser check` valid dan `goreleaser release --snapshot --clean` membangun 6 arsip `idn_2.0.0-next_*` dengan metadata versi `2.0.0-next`.
- Binary snapshot Linux amd64 diverifikasi: `idn version` → `IDN v2.0.0`, `idn eval "6 * 7"` → `42`.
- Meminta persetujuan pengguna; pengguna menyetujui pembuatan dan push tag `v2.0.0`.
- Membuat tag anotasi `v2.0.0` pada commit rilis `1c55955` dan mendorong `master` serta tag ke `origin`.
- Workflow Release `v2.0.0` (run `52941185110`) selesai sukses pada job `guard`, `release`, dan `installer`.
- Release GitHub: `https://github.com/IshikawaUta/IDN-Lang/releases/tag/v2.0.0`.
- Aset rilis diverifikasi: 8 aset terdiri dari 6 arsip target (`linux/darwin/windows` × `amd64/arm64`), `idn_2.0.0_windows_amd64_setup.exe`, dan `checksums.txt`; seluruh checksum diunduh dan cocok.
- Binary Linux amd64 hasil rilis dijalankan:
  - `idn version` → `IDN v2.0.0`;
  - `idn eval "6 * 7"` → `42`;
  - `idn lsp` `initialize` → `serverInfo.version: "2.0.0"`.
- Installer Windows terverifikasi sebagai PE32 GUI executable (Intel 80386, 11 sections); `installer/idn.iss` yang dikompilasi job `installer` mempertahankan shortcut Start Menu/Desktop dengan parameter `repl`, penambahan `PATH` via `NeedsAddPath`, dan penghapusan `PATH` via `RemoveFromPath` saat uninstall.
- Membuat branch `release-v2.0.0` pada commit tag `1c55955`, push ke `origin`, dan memverifikasi CI branch (run `52941588808`) sukses.
- Memperbarui `docs/laporan/fase-20-rilis-v2.md` dan `docs/laporan/laporan-akhir.md`; tag tidak dipindahkan dan riwayat tidak ditulis ulang.

## Berkas yang Dibuat atau Diubah

Dibuat:

- `docs/laporan/fase-20-rilis-v2.md`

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
- `docs/laporan/laporan-akhir.md`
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
- Workflow Release `v2.0.0`: run `52941185110`, job `guard`/`release`/`installer` sukses.
- CI:
  - `master` `f28b995`: run `52941046799` sukses.
  - tag `v2.0.0` / commit `1c55955`: run `52941185118` sukses.
  - branch `release-v2.0.0`: run `52941588808` sukses.
- Verifikasi aset rilis: 8 aset cocok dengan `checksums.txt`; binary Linux amd64 dan installer PE32 valid.

## Bug yang Diperbaiki

- Snapshot GoReleaser awal menghasilkan `1.1.3-next` karena mengambil versi dari tag terakhir; template snapshot diubah untuk membaca `version/version.go` sehingga menghasilkan `2.0.0-next` tanpa tag lebih awal.
- Tidak ada bug kode lain yang ditemukan.

## Commit

- `1c55955` — `chore(release): v2.0.0` (commit rilis, ditandai tag `v2.0.0`)
- `f28b995` — `docs(laporan): laporan fase 20` (status sebagian sebelum approval)
- Commit laporan final: `docs(laporan): perbarui laporan rilis v2.0.0`

## Kendala atau Pertanyaan

- Tidak ada blocker. Installer Windows tidak dapat dieksekusi langsung di lingkungan Linux; verifikasi dilakukan melalui PE32 header, checksum, sumber `installer/idn.iss`, dan suksesnya job `installer` di Windows runner. Perilaku shortcut REPL dan `PATH` bersumber dari skrip installer yang sama dengan yang dikompilasi.

## Langkah Berikutnya

- Fase 11–20 selesai dan rilis v2.0.0 sudah terbit.
- Fase 21 (opsional) belum dimulai; kerjakan hanya jika diminta pengguna.
