# GoScope progress

## G01 · Struct Layout Explorer · 2026-12-25

Base main at c0ce1f78fafbdcda1c6da617df9f036815d5570a. Added the standard-library module github.com/babyplug/GoScope, cmd/layout, architecture-aware tests and a Thai prediction exercise in README.md.

Go 1.24.4 on linux/amd64 passed all four commands from the module root.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go run ./cmd/layout
```

Also tested linux/386 via QEMU user mode (not native). With qemu-i386 on PATH, run the following.

```sh
GOARCH=386 go test -exec qemu-i386 -count=1 ./...
GOARCH=386 go run -exec qemu-i386 ./cmd/layout
```

| Target | Original (fields + internal + tail) | Reordered | Bytes saved per million |
|---|---|---|---|
| linux/amd64 | 10 + 7 + 7 = 24 | 10 + 0 + 6 = 16 | 8,000,000 |
| linux/386 | 10 + 3 + 3 = 16 | 10 + 0 + 2 = 12 | 4,000,000 |

Both layouts matched reflect.Type.Size() on both targets. Array sizes are calculated, not allocated.

## G02 · Slice Allocation Lab · 2026-12-25

Stacked on [G01 #1](https://github.com/babyplug/GoScope/pull/1) at 4a31afc571fcae8fe1a337cd1f9d64a6d9704b73. Added cmd/slices in the same module with no external dependencies. Go 1.24.4 on linux/amd64 passed the following checks.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go run ./cmd/layout
go run ./cmd/slices -n 0
go run ./cmd/slices -n 16
go run ./cmd/slices -n 1024
go test -run '^$' -bench . -benchmem -count=5 ./...
```

The tests check ordered values with and without tracing at 0, 1, 16 and 1024, including initial and final capacities and each append. No growth factor or timing threshold is assumed. The benchmark stores each result in a package sink and skips trace recording. Each operation builds a fresh slice. Results include the trace guard and sink assignment and may vary with the toolchain, hardware and host load.

### Five runs per case

