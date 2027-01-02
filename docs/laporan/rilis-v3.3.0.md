# Laporan Rilis v3.3.0: Pengetatan Keamanan

- **Tanggal:** 2027-01-02
- **Status:** Selesai — implementasi, verifikasi lokal, dan CI sukses; tag `v3.3.0` menunggu persetujuan pengguna.

## Pekerjaan Selesai

- Proposal: `docs/proposal/pengetatan-keamanan-v3.3.md`.
- **5 Izin akses dari CLI:**
  - Flag `--tolak=berkas,jaringan,lingkungan,keluar` (juga `--tolak nilai`) pada `run`, `vm`, `eval`, `repl`, `test`, dan `build`.
  - Tanpa flag, semua izin tetap diizinkan; nama izin tidak dikenal dan daftar kosong menghasilkan error penggunaan.
  - Izin diwarisi oleh tugas, handler HTTP, modul lokal, modul paket, dan modul bawaan (satu `stdlib.Permissions` per runtime).
  - `idn build --tolak=...` menanam izin pada payload `<<IDN_PAYLOAD_V2>>`; binary menjalankan program dengan izin itu. Tanpa `--tolak`, binary memakai izin bawaan; payload V1 lama tetap dibaca dengan izin default.
- **6 Verifikasi paket:**
  - Paket URL (`http:`/`https:`) wajib memiliki `sha256` 64 digit hex; tanpa/invalid ditolak sebelum unduh, dengan pesan yang menjelaskan `idn paket tambah <nama> <sumber> --sha256 <hex>` atau field `sha256` di `idn.toml`.
  - URL `http://` dan pengalihan ke `http://` ditolak kecuali `idn paket pasang --izinkan-http`; pengalihan dibatasi 10.
  - Checksum tidak cocok menghasilkan pesan beserta perintah perbaikan; dicatat di `docs/migrasi-v2-ke-v3.md` bagian v3.3.0 dan `docs/cli.md`/`docs/paket.md`.
- Versi `3.3.0`, installer, README, CHANGELOG, CONTRIBUTING, `docs/cli.md`, `docs/instalasi.md`, `docs/arsitektur.md`, `docs/bahasa.md`, `docs/paket.md`, `docs/migrasi-v2-ke-v3.md`, `AGENTS.md`, dan `TODO-v3.2.1.md` diperbarui. `make verify-version` lulus.

## Berkas yang Dibuat atau Diubah

- Baru: `docs/proposal/pengetatan-keamanan-v3.3.md`, `evaluator/permissions_test.go`, `vm/permissions_test.go`, `paket/security_test.go`, `cmd/idn/security_test.go`, `docs/laporan/rilis-v3.3.0.md`.
- Diubah: `cmd/idn/{cli.go,vm.go,repl.go,test.go,build.go,paket.go,main.go,build_test.go}`, `paket/paket.go`, `paket/registry_test.go`, `paket/archive_limits_test.go`, `docs/{bahasa.md,cli.md,paket.md,migrasi-v2-ke-v3.md,arsitektur.md,instalasi.md}`, versi/rilis dokumen.

## Hasil Test

- `make verify-version`: lulus untuk `version.Version = 3.3.0`.
- `go test ./... -count=1`: seluruh paket lulus.
- `go test -race ./... -count=1`: seluruh paket lulus.
- `golangci-lint run`: 0 isu.
- Coverage: total 80,2%; evaluator 80,8%, VM 82,0%, paket 81,0%.
- Benchmark: benchstat commit dasar `5e4c416` vs branch; `scripts/bench-gate.sh` lulus pada run ulang (variasi lingkungan; tidak ada perubahan kode evaluator/VM).
- `git diff --check`: lulus.
- CI: run `53249086352` pada commit `314d4e1` sukses seluruh job.

## Bug yang Diperbaiki

- `installHTTP` menerima URL yang sudah berisi skema ganda dari manifest inline; kini URL dinormalisasi.
- Test registry HTTP lama disesuaikan agar memakai `InstallWithOptions{AllowHTTP: true}` karena `http://` kini ditolak bawaan.
- `runVMFile`/`runVMSource` wrapper tidak terpakai dihapus setelah penambahan varian berizin.

## Commit

- `f2ffaed` — `feat(security): izin --tolak dan verifikasi paket URL`
- `21e25b0` — `chore(release): v3.3.0`

## Kendala atau Pertanyaan

- Tag `v3.3.0` belum dibuat; menunggu persetujuan pengguna.
- Benchmark lokal bervariasi pada mesin bersama; gate lulus pada pengulangan. CI benchmark membandingkan commit dasar dan baru pada runner yang sama.

## Langkah Berikutnya

1. CI commit rilis sudah sukses (run `53249086352`).
2. Setelah persetujuan pengguna, buat dan dorong tag `v3.3.0`, lalu verifikasi workflow rilis dan aset.
