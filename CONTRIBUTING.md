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
go test ./...
go test ./... -cover -coverprofile=coverage.out
go tool cover -func=coverage.out
```

Test fuzz:

```bash
go test ./lexer -fuzz=FuzzLexer -fuzztime=30s
go test ./parser -fuzz=FuzzParser -fuzztime=30s
```

Benchmark evaluator:

```bash
go test ./evaluator -run '^$' -bench BenchmarkFibonacci -benchmem
```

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
- `lsp` memakai `lexer`, `parser`, dan `version`; CLI menggabungkan semua paket di `cmd/idn`.
- `version` adalah sumber tunggal nomor versi untuk CLI dan LSP; jangan menulis versi literal di paket lain.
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
chore(release): v1.1.1
```

## Pull Request

1. Buat branch dari `master`.
2. Sertakan test untuk perubahan fitur atau perbaikan bug.
3. Jalankan `go test ./...` dan `golangci-lint run`.
4. Perbarui dokumentasi bila perilaku bahasa atau CLI berubah.
5. Jelaskan perubahan dan hasil test pada deskripsi PR.

## Laporan Perubahan

- Perubahan perilaku bahasa wajib dicatat di `docs/bahasa.md` bila relevan.
- Perubahan besar dicatat di `CHANGELOG.md`.
- Jangan meng-commit kredensial atau berkas rahasia.

## Lisensi

Dengan berkontribusi, Anda menyetujui kontribusi dilisensikan di bawah Apache License 2.0.
