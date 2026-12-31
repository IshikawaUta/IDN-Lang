package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/IshikawaUta/IDN-Lang/paket"
)

type packageRegistrar interface {
	RegisterPackageModule(name, path string)
}

func findProjectDir(startDir string) string {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return ""
	}
	for {
		info, statErr := os.Stat(filepath.Join(dir, paket.ManifestName))
		if statErr == nil && !info.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func registerProjectPackages(registrar packageRegistrar, filename string) error {
	dir := filepath.Dir(filename)
	if dir == "" {
		dir = "."
	}
	projectDir := findProjectDir(dir)
	if projectDir == "" {
		return nil
	}
	modules, err := paket.ModulePaths(projectDir)
	if err != nil {
		return fmt.Errorf("gagal memuat paket proyek: %w", err)
	}
	for name, path := range modules {
		registrar.RegisterPackageModule(name, path)
	}
	return nil
}
