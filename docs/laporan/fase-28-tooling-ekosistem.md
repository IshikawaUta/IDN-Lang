# Laporan Fase 28: Tooling dan Ekosistem (v3.2)

- **Tanggal:** 2027-01-01
- **Status:** Selesai — implementasi, verifikasi lokal, CI, dan rilis `v3.2.0` terverifikasi.

## Pekerjaan Selesai

- **28.1 LSP:** `definition`, `rename`, completion anggota kontekstual, diagnostik tipe warning, kapabilitas definition/rename/completion trigger.
- **28.2 Ekstensi VS Code:** `editors/vscode/` (package.json, language-configuration, syntaxes/idn.tmLanguage.json, README).
- **28.3 DAP:** `idn dap` server DAP stdio berbasis evaluator (breakpoint, next/stepIn/stepOut, stackTrace, scopes, variables, threads, terminate/disconnect) + test.
- **28.4 `idn doc`:** ekstraksi komentar deklarasi menjadi Markdown + test.
- **28.5 Registry:** sumber HTTP/HTTPS `.tar.gz`, verifikasi SHA-256, `sha256` manifest, `checksum` opsional lock, `paket tambah --sha256`, validasi ukuran/path traversal + test.
- **28.6 Playground WASM:** `playground/` (`Run`, index.html) dan `cmd/idn-playground/main.go`; test `Run`.
- **28.7 Situs statis:** `site/index.html` dan README.
- Versi `3.2.0`, README, CHANGELOG, docs cli/arsitektur/bahasa, proposal, TODO diperbarui.

## Hasil Test

- `make verify-version`: lulus untuk `version.Version` = `3.2.0`.
- `go test ./... -count=1`: seluruh paket lulus.
- `go test -race ./... -count=1`: lulus.
- `golangci-lint run`: 0 isu; `git diff --check`: lulus.
- Coverage: **80,0%**.
- Fuzz diferensial 5 menit: **PASS**, 926.725 eksekusi, 37 interesting baru.
- CI GitHub Actions run `53186956138` pada `master` `0eb46da`: sukses seluruh 7 job (Test Ubuntu/macOS/Windows, Race, Lint, Govulncheck, Benchmark).
- Rilis `v3.2.0`: tag anotasi `v3.2.0` pada `0eb46da`; workflow Release run `53188739625` sukses (`guard`, `release`, `installer`); CI tag run `53188739556` sukses; 8 aset tersedia dan seluruh checksum cocok; binary Linux `IDN v3.2.0`, `eval "6 * 7"` -> `42`.
- Tidak ada blocker. Tag `v3.2.0` tidak dipindahkan setelah diterbitkan.

## Commit

- `64ec73a` — `feat(tooling): LSP lanjutan, idn doc, registry HTTP, playground, dan ekstensi VS Code`
- `9b62a1a` — `test(tooling): tambahkan test registry HTTP dan fitur LSP`
- `f016ce1` — `feat(tooling): DAP debugger dan penutupan fase 28`
- `015fce0` — `test(dap): tambahkan test server DAP dasar`

## Kendala atau Pertanyaan

- Tidak ada blocker. Tag `v3.2.0` tidak dipindahkan.

## Langkah Berikutnya

1. Tidak ada langkah rilis lanjutan; tag `v3.2.0` sudah terbit dan tidak dipindahkan.
2. Jangan mulai Fase 29 tanpa persetujuan pengguna.
