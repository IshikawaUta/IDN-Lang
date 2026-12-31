package evaluator

import "testing"

func TestV2SemanticsCompatibility(t *testing.T) {
	expectValue(t, `kelas Induk { fungsi nilai() { kembalikan "induk" } }
kelas Mixin { fungsi nilai() { kembalikan "mixin" } }
kelas Anak induk Induk campur Mixin {
	fungsi init(n) { diri.n = n }
	fungsi deskripsi() { kembalikan diri.nilai() + ":" + diri.n }
}
(baru Anak("v2")).deskripsi()`, "mixin:v2")

	expectValue(t, `var fs = []
untuk x dalam [1, 2, 3] {
	fs = fs + [fungsi() { kembalikan x }]
}
[fs[0](), fs[1](), fs[2]()]`, "[1, 2, 3]")

	expectValue(t, `var p = {"b": 2, "a": 1}
p["c"] = 3
p["a"] = 0
p`, `{"b": 2, "a": 0, "c": 3}`)

	expectValue(t, `var hasil = ""
coba { var x = 1 / 0 } tangkap (e) { hasil = e }
hasil`, "pembagian dengan nol")
}