```text
PASS
ok  	github.com/babyplug/GoScope/cmd/layout	0.003s
goos: linux
goarch: amd64
pkg: github.com/babyplug/GoScope/cmd/slices
cpu: AMD EPYC 9V74 80-Core Processor
BenchmarkAppend/nil/n=0-9         	616471402	         2.053 ns/op	       0 B/op	       0 allocs/op
BenchmarkAppend/nil/n=0-9         	615508328	         1.913 ns/op	       0 B/op	       0 allocs/op
BenchmarkAppend/nil/n=0-9         	614685657	         2.283 ns/op	       0 B/op	       0 allocs/op
BenchmarkAppend/nil/n=0-9         	622705388	         2.162 ns/op	       0 B/op	       0 allocs/op
BenchmarkAppend/nil/n=0-9         	620994732	         1.947 ns/op	       0 B/op	       0 allocs/op
BenchmarkAppend/make/n=0-9        	285728238	         4.265 ns/op	       0 B/op	       0 allocs/op
BenchmarkAppend/make/n=0-9        	278447253	         4.412 ns/op	       0 B/op	       0 allocs/op
BenchmarkAppend/make/n=0-9        	246535935	         4.599 ns/op	       0 B/op	       0 allocs/op
BenchmarkAppend/make/n=0-9        	243908776	         4.895 ns/op	       0 B/op	       0 allocs/op
BenchmarkAppend/make/n=0-9        	275744296	         4.684 ns/op	       0 B/op	       0 allocs/op
BenchmarkAppend/nil/n=16-9        	 5767788	       213.7 ns/op	     248 B/op	       5 allocs/op
BenchmarkAppend/nil/n=16-9        	 7546161	       157.0 ns/op	     248 B/op	       5 allocs/op
BenchmarkAppend/nil/n=16-9        	 7382739	       158.2 ns/op	     248 B/op	       5 allocs/op
BenchmarkAppend/nil/n=16-9        	 7974193	       159.7 ns/op	     248 B/op	       5 allocs/op
BenchmarkAppend/nil/n=16-9        	 7554682	       174.1 ns/op	     248 B/op	       5 allocs/op
BenchmarkAppend/make/n=16-9       	21727515	        54.87 ns/op	     128 B/op	       1 allocs/op
BenchmarkAppend/make/n=16-9       	25891420	        55.33 ns/op	     128 B/op	       1 allocs/op
BenchmarkAppend/make/n=16-9       	23192205	        48.93 ns/op	     128 B/op	       1 allocs/op
BenchmarkAppend/make/n=16-9       	25925541	        52.42 ns/op	     128 B/op	       1 allocs/op
BenchmarkAppend/make/n=16-9       	24887007	        52.32 ns/op	     128 B/op	       1 allocs/op
BenchmarkAppend/nil/n=1024-9      	  166267	      6199 ns/op	   25208 B/op	      12 allocs/op
BenchmarkAppend/nil/n=1024-9      	  170497	      7428 ns/op	   25208 B/op	      12 allocs/op
BenchmarkAppend/nil/n=1024-9      	  213676	      6287 ns/op	   25208 B/op	      12 allocs/op
BenchmarkAppend/nil/n=1024-9      	  188796	      6381 ns/op	   25208 B/op	      12 allocs/op
BenchmarkAppend/nil/n=1024-9      	  201098	      8867 ns/op	   25208 B/op	      12 allocs/op
BenchmarkAppend/make/n=1024-9     	  535657	      2939 ns/op	    8192 B/op	       1 allocs/op
BenchmarkAppend/make/n=1024-9     	  506802	      2413 ns/op	    8192 B/op	       1 allocs/op
BenchmarkAppend/make/n=1024-9     	  493585	      2946 ns/op	    8192 B/op	       1 allocs/op
BenchmarkAppend/make/n=1024-9     	  492970	      3185 ns/op	    8192 B/op	       1 allocs/op
BenchmarkAppend/make/n=1024-9     	  512985	      2982 ns/op	    8192 B/op	       1 allocs/op
PASS
ok  	github.com/babyplug/GoScope/cmd/slices	43.966s
```

## G03 · Cancellation & Goroutine Leak Lab · 2026-12-25

Stacked on [G02 #2](https://github.com/babyplug/GoScope/pull/2) at e663ef5f08285930249aabc63762c649e04f0602. Added cmd/cancel using only the standard library. Existing lab code and go.mod are unchanged.

Go 1.24.4 linux/amd64 passed the following commands.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -race -shuffle=on -count=100 -timeout=60s ./cmd/cancel
go run ./cmd/layout
go run ./cmd/slices -n 16
go run ./cmd/cancel
```

The five focused tests cover explicit cancellation, plain send and drain, deadline expiry without a receiver, normal delivery and early subtest exit. A separate temporary copy injected t.Fatal after the failed second send probe in both modes. Both subtests failed intentionally and the parent verified each done channel was already closed upon return. The injected test is excluded from the project.

The race-enabled demo built with go build -buildvcs=false -race -o ../lab ./cmd/cancel produced identical output on 30 runs varying GOMAXPROCS from 1 to 4. VCS stamping was disabled for this standalone build because the scratch copy lacked usable Git metadata.

```text
Plain send
received=1; consumer stopped
item 2: no receiver
cancel alone cannot release a plain send; cleanup drains the stream
joined: sent=3 err=<nil>
Cancel-aware select
received=1; consumer stopped
item 2: no receiver
joined: sent=1 err=context canceled
```

The probe verifies no receiver was ready at that point. It cannot identify the scheduler state. The plain-send cleanup assumes a finite stream. The deadline case waits for the context signal and makes no assertion about scheduling latency. Completion checks apply to the producers started by this lab.
