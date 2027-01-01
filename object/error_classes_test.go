package object

import "testing"

func TestBuiltinErrorClasses(t *testing.T) {
	names := BuiltinErrorClassNames()
	if len(names) < 8 {
		t.Fatalf("kelas error = %d", len(names))
	}
	base := BuiltinErrorClass("Kesalahan")
	tipe := BuiltinErrorClass("KesalahanTipe")
	if base == nil || tipe == nil || !IsSubclass(tipe, base) || IsSubclass(base, tipe) {
		t.Fatal("hierarki kelas error salah")
	}
	if BuiltinErrorClass("TidakAda") != nil {
		t.Fatal("kelas tidak dikenal seharusnya nil")
	}
	if !IsSubclass(tipe, base) || !IsSubclass(tipe, tipe) {
		t.Fatal("IsSubclass")
	}
	cases := map[string]string{
		"akses berkas tidak diizinkan oleh kebijakan izin": "KesalahanIzin",
		"indeks daftar 3 di luar batas":                    "KesalahanIndex",
		"kunci x tidak ditemukan pada peta":                "KesalahanIndex",
		"fungsi 'f' membutuhkan 2 argumen":                 "KesalahanArgumen",
		"argumen bernama 'x' duplikat":                     "KesalahanArgumen",
		"permintaan HTTP gagal":                            "KesalahanJaringan",
		"tidak dapat membaca berkas 'x'":                   "KesalahanBerkas",
		"tidak dapat membaca direktori 'x'":                "KesalahanBerkas",
		"pembagian dengan nol":                             "KesalahanNilai",
		"pola regex tidak valid":                           "KesalahanNilai",
		"operator '+' tidak dapat digunakan":               "KesalahanTipe",
		"waktu tunggu tugas habis (timeout)":               "KesalahanTimeout",
		"tugas dibatalkan":                                 "KesalahanPembatalan",
		"pesan lain":                                       "Kesalahan",
	}
	for message, want := range cases {
		if got := ClassifyErrorMessage(message); got != want {
			t.Fatalf("ClassifyErrorMessage(%q) = %q, want %q", message, got, want)
		}
	}
	if !ErrorClassMatchesName("", base) || ErrorClassMatchesName("KesalahanTipe", base) != true {
		t.Fatal("ErrorClassMatchesName dasar")
	}
	if ErrorClassMatchesName("", tipe) || ErrorClassMatchesName("TidakAda", base) || ErrorClassMatchesName("Kesalahan", nil) {
		t.Fatal("ErrorClassMatchesName negatif")
	}
}
