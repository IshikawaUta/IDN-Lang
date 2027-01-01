package object

import "strings"

var builtinErrorClasses = func() map[string]*Kelas {
	base := &Kelas{Name: "Kesalahan", Methods: make(map[string]*Fungsi)}
	classes := map[string]*Kelas{"Kesalahan": base}
	names := []string{
		"KesalahanTipe",
		"KesalahanNilai",
		"KesalahanIndex",
		"KesalahanArgumen",
		"KesalahanIzin",
		"KesalahanBerkas",
		"KesalahanJaringan",
		"KesalahanTimeout",
		"KesalahanPembatalan",
	}
	for _, name := range names {
		classes[name] = &Kelas{Name: name, Parent: base, Methods: make(map[string]*Fungsi)}
	}
	return classes
}()

func BuiltinErrorClass(name string) *Kelas {
	return builtinErrorClasses[name]
}

func BuiltinErrorClassNames() []string {
	names := make([]string, 0, len(builtinErrorClasses))
	for name := range builtinErrorClasses {
		names = append(names, name)
	}
	return names
}

func IsSubclass(k, parent *Kelas) bool {
	for current := k; current != nil; current = current.Parent {
		if current == parent || (parent != nil && current.Name == parent.Name) {
			return true
		}
	}
	return false
}

func ClassifyErrorMessage(message string) string {
	lower := strings.ToLower(message)
	switch {
	case strings.Contains(lower, "timeout"):
		return "KesalahanTimeout"
	case strings.Contains(lower, "dibatalkan"):
		return "KesalahanPembatalan"
	case strings.Contains(lower, "tidak diizinkan oleh kebijakan izin"):
		return "KesalahanIzin"
	case strings.Contains(lower, "di luar batas") || (strings.Contains(lower, "kunci ") && strings.Contains(lower, "tidak ditemukan pada peta")):
		return "KesalahanIndex"
	case strings.Contains(lower, "membutuhkan") && strings.Contains(lower, "argumen") || strings.Contains(lower, "argumen bernama") || strings.Contains(lower, "parameter bernama") || strings.Contains(lower, "duplikat"):
		return "KesalahanArgumen"
	case strings.Contains(lower, "http") || strings.Contains(lower, "jaringan"):
		return "KesalahanJaringan"
	case strings.Contains(lower, "berkas") || strings.Contains(lower, "direktori"):
		return "KesalahanBerkas"
	case strings.Contains(lower, "pembagian dengan nol") || strings.Contains(lower, "modulus dengan nol") || strings.Contains(lower, "json") || strings.Contains(lower, "regex") || strings.Contains(lower, "tidak dapat mengonversi") || strings.Contains(lower, "angka acak") || strings.Contains(lower, "tidak boleh negatif") || strings.Contains(lower, "lebih besar dari 0"):
		return "KesalahanNilai"
	case strings.Contains(lower, "anotasi") || strings.Contains(lower, "operator") || strings.Contains(lower, "tipe") || strings.Contains(lower, "tidak dapat memanggil") || strings.Contains(lower, "tidak dapat mengakses") || strings.Contains(lower, "tidak dapat mengatur") || strings.Contains(lower, "indeks") || strings.Contains(lower, "kunci peta"):
		return "KesalahanTipe"
	default:
		return "Kesalahan"
	}
}

func ErrorClassMatchesName(actualName string, target *Kelas) bool {
	if target == nil {
		return false
	}
	if actualName == "" {
		actualName = "Kesalahan"
	}
	actual := BuiltinErrorClass(actualName)
	if actual == nil {
		return false
	}
	return IsSubclass(actual, target)
}
