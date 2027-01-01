# Proposal Fase 28: Tooling dan Ekosistem (v3.2)

- **Tanggal:** 2027-01-01
- **Status:** Disetujui pengguna; diimplementasikan pada Fase 28
- **Baseline:** v3.1.0 (`e5bbfc8`)
- **Ruang lingkup:** Fase 28; alat dan ekosistem, tanpa perubahan sintaks/semantik bahasa inti.

## Prinsip

- Tidak ada breaking change sintaks atau runtime; fitur alat bersifat aditif.
- Semua perintah/API baru memiliki test; `go test -race`, lint, fuzz, coverage ≥80%, dan `make verify-version` wajib lulus.
- Versi rilis: `v3.2.0`.

## 28.1 LSP Lanjutan

- `textDocument/definition`: lompat ke deklarasi identifier (`var`/`tetap`/parameter/fungsi/kelas/antarmuka/enum/metode/field) di dokumen yang sama; dukung scope kasar (deklarasi terdekat sebelum posisi) dan impor lokal (`./modul` menuju berkas modul untuk `modul.nama` bila dapat dibaca).
- `textDocument/rename`: rename simbol di dokumen yang sama (identifier, metode/field sederhana, parameter); kembalikan `WorkspaceEdit` perubahan teks; tolak rename keyword atau posisi tanpa simbol.
- `completion` kontekstual: anggota setelah `.` untuk modul bawaan, kelas/instans lokal, enum; label method/field/export modul; saat biasa tetap daftar keyword/builtin/modul.
- **Diagnostik tipe** (ringan, statis): laporkan peringatan bila anotasi tipe tidak dikenal (`Angka`, `Teks`, `Boolean`, `Kosong`, `Daftar`, `Peta`, `Fungsi`, `Kelas`, `Instans`, `Modul`, `Rentang`, `Enum`, `Antarmuka`, `Bulat`, kelas/antarmuka/enum lokal, dan kelas error bawaan). Severity warning; tidak mengubah diagnostik sintaks error.
- Kapabilitas server: `definitionProvider`, `renameProvider`, `completionProvider.triggerCharacters: [".", ":"]`; sinkronisasi dokumen tetap 2.
- Batasan: analisis intra-dokumen; rename tidak lintas berkas pada Fase 28 (didokumentasikan).

## 28.2 Ekstensi VS Code

- Direktori `editors/vscode/` berisi extension minimal (`package.json`, `language-configuration.json`, `syntaxes/idn.tmLanguage.json`, README) untuk ekstensi `.idn`, highlighting keyword/komentar/string/angka/operator, bracket matching, komentar `#` `//`.
- Tidak memerlukan dependensi npm; `package.json` mendeklarasikan `contributes.languages`, `grammars`, `configuration`.
- Uji validasi JSON dan cakupan keyword di test Go (membaca berkas agar perubahan grammar tidak rusak).

## 28.3 Debugger DAP

- Perintah `idn dap` menjalankan server **Debug Adapter Protocol** melalui stdio (Content-Length framing, JSON).
- Mendukung pesan minimal: `initialize` (kapabilitas), `launch`/`configurationDone`/`setBreakpoints`/`threads`/`stackTrace`/`scopes`/`variables`/`continue`/`next`/`stepIn`/`stepOut`/`disconnect`/`terminate` untuk satu thread.
- Eksekusi memakai evaluator dengan `SetStepHook` (sama seperti `idn debug`), mendukung breakpoint baris, langkah, stack frame, variabel scope, dan event `stopped`/`output`/`terminated`.
- Implementasi minimal: `launch` menerima `program` (path `.idn`) dan menjalankan; `setBreakpoints` baris; `continue` sampai breakpoint/akhir atau error; `next`/`stepIn` lanjut satu statement; `variables` dari snapshot environment frame teratas; error runtime dilaporkan sebagai output/terminated.
- Fase 28 memakai evaluator (bukan VM) untuk debugger DAP, konsisten dengan `idn debug`; didokumentasikan.

## 28.4 `idn doc`

- `idn doc [path...]` mengekstrak komentar dokumentasi (`#`/`//` tepat sebelum deklarasi tingkat atas fungsi, kelas, metode, variabel/konstanta, antarmuka, enum) dari berkas `.idn`, lalu mencetak dokumentasi Markdown ke stdout.
- Format: `# Dokumentasi <nama berkas>`, bagian untuk setiap deklarasi dengan judul jenis/nama dan komentar; `--json` opsional? Usulan minimal Markdown saja; `--check` tidak diperlukan.
- Tanpa path: direktori kerja saat ini rekursif; direktori `.git`, `.idn`, `vendor` dilewati; urutan alfabetis.

## 28.5 Package Registry dan Checksum

