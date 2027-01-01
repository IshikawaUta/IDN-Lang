# Profil Performa IDN

Baseline Fase 27 diambil dengan `go test ./evaluator ./vm -run '^$' -bench ... -benchmem -benchtime=300ms -count=3` pada Go 1.27.5 Linux amd64 (sebelum optimasi):

- Evaluator: Fibonacci 16–24 ms/op, 60.918 allocs/op; FunctionCall ~1,7 µs/op, 576 B/op, 7 allocs/op; Loop ~8,8 µs/op; Method ~7,8–8,4 µs/op.
- VM: VMFibonacci 16–18 ms/op, 54.376 allocs/op; VMFunctionCall ~41 µs/op (termasuk setup machine+stdlib per iterasi), 23.152 B/op, 209 allocs/op; VMLoop ~57–77 µs/op; VMMethod ~57–80 µs/op.

Optimasi Fase 27: constant folding bytecode (operasi literal bebas error), default `idn run` memakai VM, `idn build`, dan penyederhanaan alokasi lingkungan/frame. Benchmark gate CI tetap membandingkan commit dasar vs baru dengan `benchstat` minimal 5 sampel dan ambang 20%.
