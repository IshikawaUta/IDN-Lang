// Package paket implements the IDN package manager core.
package paket

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	ManifestName = "idn.toml"
	LockName     = "idn.lock"
	CacheDir     = ".idn"
	PackageDir   = "paket"
)

var (
	maxArchiveSize     int64 = 64 * 1024 * 1024
	maxExtractFileSize int64 = 64 * 1024 * 1024
	maxExtractTotal    int64 = 128 * 1024 * 1024
	maxExtractFiles    int   = 4096
)

type Dependency struct {
	Name    string
	Source  string
	Version string
	SHA256  string
}

type Manifest struct {
	Nama       string
	Versi      string
	Deskripsi  string
	Utama      string
	Dependensi map[string]Dependency
}

type LockEntry struct {
	Name     string
	Source   string
	Version  string
	Revision string
	Path     string
	Depends  []string
	Checksum string
}

type Lock struct {
	Entries []LockEntry
}

func ParseManifest(data []byte) (*Manifest, error) {
	manifest := &Manifest{Dependensi: make(map[string]Dependency)}
	section := ""
	lines := strings.Split(string(data), "\n")
	for number, raw := range lines {
		line := strings.TrimSpace(stripComment(raw))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("baris %d: tabel TOML tidak ditutup", number+1)
			}
			section = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "["), "]"))
			if section != "paket" && section != "dependensi" {
				return nil, fmt.Errorf("baris %d: tabel '%s' tidak dikenal", number+1, section)
			}
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("baris %d: pasangan key=value tidak valid", number+1)
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			return nil, fmt.Errorf("baris %d: key TOML kosong", number+1)
		}
		switch section {
		case "paket":
			text, err := parseString(value)
			if err != nil {
				return nil, fmt.Errorf("baris %d: %w", number+1, err)
			}
			switch key {
			case "nama":
				manifest.Nama = text
			case "versi":
				manifest.Versi = text
			case "deskripsi":
				manifest.Deskripsi = text
			case "utama":
				manifest.Utama = text
			default:
				return nil, fmt.Errorf("baris %d: key '%s' tidak dikenal pada [paket]", number+1, key)
			}
		case "dependensi":
			dependency, err := parseDependency(key, value)
			if err != nil {
				return nil, fmt.Errorf("baris %d: %w", number+1, err)
			}
			manifest.Dependensi[key] = dependency
		default:
			return nil, fmt.Errorf("baris %d: key berada di luar tabel", number+1)
		}
	}
	if manifest.Nama == "" {
		return nil, errors.New("manifest wajib memiliki nama paket")
	}
	if manifest.Versi == "" {
		return nil, errors.New("manifest wajib memiliki versi paket")
	}
	return manifest, nil
}

func stripComment(line string) string {
	inString := false
	quote := rune(0)
	for index, r := range line {
		if inString {
			if r == quote {
				inString = false
			}
			continue
		}
		if r == '"' || r == '\'' {
			inString = true
			quote = r
			continue
		}
		if r == '#' {
			return line[:index]
		}
	}
	return line
}

func parseString(value string) (string, error) {
	if len(value) < 2 {
		return "", errors.New("nilai harus berupa teks")
	}
	quote := value[0]
	if quote != '"' && quote != '\'' {
		return "", errors.New("nilai harus berupa teks")
	}
	if value[len(value)-1] != quote {
		return "", errors.New("teks tidak ditutup")
	}
	return value[1 : len(value)-1], nil
}

