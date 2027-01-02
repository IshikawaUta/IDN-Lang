package main

import (
	"fmt"
	"io"
	"os"

	"github.com/IshikawaUta/IDN-Lang/paket"
)

const paketUsage = `Penggunaan: idn paket <perintah>
Perintah:
  init                         membuat idn.toml di direktori kerja
  tambah <nama> <sumber> [versi] menambah dependensi (path:... atau git:...)
  hapus <nama>                 menghapus dependensi
  daftar                       menampilkan dependensi
  pasang [--izinkan-http]      memasang dependensi dan menulis idn.lock`

func paketCommand(args []string, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	dir, err := os.Getwd()
	if err != nil {
		writeError(errOut, fmt.Sprintf("tidak dapat menentukan direktori kerja: %v", err), lookupEnv, tty)
		return 1
	}
	return paketCommandInDir(args, dir, out, errOut, lookupEnv, tty)
}

func paketCommandInDir(args []string, dir string, out, errOut io.Writer, lookupEnv envLookup, tty ttyCheck) int {
	if len(args) == 0 {
		fmt.Fprintln(errOut, paketUsage)
		return 1
	}
	switch args[0] {
	case "init":
		if len(args) != 1 {
			fmt.Fprintln(errOut, "Penggunaan: idn paket init")
			return 1
		}
		if err := paket.Init(dir); err != nil {
			writeError(errOut, fmt.Sprintf("gagal membuat paket: %v", err), lookupEnv, tty)
			return 1
		}
		fmt.Fprintf(out, "%s dibuat\n", paket.ManifestName)
		return 0
	case "tambah":
		if len(args) < 3 {
			fmt.Fprintln(errOut, "Penggunaan: idn paket tambah <nama> <sumber> [versi] [--sha256 <hex>]")
			return 1
		}
		version := ""
		checksum := ""
		for i := 3; i < len(args); i++ {
			if args[i] == "--sha256" {
				if i+1 >= len(args) {
					fmt.Fprintln(errOut, "Penggunaan: idn paket tambah <nama> <sumber> [versi] [--sha256 <hex>]")
					return 1
				}
				checksum = args[i+1]
				i++
				continue
			}
			if version != "" {
				fmt.Fprintln(errOut, "Penggunaan: idn paket tambah <nama> <sumber> [versi] [--sha256 <hex>]")
				return 1
			}
			version = args[i]
		}
		if err := paket.AddChecksum(dir, args[1], args[2], version, checksum); err != nil {
			writeError(errOut, fmt.Sprintf("gagal menambah dependensi: %v", err), lookupEnv, tty)
			return 1
		}
		fmt.Fprintf(out, "Dependensi '%s' ditambahkan\n", args[1])
		return 0
	case "hapus":
		if len(args) != 2 {
			fmt.Fprintln(errOut, "Penggunaan: idn paket hapus <nama>")
			return 1
		}
		if err := paket.Remove(dir, args[1]); err != nil {
			writeError(errOut, fmt.Sprintf("gagal menghapus dependensi: %v", err), lookupEnv, tty)
			return 1
		}
		fmt.Fprintf(out, "Dependensi '%s' dihapus\n", args[1])
		return 0
	case "daftar":
		if len(args) != 1 {
			fmt.Fprintln(errOut, "Penggunaan: idn paket daftar")
			return 1
		}
		dependencies, err := paket.List(dir)
		if err != nil {
			writeError(errOut, fmt.Sprintf("gagal membaca daftar dependensi: %v", err), lookupEnv, tty)
			return 1
		}
		if len(dependencies) == 0 {
			fmt.Fprintln(out, "Tidak ada dependensi")
			return 0
		}
		for _, dependency := range dependencies {
			if dependency.Version == "" {
				fmt.Fprintf(out, "%s\t%s\n", dependency.Name, dependency.Source)
				continue
			}
			fmt.Fprintf(out, "%s\t%s\t%s\n", dependency.Name, dependency.Version, dependency.Source)
		}
		return 0
	case "pasang":
		allowHTTP := false
		for _, arg := range args[1:] {
			if arg == "--izinkan-http" {
				allowHTTP = true
				continue
			}
			fmt.Fprintln(errOut, "Penggunaan: idn paket pasang [--izinkan-http]")
			return 1
		}
		lock, err := paket.InstallWithOptions(dir, paket.InstallOptions{AllowHTTP: allowHTTP})
		if err != nil {
			writeError(errOut, fmt.Sprintf("gagal memasang dependensi: %v", err), lookupEnv, tty)
			return 1
		}
		fmt.Fprintf(out, "Terpasang %d paket\n", len(lock.Entries))
		return 0
	case "help", "bantuan":
		fmt.Fprintln(out, paketUsage)
		return 0
	default:
		writeError(errOut, fmt.Sprintf("perintah paket tidak dikenal: %s", args[0]), lookupEnv, tty)
		fmt.Fprintln(errOut, paketUsage)
		return 1
	}
}
