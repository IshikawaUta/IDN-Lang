package object

import "strconv"

type Rentang struct {
	Start int64
	End   int64
	Step  int64
}

func NewRentang(start, end, step int64) *Rentang {
	return &Rentang{Start: start, End: end, Step: step}
}

func (r *Rentang) Type() string { return "rentang" }

func (r *Rentang) Inspect() string {
	return "<rentang " + strconv.FormatInt(r.Start, 10) + ".." + strconv.FormatInt(r.End, 10) + ">"
}

func (r *Rentang) Len() int64 {
	if r.Step == 0 {
		return 0
	}
	if r.Step > 0 {
		if r.Start >= r.End {
			return 0
		}
		return (r.End-r.Start-1)/r.Step + 1
	}
	if r.Start <= r.End {
		return 0
	}
	return (r.Start-r.End-1)/(-r.Step) + 1
}

func (r *Rentang) At(index int64) (int64, bool) {
	if index < 0 || index >= r.Len() {
		return 0, false
	}
	return r.Start + index*r.Step, true
}

func (r *Rentang) Values() []Value {
	length := r.Len()
	values := make([]Value, 0, length)
	for i := int64(0); i < length; i++ {
		values = append(values, Bulat(r.Start+i*r.Step))
	}
	return values
}
