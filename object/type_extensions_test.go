package object

import (
	"testing"

	"github.com/IshikawaUta/IDN-Lang/ast"
)

func TestTypeExtensionsAndEnvironmentTyped(t *testing.T) {
	enum := NewEnumType("W", []string{"A", "B"})
	if enum.Type() != "enum" || enum.Inspect() != "<enum W>" || len(enum.Members) != 2 {
		t.Fatal("enum metadata")
	}
	if member, ok := enum.LookupMember("B"); !ok || member.Inspect() != "W.B" || member.Type() != "enum" {
		t.Fatal("enum member")
	}
	if _, ok := enum.LookupMember("Z"); ok {
		t.Fatal("enum member hilang")
	}
	if iface := NewInterface("Bisa"); iface.Type() != "antarmuka" || iface.Inspect() != "<antarmuka Bisa>" {
		t.Fatal("interface metadata")
	}
	iface := NewInterface("Bisa")
	iface.AddMethod(InterfaceMethod{Name: "f", Arity: 1, ParamTypes: []string{"Angka"}, ReturnType: "Teks"})
	iface.AddMethod(InterfaceMethod{Name: "f", Arity: 1})
	fn := &Fungsi{Name: "f", Params: []*ast.Identifier{{Value: "a"}}, ReturnType: "Teks"}
	fn.ParamSpecs = nil
	k := NewKelasWithMixins("K", nil, nil, map[string]*Fungsi{"f": fn})
	if !k.Implements(iface) {
		t.Fatal("K seharusnya memenuhi iface")
	}
	other := NewKelasWithMixins("O", nil, nil, map[string]*Fungsi{})
	if other.Implements(iface) || (*Kelas)(nil).Implements(iface) || k.Implements(nil) {
		t.Fatal("Implements negatif")
	}
	k.StaticMethods = map[string]*Fungsi{"s": {Name: "s", Static: true}}
	if method, ok := k.LookupStaticMethod("s"); !ok || method.Name != "s" {
		t.Fatal("static method")
	}
	k.StaticFields = map[string]Value{"v": Bulat(1)}
	k.StaticFieldTypes = map[string]string{"v": "Bulat"}
	k.StaticPrivate = map[string]bool{"v": true}
	if value, ok := k.LookupStaticField("v"); !ok || value != Bulat(1) {
		t.Fatal("static field")
	}
	if typ, ok := k.StaticFieldType("v"); !ok || typ != "Bulat" {
		t.Fatal("static field type")
	}
	if owner := k.StaticPrivateOwner("v"); owner != k {
		t.Fatal("static private owner")
	}
	if fields := k.StaticFieldNames(); len(fields) != 1 || fields[0] != "v" {
		t.Fatalf("static field names = %v", fields)
	}
	k.FieldTypes = map[string]string{"x": "Angka"}
	k.PrivateFields = map[string]bool{"x": true}
	k.InstanceFields = []string{"x", "y"}
	if typ, ok := k.FieldType("x"); !ok || typ != "Angka" {
		t.Fatal("field type")
	}
	if owner := k.PrivateFieldOwner("x"); owner != k || !k.IsPrivateField("x") {
		t.Fatal("private field owner")
	}
	inst := NewInstance(k)
	if inst.Fields["x"] != (Kosong{}) || inst.Fields["y"] != (Kosong{}) {
		t.Fatal("instance field default")
	}
	env := NewEnvironment()
	if err := env.DefineTyped("x", Bulat(1), "Bulat"); err != nil {
		t.Fatal(err)
	}
	if err := env.DefineConstTyped("c", Bulat(2), "Bulat"); err != nil {
		t.Fatal(err)
	}
	if !env.HasTypes() {
		t.Fatal("HasTypes")
	}
	if typ, ok := env.TypeOf("x"); !ok || typ != "Bulat" {
		t.Fatal("TypeOf")
	}
	if typ, ok := env.TypeOf("c"); !ok || typ != "Bulat" {
		t.Fatal("TypeOf const")
	}
	if _, ok := env.TypeOf("tidak_ada"); ok {
		t.Fatal("TypeOf tidak ada")
	}
	if err := env.DefineTyped("x", Bulat(2), "Bulat"); err == nil {
		t.Fatal("duplikat DefineTyped")
	}
	if err := env.DefineConstTyped("c", Bulat(2), "Bulat"); err == nil {
		t.Fatal("duplikat DefineConstTyped")
	}
	env.EnableSync()
	child := NewEnclosedEnvironmentWithCapacity(env, 4)
	if err := child.DefineTyped("y", Bulat(3), ""); err != nil {
		t.Fatal(err)
	}
	if err := child.DefineTyped("z", Bulat(4), "Bulat"); err != nil {
		t.Fatal(err)
	}
	if err := child.DefineConstTyped("k", Bulat(5), ""); err != nil {
		t.Fatal(err)
	}
}
