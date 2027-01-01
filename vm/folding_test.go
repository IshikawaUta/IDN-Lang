package vm

import (
	"strings"
	"testing"

	"github.com/IshikawaUta/IDN-Lang/evaluator"
	"github.com/IshikawaUta/IDN-Lang/object"
)

func TestConstantFoldingParity(t *testing.T) {
	cases := []string{
		`1 + 2 * 3`,
		`-5 + 2`,
		`"a" + "b" + "c"`,
		`1 + 2.5`,
		`var x = 1
x + 2`,
		`-2.5`,
		`2 - 1`,
		`2 * 3`,
		`2.5 + 1`,
		`1 + 2.5`,
		`"a" + "b"`,
		`!benar`,
		`1 == 1`,
		`var x = 2
var y = -x
y`,
	}
	for _, source := range cases {
		tree := evalTreeForParityWithBuiltins(t, source)
		machine := evalVM(t, "main.idn", source)
		if err, ok := tree.(*evaluator.RuntimeError); ok {
			t.Fatal(err)
		}
		if err, ok := machine.(*evaluator.RuntimeError); ok {
			t.Fatal(err)
		}
		if object.Inspect(tree) != object.Inspect(machine) {
			t.Fatalf("mismatch %q: %q vs %q", source, object.Inspect(tree), object.Inspect(machine))
		}
	}
	for _, source := range []string{
		`9223372036854775807 + 1`,
		`1 / 0`,
		`5 % 0`,
		`1 + benar`,
		`benar - benar`,
	} {
		tree := evalTreeForParityWithBuiltins(t, source)
		machine := evalVM(t, "main.idn", source)
		treeErr, _ := tree.(*evaluator.RuntimeError)
		vmErr, _ := machine.(*evaluator.RuntimeError)
		if treeErr == nil || vmErr == nil || !strings.Contains(vmErr.Message, treeErr.Message) {
			t.Fatalf("error mismatch %q: %v vs %v", source, treeErr, vmErr)
		}
	}
}