func parseDependency(name, value string) (Dependency, error) {
	if err := ValidateName(name); err != nil {
		return Dependency{}, err
	}
	if strings.HasPrefix(value, "{") {
		if !strings.HasSuffix(value, "}") {
			return Dependency{}, errors.New("tabel inline dependensi tidak ditutup")
		}
		fields := strings.Split(value[1:len(value)-1], ",")
		dependency := Dependency{Name: name}
		for _, field := range fields {
			field = strings.TrimSpace(field)
			if field == "" {
				continue
			}
			key, raw, ok := strings.Cut(field, "=")
			if !ok {
				return Dependency{}, errors.New("field dependensi tidak valid")
			}
			text, err := parseString(strings.TrimSpace(raw))
			if err != nil {
				return Dependency{}, err
			}
			switch strings.TrimSpace(key) {
			case "path":
				dependency.Source = "path:" + text
			case "git":
				dependency.Source = "git:" + text
			case "versi":
				dependency.Version = text
			case "sha256":
				dependency.SHA256 = text
			case "http":
				dependency.Source = "http:" + text
			case "https":
				dependency.Source = "https:" + text
			default:
				return Dependency{}, fmt.Errorf("field dependensi '%s' tidak dikenal", strings.TrimSpace(key))
			}
		}
		if dependency.Source == "" {
			return Dependency{}, errors.New("dependensi wajib memiliki path atau git")
		}
		return dependency, nil
	}
	text, err := parseString(value)
	if err != nil {
		return Dependency{}, err
	}
	if !strings.HasPrefix(text, "path:") && !strings.HasPrefix(text, "git:") && !strings.HasPrefix(text, "http:") && !strings.HasPrefix(text, "https:") {
		return Dependency{}, errors.New("sumber dependensi harus diawali 'path:', 'git:', 'http:', atau 'https:'")
	}
	return Dependency{Name: name, Source: text}, nil
}

func LoadManifest(dir string) (*Manifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, ManifestName)) //nolint:gosec // path diberikan pengguna
	if err != nil {
		return nil, fmt.Errorf("tidak dapat membaca %s: %w", ManifestName, err)
	}
	return ParseManifest(data)
}

func SaveManifest(dir string, manifest *Manifest) error {
	if manifest == nil {
		return errors.New("manifest tidak boleh kosong")
	}
	if err := ValidateName(manifest.Nama); err != nil {
		return err
	}
	if manifest.Versi == "" {
		return errors.New("versi paket tidak boleh kosong")
	}
	var b strings.Builder
	b.WriteString("[paket]\n")
	b.WriteString("nama = " + quote(manifest.Nama) + "\n")
	b.WriteString("versi = " + quote(manifest.Versi) + "\n")
	if manifest.Deskripsi != "" {
		b.WriteString("deskripsi = " + quote(manifest.Deskripsi) + "\n")
	}
	if manifest.Utama != "" {
		b.WriteString("utama = " + quote(manifest.Utama) + "\n")
	}
	if len(manifest.Dependensi) > 0 {
		b.WriteString("\n[dependensi]\n")
		names := make([]string, 0, len(manifest.Dependensi))
		for name := range manifest.Dependensi {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			dependency := manifest.Dependensi[name]
			b.WriteString(name + " = ")
			kind, source := splitSource(dependency.Source)
			fields := []string{kind + " = " + quote(source)}
			if dependency.Version != "" {
				fields = append(fields, "versi = "+quote(dependency.Version))
			}
			if dependency.SHA256 != "" {
				fields = append(fields, "sha256 = "+quote(dependency.SHA256))
			}
			b.WriteString("{ " + strings.Join(fields, ", ") + " }\n")
		}
	}
	return os.WriteFile(filepath.Join(dir, ManifestName), []byte(b.String()), 0o644) //nolint:gosec // manifest proyek
}

func quote(value string) string {
	return "\"" + strings.ReplaceAll(strings.ReplaceAll(value, "\\", "\\\\"), "\"", "\\\"") + "\""
}

func splitSource(source string) (kind, value string) {
	if index := strings.Index(source, ":"); index >= 0 {
		return source[:index], source[index+1:]
	}
	return "path", source
}

func ValidateName(name string) error {
	if name == "" {
		return errors.New("nama paket tidak boleh kosong")
	}
	if name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("nama paket '%s' tidak aman", name)
	}
	for index, r := range name {
		if index == 0 && r != '_' && !isLetter(r) {
			return fmt.Errorf("nama paket '%s' tidak valid", name)
		}
		if index > 0 && r != '_' && r != '-' && r != '.' && !isLetter(r) && !isDigit(r) {
			return fmt.Errorf("nama paket '%s' tidak valid", name)
		}
	}
	return nil
}

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

func Init(dir string) error {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	path := filepath.Join(absDir, ManifestName)
	if _, statErr := os.Stat(path); statErr == nil {
		return fmt.Errorf("%s sudah ada", ManifestName)
	}
	manifest := &Manifest{Nama: defaultPackageName(absDir), Versi: "1.0.0", Dependensi: make(map[string]Dependency)}
	return SaveManifest(absDir, manifest)
}

