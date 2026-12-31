package version

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestVersionConsistency(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(Version) {
		t.Fatalf("version.Version bukan semver: %q", Version)
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	read := func(relative string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, relative)) //nolint:gosec // file repo
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	expect := func(relative, needle string) {
		t.Helper()
		if !strings.Contains(read(relative), needle) {
			t.Errorf("%s tidak memuat %q untuk versi %s", relative, needle, Version)
		}
	}

	expect("installer/idn.iss", `#define AppVersion "`+Version+`"`)
	expect("README.md", `releases/tag/v`+Version)
	expect("README.md", `idn_`+Version+`_windows_amd64_setup.exe`)
	expect("README.md", `## Rilis v`+Version)
	expect("CHANGELOG.md", `## [`+Version+`]`)
	expect("CHANGELOG.md", `[`+Version+`]: https://github.com/IshikawaUta/IDN-Lang/releases/tag/v`+Version)
	expect("CONTRIBUTING.md", `chore(release): v`+Version)
	expect("docs/cli.md", `# Referensi CLI IDN v`+Version)
	expect("docs/cli.md", `IDN v`+Version)
	expect("docs/cli.md", `"version":"`+Version+`"`)
	expect("docs/instalasi.md", `# Instalasi IDN v`+Version)
	expect("docs/instalasi.md", `releases/tag/v`+Version)
	expect("docs/instalasi.md", `idn_`+Version+`_windows_amd64_setup.exe`)
	expect("docs/instalasi.md", `IDN v`+Version)
	expect("docs/instalasi.md", `/DAppVersion=`+Version)
}
