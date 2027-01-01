package object

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestNumericHelpers(t *testing.T) {
	if value, ok := NumericFloat(Bulat(3)); !ok || value != 3 {
		t.Fatalf("NumericFloat(Bulat) = %v, %v", value, ok)
	}
	if value, ok := NumericFloat(Angka(2.5)); !ok || value != 2.5 {
		t.Fatalf("NumericFloat(Angka) = %v, %v", value, ok)
	}
	if _, ok := NumericFloat(Teks("x")); ok {
		t.Fatal("NumericFloat(Teks) should fail")
	}
	if !IsNumeric(Bulat(1)) || !IsNumeric(Angka(1)) || IsNumeric(Teks("1")) {
		t.Fatal("IsNumeric mismatch")
	}
	cases := []struct {
		left, right Value
		want        int
		ok          bool
	}{
		{Bulat(1), Bulat(2), -1, true},
		{Bulat(2), Bulat(2), 0, true},
		{Bulat(3), Bulat(2), 1, true},
		{Angka(1.5), Angka(2.5), -1, true},
		{Angka(2.5), Angka(2.5), 0, true},
		{Angka(3.5), Angka(2.5), 1, true},
		{Angka(math.NaN()), Angka(1), 0, false},
		{Bulat(1), Angka(1.5), -1, true},
		{Angka(1.5), Bulat(2), -1, true},
		{Bulat(1), Teks("1"), 0, false},
		{Angka(math.Inf(1)), Bulat(1), 0, false},
	}
	for _, tc := range cases {
		got, ok := CompareNumeric(tc.left, tc.right)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("CompareNumeric(%v,%v) = %d,%v want %d,%v", tc.left, tc.right, got, ok, tc.want, tc.ok)
		}
	}
	if sum, ok := AddInt64(2, 3); !ok || sum != 5 {
		t.Fatal("AddInt64")
	}
	if _, ok := AddInt64(math.MaxInt64, 1); ok {
		t.Fatal("AddInt64 overflow")
	}
	if _, ok := AddInt64(math.MinInt64, -1); ok {
		t.Fatal("AddInt64 underflow")
	}
	if diff, ok := SubInt64(5, 3); !ok || diff != 2 {
		t.Fatal("SubInt64")
	}
	if _, ok := SubInt64(math.MinInt64, 1); ok {
		t.Fatal("SubInt64 overflow")
	}
	if _, ok := SubInt64(math.MaxInt64, -1); ok {
		t.Fatal("SubInt64 underflow")
	}
	if product, ok := MulInt64(3, 4); !ok || product != 12 {
		t.Fatal("MulInt64")
	}
	if _, ok := MulInt64(math.MaxInt64, 2); ok {
		t.Fatal("MulInt64 overflow")
	}
	if _, ok := MulInt64(math.MinInt64, -1); ok {
		t.Fatal("MulInt64 min overflow")
	}
	if neg, ok := NegInt64(5); !ok || neg != -5 {
		t.Fatal("NegInt64")
	}
	if _, ok := NegInt64(math.MinInt64); ok {
		t.Fatal("NegInt64 overflow")
	}
}

func TestTugasDanKanal(t *testing.T) {
	task := NewTugas(func() (Value, error) { return Bulat(7), nil })
	if task.Type() != "tugas" || task.Inspect() != "<tugas>" {
		t.Fatalf("task type/inspect: %s %s", task.Type(), task.Inspect())
	}
	value, err := task.Wait(0)
	if err != nil || value.Inspect() != "7" {
		t.Fatalf("Wait = %v, %v", value, err)
	}
	again, err := task.Wait(0)
	if err != nil || again.Inspect() != "7" {
		t.Fatalf("Wait ulang = %v, %v", again, err)
	}
	slow := NewTugas(func() (Value, error) { time.Sleep(100 * time.Millisecond); return Kosong{}, nil })
	if _, err := slow.Wait(time.Millisecond); !errors.Is(err, ErrTaskTimeout) {
		t.Fatalf("timeout err = %v", err)
	}
	canceled := NewTugas(func() (Value, error) { time.Sleep(100 * time.Millisecond); return Kosong{}, nil })
	canceled.Batalkan()
	if _, err := canceled.Wait(0); !errors.Is(err, ErrTaskCanceled) {
		t.Fatalf("cancel err = %v", err)
	}
	kanal := NewKanal(1)
	if kanal.Type() != "kanal" || kanal.Inspect() != "<kanal>" {
		t.Fatalf("kanal type/inspect")
	}
	if err := kanal.Kirim(Teks("x")); err != nil {
		t.Fatal(err)
	}
	if got := kanal.Terima(); got != Teks("x") {
		t.Fatalf("Terima = %#v", got)
	}
	if err := kanal.Tutup(); err != nil {
		t.Fatal(err)
	}
	if err := kanal.Kirim(Teks("y")); err == nil {
		t.Fatal("Kirim setelah tutup seharusnya error")
	}
	if err := kanal.Tutup(); err == nil {
		t.Fatal("Tutup ganda seharusnya error")
	}
	if got := kanal.Terima(); got != (Kosong{}) {
		t.Fatalf("Terima kanal tutup = %#v", got)
	}
}