func defaultPackageName(dir string) string {
	base := filepath.Base(dir)
	var b strings.Builder
	for index, r := range base {
		valid := r == '_' || r == '-' || r == '.' || isLetter(r) || (index > 0 && isDigit(r))
		if !valid {
			r = '_'
		}
		if index == 0 && r != '_' && !isLetter(r) {
			b.WriteByte('_')
		}
		b.WriteRune(r)
	}
	name := b.String()
	if name == "" || name == "." || name == ".." {
		return "paket"
	}
	return name
}

func Add(dir, name, source, version string) error {
	return AddChecksum(dir, name, source, version, "")
}

func AddChecksum(dir, name, source, version, checksum string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	if !strings.HasPrefix(source, "path:") && !strings.HasPrefix(source, "git:") && !strings.HasPrefix(source, "http:") && !strings.HasPrefix(source, "https:") {
		return errors.New("sumber dependensi harus diawali 'path:', 'git:', 'http:', atau 'https:'")
	}
	if checksum != "" && !validHex(checksum, 64) {
		return errors.New("checksum sha256 harus 64 digit hex")
	}
	manifest, err := LoadManifest(dir)
	if err != nil {
		return err
	}
	manifest.Dependensi[name] = Dependency{Name: name, Source: source, Version: version, SHA256: checksum}
	return SaveManifest(dir, manifest)
}

func validHex(value string, length int) bool {
	if len(value) != length {
		return false
	}
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') {
			return false
		}
	}
	return true
}

func Remove(dir, name string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	manifest, err := LoadManifest(dir)
	if err != nil {
		return err
	}
	if _, ok := manifest.Dependensi[name]; !ok {
		return fmt.Errorf("dependensi '%s' tidak ditemukan", name)
	}
	delete(manifest.Dependensi, name)
	if err := SaveManifest(dir, manifest); err != nil {
		return err
	}
	lock, err := LoadLock(dir)
	if err == nil {
		filtered := make([]LockEntry, 0, len(lock.Entries))
		for _, entry := range lock.Entries {
			if entry.Name != name {
				filtered = append(filtered, entry)
			}
		}
		lock.Entries = filtered
		if err := SaveLock(dir, lock); err != nil {
			return err
		}
	}
	cache := filepath.Join(dir, CacheDir, PackageDir, name)
	if err := os.RemoveAll(cache); err != nil {
		return fmt.Errorf("tidak dapat menghapus cache '%s': %w", name, err)
	}
	return nil
}

