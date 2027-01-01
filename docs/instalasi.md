# Instalasi IDN v3.1.0

Dokumen ini menjelaskan cara memasang IDN dari rilis resmi, dari kode sumber, dan cara membangun installer Windows.

## 1. Unduh Rilis Resmi

Rilis tersedia di halaman GitHub Releases:

<https://github.com/IshikawaUta/IDN-Lang/releases/tag/v3.1.0>

Aset yang tersedia:

| Berkas | Keterangan |
|---|---|
| `idn_3.1.0_linux_amd64.tar.gz` | Binary Linux x86-64 |
| `idn_3.1.0_linux_arm64.tar.gz` | Binary Linux ARM64 |
| `idn_3.1.0_darwin_amd64.tar.gz` | Binary macOS Intel |
| `idn_3.1.0_darwin_arm64.tar.gz` | Binary macOS Apple Silicon |
| `idn_3.1.0_windows_amd64.tar.gz` | Binary Windows x86-64 |
| `idn_3.1.0_windows_arm64.tar.gz` | Binary Windows ARM64 |
| `idn_3.1.0_windows_amd64_setup.exe` | Installer Windows x86-64 berbasis Inno Setup |
| `checksums.txt` | SHA-256 seluruh aset, termasuk installer Windows |

## 2. Memverifikasi Checksum

Verifikasi sebelum menjalankan binary. Di Linux:

```bash
sha256sum -c checksums.txt
```

Di macOS:

```bash
shasum -a 256 -c checksums.txt
```

Di Windows PowerShell:

```powershell
Get-Content checksums.txt | ForEach-Object {
    $hash, $file = $_ -split '  ', 2
    $actual = (Get-FileHash -Algorithm SHA256 $file).Hash.ToLower()
    if ($actual -ne $hash.ToLower()) { throw "Checksum tidak cocok: $file" }
}
```

Hanya verifikasi berkas yang sudah diunduh; checksum untuk berkas lain dapat diabaikan bila berkas tersebut tidak diunduh.

## 3. Windows

### 3.1 Installer

Jalankan `idn_3.1.0_windows_amd64_setup.exe`. Installer dibuat dengan Inno Setup 6.7.1.

- Direktori default: `C:\Program Files\IDN`.
- Direktori instalasi otomatis ditambahkan ke `PATH` sistem, sehingga `idn` dapat dijalankan dari terminal baru.
- Shortcut Start Menu dan opsi shortcut Desktop membuka REPL (`idn repl`).
- Entri `PATH` dihapus otomatis saat uninstall.
- Uninstall melalui **Settings > Apps > Installed apps > IDN > Uninstall**.
- Installer memerlukan Windows 64-bit yang kompatibel dengan x64.

### 3.2 Arsip ZIP/TAR

1. Ekstrak `idn_3.1.0_windows_amd64.tar.gz`.
2. Tambahkan direktori hasil ekstrak ke `PATH`, atau pindahkan `idn.exe` ke direktori yang sudah ada di `PATH`.
3. Buka terminal baru, lalu jalankan:

```powershell
idn version
```

## 4. Linux dan macOS

```bash
tar -xzf idn_3.1.0_linux_amd64.tar.gz
sudo install -m 0755 idn /usr/local/bin/idn
idn version
```

Ganti nama arsip sesuai platform dan arsitektur. Tanpa akses `sudo`, pasang ke direktori pengguna:

```bash
mkdir -p "$HOME/.local/bin"
tar -xzf idn_3.1.0_linux_amd64.tar.gz -C "$HOME/.local/bin"
export PATH="$HOME/.local/bin:$PATH"
idn version
```

Tambahkan baris `export PATH="$HOME/.local/bin:$PATH"` ke `~/.bashrc` atau `~/.zshrc` agar permanen.

## 5. Instalasi dari Kode Sumber

Prasyarat: Go 1.22 atau lebih baru (proyek dikembangkan dan diuji dengan Go 1.27.5).

Dengan `make`:

```bash
make build
./bin/idn version
```

Tanpa `make`:

```bash
go build -o bin/idn ./cmd/idn
./bin/idn version
```

Pasang manual ke `PATH`:

```bash
sudo install -m 0755 bin/idn /usr/local/bin/idn
```

## 6. Verifikasi Instalasi

```bash
idn version
idn eval "6 * 7"
idn run examples/halo.idn
```

Keluaran yang diharapkan:

```text
IDN v3.1.0
42
Halo, dunia!
```

`idn lsp` melaporkan `serverInfo.version` yang sama dengan `idn version`.

### 6.1 Menyiapkan Proyek untuk v3.1.0

Rilis stabil yang diunduh dari halaman rilis saat ini adalah v3.1.0. Untuk proyek v1 yang akan ditingkatkan, periksa proyek terlebih dahulu:

```bash
idn migrasi --check .
idn migrasi .
idn paket pasang
```

`--check` tidak mengubah berkas. Pada v3.1.0 sintaks bahasa serta skema `idn.toml`/`idn.lock` tetap kompatibel dengan v1; cache `.idn/paket/` boleh dihapus dan dibangun ulang. Panduan lengkap ada di [`docs/migrasi-v1-ke-v2.md`](migrasi-v1-ke-v2.md) dan [`docs/migrasi-v2-ke-v3.md`](migrasi-v2-ke-v3.md).

## 7. Membangun Installer Windows

Sumber installer berada di `installer/idn.iss`, dengan ikon di `assets/icon.ico` (sumber `assets/icon.svg`, pratinjau `assets/icon.png`).

Prasyarat di Windows:

- [Inno Setup 6.7.1](https://jrsoftware.org/isdl.php).
- Berkas `idn.exe` hasil build Windows amd64 di direktori `dist-win` (atau direktori lain yang diberikan lewat `/DSourceDir`).

Contoh dari root repositori:

```powershell
iscc /DAppVersion=3.1.0 /DSourceDir="$PWD\dist-win" /DOutputDir="$PWD\dist-installer" /DIconFile="$PWD\assets\icon.ico" installer\idn.iss
```

Hasilnya: `dist-installer\idn_3.1.0_windows_amd64_setup.exe`. Workflow GitHub Actions `Release` menjalankan langkah ini otomatis setelah GoReleaser selesai, menambahkan checksum installer ke `checksums.txt`, lalu mengunggah installer ke GitHub Release.

## 8. Uninstall

- Windows: gunakan **Settings > Apps** atau panel **Add or Remove Programs**.
- Linux/macOS: hapus binary `idn` dari direktori instalasi. Cache package manager proyek berada di `.idn/paket/` di dalam proyek dan dapat dihapus terpisah.
