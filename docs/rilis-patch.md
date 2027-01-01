# Prosedur Rilis Patch IDN v2.x

Dokumen ini menjelaskan langkah rilis patch `v2.x` (misalnya `2.1.0`, `2.1.1`, `2.2.0`) setelah baseline v2.0.0. Prosedur ini mempertahankan kontrak kompatibilitas v2: tidak ada breaking change sintaks/semantik bahasa maupun skema `idn.toml`/`idn.lock` v1, tanpa dual-runtime atau flag `--kompatibel-v1`.

## 1. Kriteria Rilis

- Semua perubahan sudah masuk ke `master` melalui commit yang terverifikasi.
- Type patch/minor `v2.x` tidak memuat breaking change bahasa, paket, atau skema manifest/lock. Breaking change memerlukan keputusan dan dokumen migrasi terpisah.
- `version/version.go` menjadi satu-satunya sumber versi aplikasi; CLI, LSP, installer, dan dokumen mengikuti `version.Version`.
- Nomor versi mengikuti SemVer: perbaikan/optimasi/LSP non-breaking menaikkan patch atau minor sesuai kebijakan rilis.

## 2. Persiapan Perubahan

1. Kerjakan fitur/perbaikan pada branch dari `master` dan tambahkan test.
2. Untuk perubahan VM/evaluator, jalankan parity test `evaluator` dan `vm` serta benchmark:
   ```bash
   go test ./evaluator ./vm -count=1
   go test ./evaluator ./vm -run '^$' -bench 'Benchmark(VMFibonacci|Fibonacci)$' -benchmem
   ```
3. Untuk perubahan LSP, jalankan `go test ./lsp -count=1` dan uji manual `idn lsp` bila memungkinkan.
4. Catat perubahan penting di `CHANGELOG.md` bagian `[Unreleased]` selama pengembangan.

## 3. Menaikkan Versi

1. Perbarui `version/version.go` menjadi versi target, misalnya `2.1.1`.
2. Perbarui default `AppVersion` di `installer/idn.iss`.
3. Sinkronkan versi terbaru di:
   - `README.md` (tautan rilis, aset installer, bagian `## Rilis vX.Y.Z`),
   - `CHANGELOG.md` (entri `## [X.Y.Z] - YYYY-MM-DD` dan tautan rilis),
   - `CONTRIBUTING.md` (contoh commit/tag/aset),
   - `docs/cli.md`,
   - `docs/instalasi.md` (judul, URL, aset, `/DAppVersion`),
   - `docs/arsitektur.md`.
4. Perbarui `AGENTS.md` dan `TODO-v3.md` bila status rilis aktif berubah.
5. Jangan menulis versi literal baru di paket Go selain `version/`.

## 4. Verifikasi Wajib Sebelum Commit Rilis

Jalankan dari root proyek:

```bash
make verify-version
go test ./... -count=1
go test ./... -cover -coverprofile=coverage.out
go tool cover -func=coverage.out
golangci-lint run
git diff --check
```

Pastikan coverage total tetap minimal 80%. Untuk rilis yang menyentuh parser/lexer/LSP/VM, jalankan juga:

```bash
go test ./lexer -fuzz=FuzzLexer -fuzztime=30s
go test ./parser -fuzz=FuzzParser -fuzztime=30s
goreleaser check
goreleaser release --snapshot --clean
```

Snapshot harus menghasilkan 6 arsip target `idn_<versi>-next_<os>_<arch>.tar.gz` dan `checksums.txt`. Verifikasi binary snapshot Linux:

```bash
./dist/idn_linux_amd64_v1/idn version
./dist/idn_linux_amd64_v1/idn eval "6 * 7"
```

## 5. Commit Rilis

1. Buat commit rilis dengan pesan `chore(release): vX.Y.Z`.
2. Push commit tersebut ke `master` dan tunggu CI sukses.
3. Minta persetujuan pengguna sebelum membuat atau mendorong tag. Jangan membuat tag tanpa persetujuan.

## 6. Tag dan Publikasi

Workflow `.github/workflows/release.yml` memiliki job `guard` yang menolak rilis bila tag tidak sama dengan `v` + `version.Version`. Setelah persetujuan:

```bash
git tag -a vX.Y.Z -m "IDN vX.Y.Z"
git push origin vX.Y.Z
```

- Jangan memindahkan tag yang sudah dipublikasikan dan jangan force push.
- Bila workflow gagal, perbaiki pada commit baru atau rilis versi berikutnya; jangan menimpa tag atau riwayat yang sudah di-push.
- Job `release` menjalankan `make verify-version`, `go test ./...`, GoReleaser untuk 6 target, dan mengunggah aset.
- Job `installer` membangun `idn_X.Y.Z_windows_amd64_setup.exe` memakai Inno Setup 6.7.1, memperbarui `checksums.txt`, lalu mengunggah installer.

## 7. Verifikasi Pasca-Rilis

1. Periksa halaman GitHub Release `vX.Y.Z`: harus ada 6 arsip target, `idn_X.Y.Z_windows_amd64_setup.exe`, dan `checksums.txt`.
2. Unduh dan cocokkan checksum seluruh aset.
3. Jalankan binary Linux:
   ```bash
   idn version        # IDN vX.Y.Z
   idn eval "6 * 7"   # 42
   ```
4. Periksa LSP `initialize` melaporkan `serverInfo.version` sama dengan `version.Version`.
5. Periksa installer Windows memiliki perilaku shortcut REPL, penambahan `PATH`, dan pembersihan saat uninstall.
6. Perbarui laporan fase/rilis di `docs/laporan/` dan `docs/laporan/laporan-akhir.md`, lalu commit laporan secara terpisah tanpa memindahkan tag.

## 8. Rollback dan Perbaikan

- Untuk perbaikan patch, siapkan rilis `v2.x.y+1`; jangan menghapus atau memindahkan tag lama.
- Bila aset rusak setelah publikasi, gunakan rilis patch baru atau perbaikan manual yang didokumentasikan; hindari `--clobber` yang mengubah artefak rilis yang sudah diverifikasi tanpa persetujuan pengguna.
- Dokumentasikan insiden, versi terdampak, dan langkah pemulihan di changelog dan laporan.
