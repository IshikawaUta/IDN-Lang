package object

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/ast"
)

func TestValueTypesAndInspect(t *testing.T) {
	titik := NewKelas("Titik", nil, nil)
	p := NewPeta()
	if err := p.Set(Teks("a"), Angka(1)); err != nil {
		t.Fatal(err)
	}
	if err := p.Set(Teks("b"), NewDaftar(Angka(2))); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		value   Value
		wantTyp string
		wantStr string
	}{
		{"angka bulat", Angka(2), "angka", "2"},
		{"angka desimal", Angka(2.5), "angka", "2.5"},
		{"angka nol", Angka(0), "angka", "0"},
		{"angka negatif", Angka(-1.5), "angka", "-1.5"},
		{"teks", Teks("halo"), "teks", "halo"},
		{"benar", TRUE, "boolean", "benar"},
		{"salah", FALSE, "boolean", "salah"},
		{"kosong", Kosong{}, "kosong", "kosong"},
		{"daftar", NewDaftar(Angka(1), Teks("a"), TRUE, Kosong{}), "daftar", `[1, "a", benar, kosong]`},
		{"peta", p, "peta", `{"a": 1, "b": [2]}`},
		{"builtin bernama", &Builtin{Name: "cetak"}, "fungsi", "<fungsi cetak>"},
		{"builtin anonim", &Builtin{}, "fungsi", "<fungsi>"},
		{"fungsi bernama", &Fungsi{Name: "f"}, "fungsi", "<fungsi f>"},
		{"fungsi anonim", &Fungsi{}, "fungsi", "<fungsi>"},
		{"kelas", titik, "kelas", "<kelas Titik>"},
		{"instans", &Instans{Kelas: titik}, "instans", "<instans Titik>"},
		{"instans tanpa kelas", &Instans{}, "instans", "<instans >"},
		{"modul", NewModul("matematika", nil), "modul", "<modul matematika>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.value.Type(); got != tc.wantTyp {
				t.Fatalf("Type() = %q, want %q", got, tc.wantTyp)
			}
			if got := tc.value.Inspect(); got != tc.wantStr {
				t.Fatalf("Inspect() = %q, want %q", got, tc.wantStr)
			}
		})
	}
}

func TestNestedStringInspect(t *testing.T) {
	d := NewDaftar(Teks("a\"b\nc"))
	if got := d.Inspect(); got != `["a\"b\nc"]` {
		t.Fatalf("got %q", got)
	}
	if got := d.Elements[0].Inspect(); got != "a\"b\nc" {
		t.Fatalf("top-level teks got %q", got)
	}
}

func TestInspectCycleAndDepth(t *testing.T) {
	d := NewDaftar()
	d.Elements = append(d.Elements, d)
	if _, err := Format(d); !errors.Is(err, ErrCyclicValue) {
		t.Fatalf("got %v, want ErrCyclicValue", err)
	}
	if got := d.Inspect(); got != "<siklus>" {
		t.Fatalf("got %q, want <siklus>", got)
	}

	p := NewPeta()
	if err := p.Set(Teks("self"), p); err != nil {
		t.Fatal(err)
	}
	if _, err := Format(p); !errors.Is(err, ErrCyclicValue) {
		t.Fatalf("got %v, want ErrCyclicValue", err)
	}
	if got := p.Inspect(); got != "<siklus>" {
		t.Fatalf("got %q, want <siklus>", got)
	}

	deep := Value(NewDaftar())
	for i := 0; i < MaxInspectDepth+2; i++ {
		deep = NewDaftar(deep)
	}
	if _, err := Format(deep); !errors.Is(err, ErrInspectDepth) {
		t.Fatalf("got %v, want ErrInspectDepth", err)
	}
}