func List(dir string) ([]Dependency, error) {
	manifest, err := LoadManifest(dir)
	if err != nil {
		return nil, err
	}
	result := make([]Dependency, 0, len(manifest.Dependensi))
	for _, dependency := range manifest.Dependensi {
		result = append(result, dependency)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

type InstallOptions struct {
	AllowHTTP bool
}

func Install(dir string) (*Lock, error) {
	return InstallWithOptions(dir, InstallOptions{})
}

func InstallWithOptions(dir string, options InstallOptions) (*Lock, error) {
	manifest, err := LoadManifest(dir)
	if err != nil {
		return nil, err
	}
	installer := &installer{root: dir, entries: make(map[string]LockEntry), stack: nil, allowHTTP: options.AllowHTTP}
	names := sortedDependencyNames(manifest.Dependensi)
	for _, name := range names {
		if err := installer.install(name, manifest.Dependensi[name]); err != nil {
			return nil, err
		}
	}
	lock := &Lock{Entries: make([]LockEntry, 0, len(installer.entries))}
	for _, entry := range installer.entries {
		lock.Entries = append(lock.Entries, entry)
	}
	sort.Slice(lock.Entries, func(i, j int) bool { return lock.Entries[i].Name < lock.Entries[j].Name })
	if err := SaveLock(dir, lock); err != nil {
		return nil, err
	}
	return lock, nil
}

type installer struct {
	root      string
	entries   map[string]LockEntry
	stack     []string
	allowHTTP bool
}

func sortedDependencyNames(dependencies map[string]Dependency) []string {
	names := make([]string, 0, len(dependencies))
	for name := range dependencies {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (i *installer) install(name string, dependency Dependency) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	if existing, ok := i.entries[name]; ok {
		if existing.Source != dependency.Source || existing.Version != dependency.Version {
			return fmt.Errorf("konflik dependensi untuk '%s'", name)
		}
		return nil
	}
	for _, active := range i.stack {
		if active == name {
			chain := append(append([]string{}, i.stack...), name)
			return fmt.Errorf("siklus dependensi: %s", strings.Join(chain, " -> "))
		}
	}
	i.stack = append(i.stack, name)
	defer func() { i.stack = i.stack[:len(i.stack)-1] }()

	cache := filepath.Join(i.root, CacheDir, PackageDir, name)
	if err := os.RemoveAll(cache); err != nil {
		return fmt.Errorf("tidak dapat membersihkan cache '%s': %w", name, err)
	}
	if err := os.MkdirAll(filepath.Dir(cache), 0o755); err != nil {
		return err
	}
	kind, source := splitSource(dependency.Source)
	var revision string
	var sourceErr error
	switch kind {
	case "path":
		resolved := source
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(i.root, source)
		}
		revision, sourceErr = copyTree(resolved, cache)
		if sourceErr != nil {
			return fmt.Errorf("tidak dapat memasang dependensi path '%s': %w", name, sourceErr)
		}
	case "git":
		revision, sourceErr = cloneGit(source, dependency.Version, cache)
		if sourceErr != nil {
			return fmt.Errorf("tidak dapat memasang dependensi git '%s': %w", name, sourceErr)
		}
	case "http", "https":
		if !validHex(dependency.SHA256, 64) {
			return fmt.Errorf("dependensi URL '%s' wajib memiliki checksum sha256 64 digit hex; tambahkan dengan: idn paket tambah %s %s --sha256 <sha256> atau isi field sha256 di idn.toml", name, name, dependency.Source)
		}
		requestURL := kind + ":" + source
		if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
			requestURL = source
		}
		revision, sourceErr = installHTTP(requestURL, dependency.SHA256, cache, i.allowHTTP)
		if sourceErr != nil {
			return fmt.Errorf("tidak dapat memasang dependensi %s '%s': %w", kind, name, sourceErr)
		}
	default:
		return fmt.Errorf("jenis sumber '%s' tidak dikenal", kind)
	}

	entry := LockEntry{Name: name, Source: dependency.Source, Version: dependency.Version, Revision: revision, Path: filepath.ToSlash(filepath.Join(CacheDir, PackageDir, name))}
	if kind == "http" || kind == "https" {
		entry.Checksum = dependency.SHA256
	}
	if childManifest, manifestErr := LoadManifest(cache); manifestErr == nil {
		entry.Depends = sortedDependencyNames(childManifest.Dependensi)
		for _, childName := range entry.Depends {
			if err := i.install(childName, childManifest.Dependensi[childName]); err != nil {
				return err
			}
		}
	} else if !errors.Is(manifestErr, os.ErrNotExist) {
		return fmt.Errorf("manifest dependensi '%s' tidak valid: %w", name, manifestErr)
	}
	i.entries[name] = entry
	return nil
}

func newPackageHTTPClient(allowHTTP bool) *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("terlalu banyak pengalihan HTTP")
			}
			if request.URL.Scheme == "https" {
				return nil
			}
			if request.URL.Scheme == "http" && allowHTTP {
				return nil
			}
			return fmt.Errorf("pengalihan ke %s:// ditolak; gunakan https:// atau izinkan secara eksplisit dengan: idn paket pasang --izinkan-http", request.URL.Scheme)
		},
	}
}

