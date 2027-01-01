package stdlib

import "testing"

func TestEnumAndReflectionPrivate(t *testing.T) {
	expectResult(t, `enum W { A, B, C }
[panjang(W), W[1], tipe(W.A), ke_teks(W.C)]`, `[3, W.B, "enum", "W.C"]`)
	expectResult(t, `impor "refleksi"
kelas K {
	privat fungsi r() { kembalikan 1 }
	privat n: Angka
	fungsi init() { diri.n = 2 }
	fungsi publik() { kembalikan 3 }
}
var k = baru K()
[refleksi.metode(k), refleksi.field(k), refleksi.punya_metode(k, "r")]`, `[["init", "publik"], [], salah]`)
	expectRuntimeError(t, `impor "refleksi"
kelas K { privat fungsi r() { } }
refleksi.panggil(baru K(), "r")`, "bersifat privat")
	expectRuntimeError(t, `impor "refleksi"
kelas K { privat n: Angka }
refleksi.atur_field(baru K(), "n", 1)`, "bersifat privat")
}
