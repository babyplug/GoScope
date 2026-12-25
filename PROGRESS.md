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

## G04 · Shared counter benchmark · 2026-12-25

Stacked on [PR #3](https://github.com/babyplug/GoScope/pull/3) at b07870c77dcaec578de0a7bf59bf3e9f29ecbe62. Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor. The harness started with GOMAXPROCS 9 (the -9 suffix). Each measured subbenchmark sets the P value in its name before resetting the timer and restores the previous setting on return.

All four packages passed normal tests, vet and three race runs. The focused race suite passed 20 shuffled repetitions. Tested zero, uneven splits, totals above the buffer size, invalid methods, negative counts and restoration of GOMAXPROCS. The CLI produced identical totals for 0, 10000 and 10003 and rejected -1. The layout, slice and cancellation demos also passed.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -race -count=20 -shuffle=on ./cmd/counter
go run ./cmd/counter -n 10003
go test -run '^$' -bench '^BenchmarkCounter$' -benchmem -benchtime=300ms -count=5 -timeout=2m ./cmd/counter
```

### Medians of five non-race trials per setting

Each op constructs a fresh counter and performs 10,000 logical increments across eight writers. Timing includes setup, goroutine creation, the ready barrier, increment calls, synchronization, joins and the final count check. Channel adds one owner and a 64-slot buffer. All writers finish before close and the owner drains and exits before timing stops. The common start gate does not guarantee simultaneous CPU execution. No CPU pinning. Each column is summarized independently.

| GOMAXPROCS / method | ns/op | inc/s | B/op | allocs/op |
|---|---:|---:|---:|---:|
| P1/mutex | 65,597 | 152,447,011 | 600 | 17 |
| P1/atomic | 35,470 | 281,928,456 | 584 | 16 |
| P1/channel | 500,237 | 19,990,505 | 744 | 18 |
| P2/mutex | 156,040 | 64,086,006 | 600 | 17 |
| P2/atomic | 51,061 | 195,845,002 | 584 | 16 |
| P2/channel | 692,582 | 14,438,719 | 744 | 18 |
| P4/mutex | 149,574 | 66,856,324 | 602 | 17 |
| P4/atomic | 61,252 | 163,259,771 | 586 | 16 |
| P4/channel | 541,206 | 18,477,236 | 746 | 18 |

The workload isolates contention on one shared number. These figures do not predict the cost of protecting multi-field invariants, processing payloads or reusing a long-running worker pool.

### Raw results

```text
goos: linux
goarch: amd64
pkg: github.com/babyplug/GoScope/cmd/counter
cpu: AMD EPYC 9V74 80-Core Processor
BenchmarkCounter/P1/mutex-9         	    5496	     65597 ns/op	 152447011 inc/s	     600 B/op	      17 allocs/op
BenchmarkCounter/P1/mutex-9         	    6175	     58517 ns/op	 170890489 inc/s	     600 B/op	      17 allocs/op
BenchmarkCounter/P1/mutex-9         	    5344	     58564 ns/op	 170753661 inc/s	     600 B/op	      17 allocs/op
BenchmarkCounter/P1/mutex-9         	    6145	     71988 ns/op	 138911386 inc/s	     600 B/op	      17 allocs/op
BenchmarkCounter/P1/mutex-9         	    4225	     77649 ns/op	 128783896 inc/s	     600 B/op	      17 allocs/op
BenchmarkCounter/P1/atomic-9        	   10000	     34334 ns/op	 291258636 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P1/atomic-9        	    9238	     34046 ns/op	 293719962 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P1/atomic-9        	    8924	     35470 ns/op	 281928456 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P1/atomic-9        	    8521	     54517 ns/op	 183429891 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P1/atomic-9        	    9175	     42499 ns/op	 235298183 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P1/channel-9       	     650	    500237 ns/op	  19990505 inc/s	     744 B/op	      18 allocs/op
BenchmarkCounter/P1/channel-9       	     715	    509825 ns/op	  19614557 inc/s	     744 B/op	      18 allocs/op
BenchmarkCounter/P1/channel-9       	     732	    618918 ns/op	  16157225 inc/s	     744 B/op	      18 allocs/op
BenchmarkCounter/P1/channel-9       	     794	    422139 ns/op	  23688888 inc/s	     744 B/op	      18 allocs/op
BenchmarkCounter/P1/channel-9       	     800	    470076 ns/op	  21273147 inc/s	     744 B/op	      18 allocs/op
BenchmarkCounter/P2/mutex-9         	    4186	    166944 ns/op	  59900333 inc/s	     607 B/op	      17 allocs/op
BenchmarkCounter/P2/mutex-9         	    2420	    174019 ns/op	  57465004 inc/s	     601 B/op	      17 allocs/op
BenchmarkCounter/P2/mutex-9         	    2962	    156040 ns/op	  64086006 inc/s	     600 B/op	      17 allocs/op
BenchmarkCounter/P2/mutex-9         	    2365	    155380 ns/op	  64358363 inc/s	     600 B/op	      17 allocs/op
BenchmarkCounter/P2/mutex-9         	    2408	    151671 ns/op	  65932157 inc/s	     600 B/op	      17 allocs/op
BenchmarkCounter/P2/atomic-9        	    7087	     49106 ns/op	 203640408 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P2/atomic-9        	    7321	     50860 ns/op	 196618307 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P2/atomic-9        	    9950	     51061 ns/op	 195845002 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P2/atomic-9        	    6577	     53968 ns/op	 185293466 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P2/atomic-9        	    7674	     54375 ns/op	 183907284 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P2/channel-9       	     620	    692582 ns/op	  14438719 inc/s	     744 B/op	      18 allocs/op
BenchmarkCounter/P2/channel-9       	     357	    841965 ns/op	  11876975 inc/s	     744 B/op	      18 allocs/op
BenchmarkCounter/P2/channel-9       	     624	    720283 ns/op	  13883437 inc/s	     744 B/op	      18 allocs/op
BenchmarkCounter/P2/channel-9       	     680	    448894 ns/op	  22276963 inc/s	     751 B/op	      18 allocs/op
BenchmarkCounter/P2/channel-9       	     840	    448433 ns/op	  22299882 inc/s	     744 B/op	      18 allocs/op
BenchmarkCounter/P4/mutex-9         	    2492	    149274 ns/op	  66990863 inc/s	     618 B/op	      17 allocs/op
BenchmarkCounter/P4/mutex-9         	    2359	    149574 ns/op	  66856324 inc/s	     601 B/op	      17 allocs/op
BenchmarkCounter/P4/mutex-9         	    2395	    148264 ns/op	  67447339 inc/s	     604 B/op	      17 allocs/op
BenchmarkCounter/P4/mutex-9         	    2514	    151886 ns/op	  65838692 inc/s	     602 B/op	      17 allocs/op
BenchmarkCounter/P4/mutex-9         	    1562	    206771 ns/op	  48362767 inc/s	     600 B/op	      17 allocs/op
BenchmarkCounter/P4/atomic-9        	    5348	     56286 ns/op	 177662850 inc/s	     588 B/op	      16 allocs/op
BenchmarkCounter/P4/atomic-9        	    4708	     69976 ns/op	 142906034 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P4/atomic-9        	    6037	     62782 ns/op	 159280314 inc/s	     584 B/op	      16 allocs/op
BenchmarkCounter/P4/atomic-9        	    6064	     61252 ns/op	 163259771 inc/s	     586 B/op	      16 allocs/op
BenchmarkCounter/P4/atomic-9        	    7434	     57718 ns/op	 173256553 inc/s	     586 B/op	      16 allocs/op
BenchmarkCounter/P4/channel-9       	     708	    510784 ns/op	  19577760 inc/s	     746 B/op	      18 allocs/op
BenchmarkCounter/P4/channel-9       	     654	    541206 ns/op	  18477236 inc/s	     753 B/op	      18 allocs/op
BenchmarkCounter/P4/channel-9       	     651	    584911 ns/op	  17096630 inc/s	     744 B/op	      18 allocs/op
BenchmarkCounter/P4/channel-9       	     804	    558462 ns/op	  17906322 inc/s	     750 B/op	      18 allocs/op
BenchmarkCounter/P4/channel-9       	     808	    501604 ns/op	  19936049 inc/s	     744 B/op	      18 allocs/op
PASS
ok  	github.com/babyplug/GoScope/cmd/counter	20.682s
```

## G05 · GC & Heap Retention Lab · 2026-12-25

Stacked on [PR #4](https://github.com/babyplug/GoScope/pull/4) at 21d997a6817c60e7de337ca2b7523fa654a95250. Go 1.24.4 linux/amd64. Each comparison starts two fresh children sequentially, each with a 30-second timeout and a single 8 MiB source. The parent waits for each child and compares all 64 bytes. Both slices have length and capacity 64. Only the subslice aliases its source.

All five packages passed go test -count=1 ./..., go vet ./... and go test -race -count=3 ./... . All five CLI demos passed. The three retention tests check aliasing by mutation, the real child process protocol, readable gzip profiles, no overwrites, file cleanup, pre-cancellation and invalid mode handling. No fixed heap delta is required.

### Five independent comparisons without profiling

Built with `go build -buildvcs=false -o ../retention ./cmd/retention` and ran the binary five times. VCS stamping was disabled for the scratch build. HeapAlloc in bytes was measured after baseline GC and again after two forced collections. All five comparisons returned equal data.

| Run | Slice before | Slice after | Slice delta | Copy before | Copy after | Copy delta |
|---|---:|---:|---:|---:|---:|---:|
| 1 | 143,616 | 8,532,224 | 8,388,608 | 138,112 | 143,424 | 5,312 |
| 2 | 143,520 | 8,532,224 | 8,388,704 | 138,272 | 143,584 | 5,312 |
| 3 | 143,200 | 8,537,152 | 8,393,952 | 143,296 | 143,360 | 64 |
| 4 | 137,888 | 8,526,496 | 8,388,608 | 138,432 | 143,760 | 5,328 |
| 5 | 137,952 | 8,531,808 | 8,393,856 | 138,272 | 143,696 | 5,424 |

Slice median delta was 8,388,704 bytes.

Copy median delta was 5,312 bytes.

### Separate profile run

Ran the same binary with -profiles and inspected both files with go tool pprof -top -unit=bytes -nodefraction=0 for each sample index. The CLI recorded slice 138,432 → 8,532,288 bytes and copy 138,272 → 143,584 bytes. HeapAlloc was read before profile writing. runtime.KeepAlive follows profile completion.

| main.create sampled attribution | inuse_space | alloc_space |
|---|---:|---:|
| Slice | 8,388,608 B | 8,388,608 B |
| Copy | No entry | 8,388,608 B |

Both variants allocated the large source. Only the subslice retained it in this profile. A missing sample does not imply zero live memory. The small copy may be unsampled. HeapAlloc includes other Go allocations and can vary with GC and runtime activity. Neither metric measures OS RSS. README.md includes a Thai prediction exercise and reproduction commands.