func installHTTP(rawURL, expected, target string, allowHTTP bool) (string, error) {
	parsedURL, parseErr := url.Parse(rawURL)
	if parseErr != nil {
		return "", fmt.Errorf("URL tidak valid: %w", parseErr)
	}
	if parsedURL.Scheme == "http" && !allowHTTP {
		return "", errors.New("URL http:// ditolak; gunakan https:// atau izinkan secara eksplisit dengan: idn paket pasang --izinkan-http")
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return "", fmt.Errorf("skema URL tidak didukung: %s", parsedURL.Scheme)
	}
	client := newPackageHTTPClient(allowHTTP)
	response, err := client.Get(rawURL) //nolint:noctx // klien memiliki timeout
	if err != nil {
		return "", err
	}
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxArchiveSize+1))
	if err != nil {
		return "", err
	}
	if int64(len(data)) > maxArchiveSize {
		return "", fmt.Errorf("arsip terlalu besar (maksimum %d byte)", maxArchiveSize)
	}
	sum := sha256.Sum256(data)
	checksum := hex.EncodeToString(sum[:])
	if !strings.EqualFold(expected, checksum) {
		return "", fmt.Errorf("checksum tidak cocok: diharapkan %s, didapat %s; perbarui dengan: idn paket tambah <nama> <sumber> --sha256 %s", expected, checksum, checksum)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return "", err
	}
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("arsip bukan gzip yang valid: %w", err)
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	var totalExtracted int64
	fileCount := 0
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("arsip tar tidak valid: %w", err)
		}
		name := filepath.Clean(filepath.FromSlash(header.Name))
		if name == "." || strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			return "", fmt.Errorf("path arsip tidak aman: %s", header.Name)
		}
		destination, err := safeJoin(target, name)
		if err != nil {
			return "", err
		}
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(destination, 0o755); err != nil {
				return "", err
			}
		case tar.TypeReg:
			fileCount++
			if fileCount > maxExtractFiles {
				return "", fmt.Errorf("arsip memiliki terlalu banyak berkas (maksimum %d)", maxExtractFiles)
			}
			content, err := io.ReadAll(io.LimitReader(reader, maxExtractFileSize+1))
			if err != nil {
				return "", err
			}
			if int64(len(content)) > maxExtractFileSize {
				return "", fmt.Errorf("berkas dalam arsip terlalu besar (maksimum %d byte)", maxExtractFileSize)
			}
			totalExtracted += int64(len(content))
			if totalExtracted > maxExtractTotal {
				return "", fmt.Errorf("total ukuran ekstraksi arsip terlalu besar (maksimum %d byte)", maxExtractTotal)
			}
			if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
				return "", err
			}
			if err := os.WriteFile(destination, content, 0o644); err != nil { //nolint:gosec // destination divalidasi safeJoin
				return "", err
			}
		default:
			return "", fmt.Errorf("jenis entri arsip tidak didukung: %s", header.Name)
		}
	}
	return checksum, nil
}

