# Laporan Fase 14: Bytecode VM v2

- **Tanggal:** 2026-12-31
- **Status:** Selesai

## Pekerjaan Selesai

- Meninjau `docs/v2/spesifikasi.md`: tidak ada fitur bahasa baru pada v2.0.0 minimal, sehingga compiler dan opcode VM tidak memerlukan perubahan kode produksi.
- Memverifikasi parity semantik evaluator vs VM untuk:
  - pewarisan, mixin, `diri`, dan metode;
  - closure yang menangkap nilai iterasi;
  - urutan penyisipan peta setelah update;
  - penanganan error `coba`/`tangkap`;
  - format runtime error dan stack trace fungsi.
- Menambahkan `vm/v2_parity_test.go`:
  - `TestV2VMParity` membandingkan hasil evaluator dan VM pada kasus kompatibilitas v2;
  - `TestV2VMParityRuntimeError` membandingkan pesan error dan jejak pemanggilan.
- Menambahkan `vm/benchmark_test.go` dengan `BenchmarkVMFibonacci` sebagai baseline benchmark VM.
- Menjalankan benchmark evaluator dan VM:
  - `BenchmarkFibonacci` evaluator: sekitar **52,4 ms/op** (`52.448.515 ns/op`), `7.198.507 B/op`, `155.591 allocs/op`;
  - `BenchmarkVMFibonacci`: sekitar **53,4 ms/op** (`53.444.611 ns/op`), `9.328.529 B/op`, `128.663 allocs/op`.
- Tidak ada perubahan stack trace atau format error; test parity lulus.

## Berkas yang Dibuat atau Diubah

Dibuat:

- `vm/v2_parity_test.go`
- `vm/benchmark_test.go`
- `docs/laporan/fase-14-vm-v2.md`

Diubah:

- `TODO-v2.md`

## Hasil Test

- `go test ./...`: lulus semua paket, termasuk parity test VM baru.
- `golangci-lint run`: 0 isu.
- `gofmt -s`: file test/benchmark baru sudah terformat.
- Benchmark evaluator dan VM berhasil; tidak ada perubahan kode produksi sehingga tidak ada regresi performa yang disebabkan fase ini.
- Coverage baseline **84,3%** tetap berlaku.

## Bug yang Diperbaiki

- Tidak ada bug yang ditemukan pada fase ini.

## Commit

- `26ac0eb` — `test(vm): tambahkan test parity evaluator dan VM v2`
- Laporan fase 14 dibuat terpisah dengan pesan `docs(laporan): laporan fase 14`.

## Kendala atau Pertanyaan

- Tidak ada blocker. Tidak ada commit fitur VM karena tidak ada perubahan bytecode/semantik pada v2.0.0 minimal.

## Langkah Berikutnya

- Lanjut ke Fase 15: audit stdlib, pertahankan injeksi I/O dan determinisme test, tambahkan regresi kompatibilitas v2 bila diperlukan.
