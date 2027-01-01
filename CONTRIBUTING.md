# Panduan Kontribusi IDN

Terima kasih telah tertarik berkontribusi pada IDN. Panduan ini menjelaskan cara menyiapkan lingkungan, menjalankan test, dan mengirim perubahan.

## Prasyarat

- Go 1.22 atau lebih baru (proyek dikembangkan dan diuji dengan Go 1.27.5).
- `golangci-lint` v2.16.0.
- `goreleaser` v2.20.7 untuk uji rilis.
- Inno Setup 6.7.1 untuk membangun installer Windows (`installer/idn.iss`).

## Menyiapkan Lingkungan

```bash
go mod download
go test ./...
golangci-lint run
```

Membangun binary:

```bash
make build
./bin/idn version
```

## Menjalankan Test

```bash
make verify-version
go test ./...
go test -race ./...
go test ./... -cover -coverprofile=coverage.out
go tool cover -func=coverage.out
```

`make verify-version` harus lulus sebelum perubahan yang mengubah versi, installer, atau dokumen rilis.

Test konformansi evaluator dan VM:

```bash
go test ./examples -run TestConformance -count=1
go test ./examples -run TestConformance -update-golden
```

Golden berada di `examples/testdata/golden/` dan wajib ditambahkan untuk setiap contoh atau kasus error baru. Jangan menghapus golden untuk melewati kegagalan paritas.

Test fuzz:

```bash
go test ./lexer -fuzz=FuzzLexer -fuzztime=30s
go test ./parser -fuzz=FuzzParser -fuzztime=30s
go test ./vm -run '^$' -fuzz=FuzzDifferential -fuzztime=5m
```

Benchmark evaluator dan VM:

```bash
go test ./evaluator ./vm -run '^$' -bench . -benchmem
```

Gate CI benchmark membandingkan commit dasar dan commit baru pada runner yang sama dengan `benchstat` minimal 5 sampel dan gagal jika median waktu atau alokasi memburuk lebih dari 20% (`scripts/bench-gate.sh`).

## Gaya Kode

- Gunakan identifier Go berbahasa Inggris.
- Pengecualian untuk tipe runtime: `Angka`, `Teks`, `Boolean`, `Kosong`, `Daftar`, `Peta`, `Fungsi`, `Kelas`, `Instans`, `Modul`.
- Gunakan keyword, pesan error, dan nama stdlib berbahasa Indonesia.
- Jangan menambahkan komentar untuk hal yang sudah jelas dari kode.
- Format dengan `gofmt`.
- Pastikan `golangci-lint run` tidak menghasilkan isu.

## Aturan Arsitektur

- `Environment` berada di paket `object`.
- Paket `object` tidak boleh mengimpor `evaluator`.
- Paket `stdlib` tidak boleh mengimpor `evaluator`; pemanggilan fungsi IDN memakai callback `stdlib.Config.Call`.
- `format` dan `paket` hanya bergantung pada pustaka standar Go.
- `vm` boleh memakai `ast`, `object`, `evaluator`, `parser`, `lexer`, dan `token`.
- `lsp` memakai `ast`, `lexer`, `parser`, dan `version`; CLI menggabungkan semua paket di `cmd/idn`.
- `version` adalah sumber tunggal nomor versi untuk CLI dan LSP; jangan menulis versi literal di paket lain. Jalankan `make verify-version` setelah mengubah versi atau dokumen rilis.
- v2.4.0 tidak memiliki dual-runtime atau flag `--kompatibel-v1`; perubahan kompatibilitas didokumentasikan di `docs/migrasi-v1-ke-v2.md` dan divalidasi oleh `idn migrasi`.
- `assets/` menyimpan ikon resmi; `installer/idn.iss` adalah sumber installer Windows.
- Jaga agar `lexer`, `parser`, `object`, dan `evaluator` tetap terpisah sesuai tanggung jawabnya.
- Jelaskan keputusan desain yang ambigu di `docs/bahasa.md`.

## Commit

Gunakan Conventional Commits, misalnya:

```text
feat(evaluator): tambahkan dukungan ...
fix(parser): perbaiki ...
docs: perbarui ...
test: tambahkan ...
chore(release): v2.4.0
```

## Alur Rilis v2

Prosedur lengkap rilis patch `v2.x`, termasuk pemeriksaan pra-rilis, guard tag, verifikasi aset, dan larangan memindahkan tag, ada di [`docs/rilis-patch.md`](docs/rilis-patch.md).

1. Pastikan `make verify-version`, `go test ./...`, `golangci-lint run`, fuzz, benchmark, dan snapshot GoReleaser lulus.
2. Naikkan `version/version.go`, default `AppVersion` di `installer/idn.iss`, serta versi terbaru di `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `docs/cli.md`, `docs/instalasi.md`, dan `docs/arsitektur.md`.
3. Buat commit rilis `chore(release): v2.4.0` dan pastikan `make verify-version` lulus.
4. Minta persetujuan pengguna sebelum membuat atau mendorong tag. Tag rilis wajib `v` + `version.Version` (`v2.4.0`) dan dipasang pada commit rilis; jangan memindahkan tag yang sudah terbit atau force push.
5. Workflow Release harus memverifikasi kecocokan tag sebelum build; jangan merilis bila tag dan `version.Version` berbeda.
6. Untuk rilis v2, aset memakai nama `idn_2.4.0_*`; perbarui tautan unduhan dan nama aset installer di dokumentasi pada commit rilis.

## Pull Request

1. Buat branch dari `master`.
2. Sertakan test untuk perubahan fitur atau perbaikan bug.
3. Jalankan `make verify-version`, `go test ./...`, `go test -race ./...`, dan `golangci-lint run`.
4. Perbarui dokumentasi bila perilaku bahasa atau CLI berubah.
5. Jelaskan perubahan dan hasil test pada deskripsi PR.

## Laporan Perubahan

- Perubahan perilaku bahasa wajib dicatat di `docs/bahasa.md` bila relevan.
- Perubahan kompatibilitas dan migrasi dicatat di `docs/migrasi-v1-ke-v2.md`.
- Perubahan besar dicatat di `CHANGELOG.md`; selama pengembangan v2 tambahkan entri di bagian `[Unreleased]`.
- Jangan meng-commit kredensial atau berkas rahasia.

## Lisensi

Dengan berkontribusi, Anda menyetujui kontribusi dilisensikan di bawah Apache License 2.0.