- Perluas `idn paket` dengan sumber registry/HTTP:
  - `paket tambah <nama> http:<url> [versi]` atau `https://...` (usulan `http:`/`https:`/`registry:` diizinkan) mengunduh arsip `.tar.gz` atau berkas `.idn` tunggal? Usulan arsip `.tar.gz` yang berisi `idn.toml` di root (atau satu berkas `<nama>.idn`).
  - Verifikasi checksum SHA-256: `idn.toml` dependensi dapat menyertakan `sha256 = "<hex>"`; `paket tambah ... --sha256 <hex>`; saat `pasang` verifikasi checksum bila ada di manifest/lock; mismatch -> error.
  - Lock menyimpan `checksum` untuk sumber HTTP (mempertahankan skema `idn.lock` v1 secara kompatibel dengan menambah field opsional? Usulan: field `checksum` opsional, parser lama mengabaikan? **Perlu keputusan:** menambah field opsional `checksum` di entri lock dianggap kompatibel mundur (parser v1 tidak menolak field tak dikenal?); jika tidak, simpan checksum di manifest dan verifikasi ulang dari sumber/cache. Usulan: simpan `sha256` di manifest dan `checksum` opsional di lock; parser lock baru menerima field tersebut dan tetap membaca lock v1 yang ada.
  - Default registry tidak ditambahkan; pengguna memberi URL eksplisit. Izin jaringan? `paket` adalah CLI di luar runtime bahasa; tidak memakai `stdlib.Permissions` (tetapi didokumentasikan). Bila `Privacy`: gunakan `http.Get` dengan timeout 30s, batas ukuran unduhan 64 MiB, tolak path traversal `..` saat ekstraksi.
- **Perlu keputusan:** setuju dengan format sumber `http:`/`https:` + arsip `.tar.gz` + field checksum `sha256` di manifest dan `checksum` opsional di lock? Atau minta semantik lain.

## 28.6 Playground WebAssembly

- `cmd/idn-playground/` (atau `playground/`) membangun `js/wasm` (`GOOS=js GOARCH=wasm`) yang mengekspos fungsi JS `idnRun(source, input)` mengembalikan JSON `{stdout, stderr, exit_code}` menggunakan evaluator/VM dan `stdlib.Config` in-memory (tanpa akses berkas/jaringan; Permissions ditolak; sleep no-op; rand/time deterministik? Untuk playground rand normal/Now waktu nyata, tetapi tanpa berkas/jaringan).
- Halaman web minimal `playground/index.html` dengan textarea kode, tombol Jalankan, output, memuat `wasm_exec.js` + `idn.wasm` (build instructions di README).
- Test Go untuk fungsi inti playground (tanpa menjalankan browser): wrapper `Run(source, input)` di paket `playground` (build tag? hanya file yang dapat test di host dengan evaluator) dan skrip build `scripts/build-playground.sh` (bukan Go test wajib menjalankan wasm). Build WASM diverifikasi bila toolchain mendukung `GOOS=js GOARCH=wasm`.

## 28.7 Situs Dokumentasi dan Tutorial Bertahap

- Direktori `site/` berisi situs statis sederhana (HTML/CSS tanpa dependensi npm) yang menautkan/menyalin halaman utama dokumentasi: `index.html`, `bahasa.html`, `tutorial.html`, `cli.html`, `instalasi.html`, `performa.html`, `playground.html` (placeholder menuju playground).
- Skrip `scripts/build-site.sh` (atau Go) menyalin `docs/*.md` yang relevan dan `README.md` ke `site/` sebagai Markdown/HTML sederhana? Usulan minimal: `site/index.html` berisi daftar tautan ke dokumen Markdown di repositori GitHub + ringkasan fitur; tidak membuat generator Markdown kompleks. **Perlu keputusan:** apakah situs statis cukup (HTML/CSS + tautan ke `docs/`), atau perlu konversi Markdown ke HTML otomatis di Go?
- Usulan: situs statis `site/` dengan HTML/CSS dan halaman lebih lengkap dari `docs` (halaman HTML terpisah untuk tutorial/CLI/bahasa yang merangkum dan menautkan dokumen sumber), diuji dengan memastikan semua tautan lokal ada.

## Pertanyaan Persetujuan

1. Setujui ruang lingkup 28.1–28.7 dan versi `v3.2.0`?
2. Setujui batasan LSP intra-dokumen (definition/rename) dan diagnostik tipe warning?
3. Setujui DAP memakai evaluator (bukan VM) pada Fase 28?
4. Setujui format registry `http:`/`https:` arsip `.tar.gz` + `sha256` manifest + `checksum` opsional lock?
5. Setujui playground WASM (`cmd/idn-playground` + `playground/index.html`) dan situs statis `site/` tanpa dependensi eksternal?

## Rencana Verifikasi

- Test unit LSP/DAP/doc/paket registry/playground/site; race, lint, fuzz 5 menit, coverage ≥80%, verify-version.
- Build WASM bila toolchain mendukung; perbarui CLI/docs/README/CHANGELOG/versi 3.2.0/TODO-v3, laporan fase.
- Tag `v3.2.0` hanya setelah persetujuan pengguna.