func TestTruthiness(t *testing.T) {
	cases := []struct {
		name  string
		value Value
		want  bool
	}{
		{"salah", FALSE, false},
		{"kosong", Kosong{}, false},
		{"benar", TRUE, true},
		{"angka nol", Angka(0), true},
		{"teks kosong", Teks(""), true},
		{"daftar kosong", NewDaftar(), true},
		{"peta kosong", NewPeta(), true},
		{"nil", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsTruthy(tc.value); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEquals(t *testing.T) {
	d := NewDaftar(Angka(1))
	p := NewPeta()
	cases := []struct {
		name        string
		left, right Value
		want        bool
	}{
		{"angka sama", Angka(1), Angka(1), true},
		{"angka beda", Angka(1), Angka(2), false},
		{"teks sama", Teks("a"), Teks("a"), true},
		{"boolean sama", TRUE, TRUE, true},
		{"kosong sama", Kosong{}, Kosong{}, true},
		{"tipe beda", Angka(1), Teks("1"), false},
		{"daftar referensi sama", d, d, true},
		{"daftar referensi beda", NewDaftar(Angka(1)), NewDaftar(Angka(1)), false},
		{"peta referensi beda", NewPeta(), NewPeta(), false},
		{"peta referensi sama", p, p, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Equals(tc.left, tc.right); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPetaOrderGetUpdate(t *testing.T) {
	p := NewPeta()
	for _, pair := range []struct {
		key Value
		val Value
	}{
		{Teks("a"), Angka(1)},
		{Angka(2), Teks("dua")},
		{TRUE, FALSE},
		{Teks("b"), Angka(4)},
	} {
		if err := p.Set(pair.key, pair.val); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Set(Teks("a"), Angka(99)); err != nil {
		t.Fatal(err)
	}
	if p.Len() != 4 {
		t.Fatalf("len = %d, want 4", p.Len())
	}
	keys := p.Keys()
	wantKeys := []string{"a", "2", "benar", "b"}
	for i, want := range wantKeys {
		if got := keys[i].Inspect(); got != want {
			t.Fatalf("key %d = %q, want %q", i, got, want)
		}
	}
	values := p.Values()
	if values[0].Inspect() != "99" || values[3].Inspect() != "4" {
		t.Fatalf("unexpected values: %#v", values)
	}
	entries := p.Entries()
	entries[0].Value = Angka(0)
	if v, ok, err := p.Get(Teks("a")); err != nil || !ok || v.Inspect() != "99" {
		t.Fatalf("Entries leaked mutation: %v %v %v", v, ok, err)
	}
}

func TestPetaGetHasMissingAndInvalid(t *testing.T) {
	p := NewPeta()
	if v, ok, err := p.Get(Teks("x")); err != nil || ok || v != nil {
		t.Fatalf("missing key: %v %v %v", v, ok, err)
	}
	if ok, err := p.Has(Teks("x")); err != nil || ok {
		t.Fatalf("Has missing: %v %v", ok, err)
	}
	if err := p.Set(NewDaftar(), Angka(1)); err == nil || !strings.Contains(err.Error(), "kunci peta") {
		t.Fatalf("invalid key error: %v", err)
	}
	if _, _, err := p.Get(NewDaftar()); err == nil {
		t.Fatal("expected invalid key error")
	}
}

func TestPetaZeroValueAndDefault(t *testing.T) {
	p := &Peta{}
	if p.Len() != 0 || p.Inspect() != "{}" {
		t.Fatalf("zero peta: %d %q", p.Len(), p.Inspect())
	}
	if err := p.Set(Teks("a"), Angka(1)); err != nil {
		t.Fatal(err)
	}
	if v, ok, err := p.Get(Teks("a")); err != nil || !ok || v.Inspect() != "1" {
		t.Fatalf("got %v %v %v", v, ok, err)
	}
}

func TestPetaDistinctKeyKinds(t *testing.T) {
	p := NewPeta()
	_ = p.Set(Teks("1"), Angka(1))
	_ = p.Set(Angka(1), Angka(2))
	_ = p.Set(TRUE, Angka(3))
	if p.Len() != 3 {
		t.Fatalf("len = %d, want 3", p.Len())
	}
	if v, ok, _ := p.Get(Angka(1)); !ok || v.Inspect() != "2" {
		t.Fatalf("angka key: %v %v", v, ok)
	}
	if v, ok, _ := p.Get(Teks("1")); !ok || v.Inspect() != "1" {
		t.Fatalf("teks key: %v %v", v, ok)
	}
}

func TestEnvironmentDefineGetSet(t *testing.T) {
	env := NewEnvironment()
	if _, ok := env.Get("x"); ok {
		t.Fatal("unexpected existing x")
	}
	if err := env.Define("x", Angka(1)); err != nil {
		t.Fatal(err)
	}
	if v, ok := env.Get("x"); !ok || v.Inspect() != "1" {
		t.Fatalf("get x: %v %v", v, ok)
	}
	if err := env.Define("x", Angka(2)); err == nil {
		t.Fatal("expected duplicate define error")
	}
	if err := env.Set("x", Angka(3)); err != nil {
		t.Fatal(err)
	}
	if v, _ := env.Get("x"); v.Inspect() != "3" {
		t.Fatalf("got %s", v.Inspect())
	}
	if err := env.Set("y", Angka(1)); err == nil {
		t.Fatal("expected undeclared assignment error")
	}
}

func TestEnvironmentConst(t *testing.T) {
	env := NewEnvironment()
	if err := env.DefineConst("c", Angka(1)); err != nil {
		t.Fatal(err)
	}
	if err := env.Set("c", Angka(2)); err == nil || !strings.Contains(err.Error(), "konstanta") {
		t.Fatalf("expected const error, got %v", err)
	}
	if err := env.DefineConst("c", Angka(3)); err == nil {
		t.Fatal("expected duplicate const error")
	}
	if v, _ := env.Get("c"); v.Inspect() != "1" {
		t.Fatalf("const changed: %s", v.Inspect())
	}
}

func TestEnvironmentSnapshotAndIsConst(t *testing.T) {
	env := NewEnvironment()
	if err := env.Define("x", Angka(1)); err != nil {
		t.Fatal(err)
	}
	if err := env.DefineConst("c", Angka(2)); err != nil {
		t.Fatal(err)
	}
	snapshot := env.Snapshot()
	if snapshot["x"].Inspect() != "1" || snapshot["c"].Inspect() != "2" {
		t.Fatalf("unexpected snapshot: %#v", snapshot)
	}
	snapshot["x"] = Angka(99)
	if value, _ := env.Get("x"); value.Inspect() != "1" {
		t.Fatalf("snapshot mutation leaked: %s", value.Inspect())
	}
	if env.IsConst("x") || !env.IsConst("c") || env.IsConst("tidak_ada") {
		t.Fatalf("IsConst salah")
	}
}

func TestEnvironmentShadowing(t *testing.T) {
	outer := NewEnvironment()
	_ = outer.Define("x", Angka(1))
	_ = outer.Define("y", Angka(10))
	_ = outer.DefineConst("c", Angka(100))
	inside := NewEnclosedEnvironment(outer)
	if err := inside.Define("x", Angka(2)); err != nil {
		t.Fatal(err)
	}
	if v, _ := inside.Get("x"); v.Inspect() != "2" {
		t.Fatalf("inner x = %s", v.Inspect())
	}
	if v, _ := outer.Get("x"); v.Inspect() != "1" {
		t.Fatalf("outer x = %s", v.Inspect())
	}
	if err := inside.Set("x", Angka(3)); err != nil {
		t.Fatal(err)
	}
	if v, _ := outer.Get("x"); v.Inspect() != "1" {
		t.Fatalf("outer x changed: %s", v.Inspect())
	}
	if err := inside.Set("y", Angka(20)); err != nil {
		t.Fatal(err)
	}
	if v, _ := outer.Get("y"); v.Inspect() != "20" {
		t.Fatalf("outer y = %s", v.Inspect())
	}
	if err := inside.Set("c", Angka(0)); err == nil {
		t.Fatal("expected outer const error")
	}
	if err := inside.DefineConst("c", Angka(200)); err != nil {
		t.Fatal(err)
	}
	if v, _ := inside.Get("c"); v.Inspect() != "200" {
		t.Fatalf("inner c = %s", v.Inspect())
	}
	if err := inside.Set("c", Angka(0)); err == nil {
		t.Fatal("expected inner const error")
	}
	if v, _ := outer.Get("c"); v.Inspect() != "100" {
		t.Fatalf("outer c changed: %s", v.Inspect())
	}
}

func TestEnvironmentShadowsBuiltin(t *testing.T) {
	builtins := NewEnvironment()
	_ = builtins.Define("cetak", &Builtin{Name: "cetak"})
	program := NewEnclosedEnvironment(builtins)
	if err := program.Define("cetak", Angka(5)); err != nil {
		t.Fatal(err)
	}
	if v, _ := program.Get("cetak"); v.Type() != "angka" {
		t.Fatalf("got %s", v.Type())
	}
	if v, _ := builtins.Get("cetak"); v.Type() != "fungsi" {
		t.Fatalf("builtin changed: %s", v.Type())
	}
}

func TestKelasLookupMethodAndInheritance(t *testing.T) {
	parentFn := &Fungsi{Name: "sapa", Params: []*ast.Identifier{}, Body: &ast.BlockStmt{}}
	childFn := &Fungsi{Name: "sapa", Params: []*ast.Identifier{}, Body: &ast.BlockStmt{}}
	onlyParent := &Fungsi{Name: "asal", Params: []*ast.Identifier{}, Body: &ast.BlockStmt{}}
	parent := NewKelas("Induk", nil, map[string]*Fungsi{"sapa": parentFn, "asal": onlyParent})
	child := NewKelas("Anak", parent, map[string]*Fungsi{"sapa": childFn})

	got, ok := child.LookupMethod("sapa")
	if !ok || got != childFn || got.Owner != child {
		t.Fatalf("child lookup: %#v ok=%v", got, ok)
	}
	got, ok = child.LookupMethod("asal")
	if !ok || got != onlyParent || got.Owner != parent {
		t.Fatalf("inherited lookup: %#v ok=%v", got, ok)
	}
	if _, ok := child.LookupMethod("tidak_ada"); ok {
		t.Fatal("unexpected method found")
	}
}

func TestKelasMethodNameAndOwnerDefaults(t *testing.T) {
	fn := &Fungsi{}
	kelas := NewKelas("A", nil, map[string]*Fungsi{"m": fn})
	if fn.Name != "m" || fn.Owner != kelas {
		t.Fatalf("method defaults not set: %#v", fn)
	}
	if kelas.Inspect() != "<kelas A>" || kelas.Type() != "kelas" {
		t.Fatalf("unexpected kelas: %s %s", kelas.Type(), kelas.Inspect())
	}
}

func TestKelasLookupMethodCycleSafe(t *testing.T) {
	a := &Kelas{Name: "A", Methods: map[string]*Fungsi{}}
	b := &Kelas{Name: "B", Parent: a, Methods: map[string]*Fungsi{}}
	a.Parent = b
	if _, ok := a.LookupMethod("missing"); ok {
		t.Fatal("unexpected method")
	}
}

func TestKelasMixinLookupOrderAndNames(t *testing.T) {
	parentFn := &Fungsi{Name: "warisan"}
	parent := NewKelas("Induk", nil, map[string]*Fungsi{"warisan": parentFn, "sama": {Name: "sama"}})
	mixinA := NewKelas("A", nil, map[string]*Fungsi{"sama": {Name: "sama"}, "a": {Name: "a"}})
	mixinB := NewKelas("B", nil, map[string]*Fungsi{"b": {Name: "b"}, "sama": {Name: "sama"}})
	ownFn := &Fungsi{Name: "milik"}
	child := NewKelasWithMixins("Anak", parent, []*Kelas{mixinA, mixinB}, map[string]*Fungsi{"milik": ownFn})

	got, ok := child.LookupMethod("sama")
	if !ok || got.Owner != mixinA {
		t.Fatalf("mixin order salah: %#v ok=%v", got, ok)
	}
	if got, ok := child.LookupMethod("b"); !ok || got.Owner != mixinB {
		t.Fatalf("mixin kedua tidak ditemukan: %#v ok=%v", got, ok)
	}
	if got, ok := child.LookupMethod("warisan"); !ok || got.Owner != parent {
		t.Fatalf("metode induk tidak ditemukan: %#v ok=%v", got, ok)
	}
	if got, ok := child.LookupMethod("milik"); !ok || got != ownFn {
		t.Fatalf("metode sendiri tidak ditemukan: %#v ok=%v", got, ok)
	}
	names := child.MethodNames()
	want := []string{"a", "b", "milik", "sama", "warisan"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("MethodNames() = %#v, want %#v", names, want)
	}
	if !child.HasMethod("b") || child.HasMethod("tidak_ada") {
		t.Fatalf("HasMethod salah")
	}
}

func TestKelasMixinCycleSafe(t *testing.T) {
	a := NewKelas("A", nil, nil)
	b := NewKelasWithMixins("B", nil, []*Kelas{a}, nil)
	a.Mixins = []*Kelas{b}
	if _, ok := a.LookupMethod("missing"); ok {
		t.Fatal("unexpected method in cyclic mixin")
	}
	if len(a.MethodNames()) != 0 {
		t.Fatal("unexpected method names in cyclic mixin")
	}
}

func TestInstansLookupMethodBinding(t *testing.T) {
	parentFn := &Fungsi{Name: "asal", Params: []*ast.Identifier{}, Body: &ast.BlockStmt{}}
	parent := NewKelas("Induk", nil, map[string]*Fungsi{"asal": parentFn})
	child := NewKelas("Anak", parent, nil)
	instance := NewInstance(child)
	if instance.Kelas != child || instance.Fields == nil || len(instance.Fields) != 0 {
		t.Fatalf("unexpected instance: %#v", instance)
	}
	bound, ok := instance.LookupMethod("asal")
	if !ok || bound == parentFn || bound.Self != instance || bound.Owner != parent {
		t.Fatalf("unexpected bound method: %#v", bound)
	}
	if parentFn.Self != nil {
		t.Fatal("original method mutated")
	}
	if _, ok := instance.LookupMethod("tidak_ada"); ok {
		t.Fatal("unexpected method")
	}
}

func TestFungsiBindNil(t *testing.T) {
	var fn *Fungsi
	if got := fn.Bind(&Instans{}); got != nil {
		t.Fatalf("got %#v, want nil", got)
	}
}

func TestModul(t *testing.T) {
	modul := NewModul("matematika", map[string]Value{"pi": Angka(3.14)})
	if v, ok := modul.Lookup("pi"); !ok || v.Inspect() != "3.14" {
		t.Fatalf("lookup pi: %v %v", v, ok)
	}
	if _, ok := modul.Lookup("tidak_ada"); ok {
		t.Fatal("unexpected export")
	}
	if got := NewModul("kosong", nil).Exports; got == nil || len(got) != 0 {
		t.Fatalf("nil exports not initialized: %#v", got)
	}
}

func TestInspectHelper(t *testing.T) {
	if got := Inspect(Angka(4)); got != "4" {
		t.Fatalf("got %q", got)
	}
	if got := TypeName(nil); got != "kosong" {
		t.Fatalf("got %q", got)
	}
}

func TestEnvironmentBindingsAndIndex(t *testing.T) {
	env := NewEnvironment()
	for i := 0; i < 32; i++ {
		if err := env.Define(fmt.Sprintf("v%d", i), Angka(float64(i))); err != nil {
			t.Fatal(err)
		}
	}
	if err := env.DefineConst("tetap", Teks("nilai")); err != nil {
		t.Fatal(err)
	}
	if err := env.Define("v0", Angka(99)); err == nil {
		t.Fatal("expected duplicate declaration error")
	}
	if err := env.DefineConst("v0", Angka(99)); err == nil {
		t.Fatal("expected duplicate constant error")
	}
	value, ok := env.Get("v31")
	if !ok || value != Angka(31) {
		t.Fatalf("Get v31 = %#v, %v", value, ok)
	}
	if !env.IsConst("tetap") || env.IsConst("v1") {
		t.Fatal("IsConst mismatch")
	}
	if err := env.Set("tetap", Teks("ubah")); err == nil {
		t.Fatal("expected constant assignment error")
	}
	if err := env.Set("v31", Angka(310)); err != nil {
		t.Fatal(err)
	}
	if value, _ := env.Get("v31"); value != Angka(310) {
		t.Fatalf("Set v31 = %#v", value)
	}
	if err := env.Set("tidak_ada", Angka(1)); err == nil {
		t.Fatal("expected undeclared assignment error")
	}
	if len(env.Names()) != 33 || len(env.Snapshot()) != 33 {
		t.Fatalf("unexpected number of bindings: names=%d snapshot=%d", len(env.Names()), len(env.Snapshot()))
	}
	child := NewEnclosedEnvironmentWithCapacity(env, 2)
	if err := child.Define("v0", Angka(1)); err != nil {
		t.Fatal(err)
	}
	if err := child.Define("lokal", Angka(2)); err != nil {
		t.Fatal(err)
	}
	if value, ok := child.Get("v0"); !ok || value != Angka(1) {
		t.Fatalf("shadowed Get v0 = %#v, %v", value, ok)
	}
	if value, ok := child.Get("v31"); !ok || value != Angka(310) {
		t.Fatalf("outer Get v31 = %#v, %v", value, ok)
	}
}