func copyTree(source, target string) (string, error) {
	info, err := os.Stat(source)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("sumber path bukan direktori")
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return "", err
	}
	hash := sha256.New()
	err = filepath.Walk(source, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, relErr := filepath.Rel(source, path)
		if relErr != nil {
			return relErr
		}
		if relative == "." {
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("symlink tidak didukung")
		}
		if info.IsDir() {
			if relative == ".git" || strings.HasPrefix(relative, ".git"+string(filepath.Separator)) || relative == CacheDir {
				return filepath.SkipDir
			}
			targetPath, pathErr := safeJoin(target, relative)
			if pathErr != nil {
				return pathErr
			}
			return os.MkdirAll(targetPath, 0o755) //nolint:gosec // targetPath divalidasi safeJoin
		}
		if !info.Mode().IsRegular() {
			return errors.New("jenis berkas tidak didukung")
		}
		targetPath, pathErr := safeJoin(target, relative)
		if pathErr != nil {
			return pathErr
		}
		data, readErr := os.ReadFile(path) //nolint:gosec // path dari manifest pengguna
		if readErr != nil {
			return readErr
		}
		if err := os.WriteFile(targetPath, data, info.Mode().Perm()); err != nil { //nolint:gosec // targetPath divalidasi safeJoin
			return err
		}
		_, _ = io.WriteString(hash, filepath.ToSlash(relative)+"\x00")
		_, _ = hash.Write(data)
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func safeJoin(root, relative string) (string, error) {
	if filepath.IsAbs(relative) {
		return "", errors.New("path dependensi tidak boleh absolut")
	}
	cleanRoot := filepath.Clean(root)
	target := filepath.Clean(filepath.Join(cleanRoot, relative))
	if target != cleanRoot && !strings.HasPrefix(target, cleanRoot+string(filepath.Separator)) {
		return "", errors.New("path dependensi keluar dari direktori tujuan")
	}
	return target, nil
}

func cloneGit(source, version, target string) (string, error) {
	cmd := exec.Command("git", "clone", "--quiet", source, target)
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("git clone gagal: %w: %s", err, strings.TrimSpace(string(output)))
	}
	if version != "" {
		cmd = exec.Command("git", "-C", target, "checkout", "--quiet", version)
		if output, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("git checkout '%s' gagal: %w: %s", version, err, strings.TrimSpace(string(output)))
		}
	}
	cmd = exec.Command("git", "-C", target, "rev-parse", "HEAD")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git rev-parse gagal: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func ModulePaths(dir string) (map[string]string, error) {
	lock, err := LoadLock(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	modules := make(map[string]string, len(lock.Entries))
	for _, entry := range lock.Entries {
		if err := ValidateName(entry.Name); err != nil {
			return nil, fmt.Errorf("entri lock '%s' tidak valid: %w", entry.Name, err)
		}
		packageDir, joinErr := safeJoin(dir, filepath.FromSlash(entry.Path))
		if joinErr != nil {
			return nil, fmt.Errorf("path paket '%s' tidak aman: %w", entry.Name, joinErr)
		}
		entryFile, entryErr := packageEntry(packageDir, entry.Name)
		if entryErr != nil {
			return nil, fmt.Errorf("paket '%s': %w", entry.Name, entryErr)
		}
		modules[entry.Name] = entryFile
	}
	return modules, nil
}

func packageEntry(dir, name string) (string, error) {
	manifest, err := LoadManifest(dir)
	switch {
	case err == nil:
		if manifest.Utama != "" {
			candidate, joinErr := safeJoin(dir, manifest.Utama)
			if joinErr != nil {
				return "", fmt.Errorf("berkas utama '%s' tidak aman: %w", manifest.Utama, joinErr)
			}
			info, statErr := os.Stat(candidate)
			if statErr != nil {
				return "", fmt.Errorf("berkas utama '%s' tidak dapat dibaca: %w", manifest.Utama, statErr)
			}
			if info.IsDir() {
				return "", fmt.Errorf("berkas utama '%s' bukan berkas", manifest.Utama)
			}
			return candidate, nil
		}
	case !errors.Is(err, os.ErrNotExist):
		return "", err
	}
	for _, candidate := range []string{"index.idn", "main.idn", name + ".idn"} {
		path, joinErr := safeJoin(dir, candidate)
		if joinErr != nil {
			continue
		}
		info, statErr := os.Stat(path)
		if statErr == nil && !info.IsDir() {
			return path, nil
		}
	}
	return "", fmt.Errorf("tidak memiliki berkas utama (atur 'utama' pada %s atau sediakan index.idn/main.idn)", ManifestName)
}

func LoadLock(dir string) (*Lock, error) {
	data, err := os.ReadFile(filepath.Join(dir, LockName)) //nolint:gosec // path diberikan pengguna
	if err != nil {
		return nil, err
	}
	return ParseLock(data)
}

func ParseLock(data []byte) (*Lock, error) {
	lock := &Lock{}
	for number, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 6 {
			return nil, fmt.Errorf("baris %d: format lock tidak valid", number+1)
		}
		entry := LockEntry{Name: fields[0], Source: fields[1], Version: fields[2], Revision: fields[3], Path: fields[4]}
		if fields[5] != "" {
			entry.Depends = strings.Split(fields[5], ",")
		}
		if len(fields) >= 7 {
			entry.Checksum = fields[6]
		}
		lock.Entries = append(lock.Entries, entry)
	}
	return lock, nil
}

func SaveLock(dir string, lock *Lock) error {
	if lock == nil {
		return errors.New("lock tidak boleh kosong")
	}
	entries := append([]LockEntry{}, lock.Entries...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	var b strings.Builder
	b.WriteString("# idn.lock\n")
	for _, entry := range entries {
		depends := append([]string{}, entry.Depends...)
		sort.Strings(depends)
		fields := []string{entry.Name, entry.Source, entry.Version, entry.Revision, entry.Path, strings.Join(depends, ",")}
		if entry.Checksum != "" {
			fields = append(fields, entry.Checksum)
		}
		b.WriteString(strings.Join(fields, "\t"))
		b.WriteByte('\n')
	}
	return os.WriteFile(filepath.Join(dir, LockName), []byte(b.String()), 0o644) //nolint:gosec // lock proyek
}
