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

<a id="g06"></a>

## G06 · False Sharing Lab · 2026-12-25

Stacked on [PR #5](https://github.com/babyplug/GoScope/pull/5) at 9a358c454231510a675859f39924a2ba4a4ee457. [Thai guide and CLI output](docs/G06-false-sharing.md). Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, initial GOMAXPROCS 9. The lab sets P to 1, 2 or 4 and restores it after each case.

```sh
go version
go env GOOS GOARCH
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go run ./cmd/sharing -workers 8 -n 1000000 -procs 4
go run ./cmd/sharing -workers 1 -n 0 -procs 1
go test -run '^$' -bench . -benchmem -benchtime=10x -count=5 ./cmd/sharing
```

All six packages passed tests, vet and separate race runs. Both demos passed. Tests cover totals 0, 3, 10,003 and 1,000,000, individual slot values, counter storage, invalid inputs and GOMAXPROCS restoration. No timing thresholds.

Each of the 18 cases produced five samples of ten batches each, without profiling or race instrumentation. One batch is 1,000,000 atomic increments in total. Timing includes gate release through the final join. Setup and count checks are outside the timer. Shared uses 8 B. Adjacent and padded use 8 and 128 B per worker respectively. The table summarizes the five per-batch averages and corresponding rates, rounded as printed by Go.

| GOMAXPROCS / workers / layout | ns/batch median [min, max] | inc/s median [min, max] |
|---|---:|---:|
| P1/W1/shared | 2,345,337 [2,308,990, 2,495,000] | 426,377,958 [400,801,555, 433,089,755] |
| P1/W1/adjacent | 2,548,774 [2,295,635, 2,998,721] | 392,345,527 [333,475,461, 435,609,319] |
| P1/W1/padded | 2,382,533 [2,270,145, 3,056,668] | 419,721,293 [327,153,620, 440,500,458] |
| P1/W8/shared | 2,610,238 [2,308,742, 3,022,632] | 383,106,872 [330,837,462, 433,136,220] |
| P1/W8/adjacent | 2,455,327 [2,232,694, 2,755,336] | 407,277,694 [362,932,117, 447,889,471] |
| P1/W8/padded | 2,755,884 [2,395,436, 5,526,305] | 362,859,975 [180,952,728, 417,460,555] |
| P2/W1/shared | 2,319,932 [2,238,756, 2,517,090] | 431,047,210 [397,284,102, 446,676,656] |
| P2/W1/adjacent | 2,456,760 [2,224,715, 2,586,311] | 407,040,216 [386,651,148, 449,495,839] |
| P2/W1/padded | 2,500,349 [2,315,957, 2,941,518] | 399,944,152 [339,960,558, 431,787,002] |
| P2/W8/shared | 5,793,347 [3,871,252, 6,992,670] | 172,611,797 [143,006,889, 258,314,364] |
| P2/W8/adjacent | 4,358,452 [3,706,848, 7,177,455] | 229,439,260 [139,325,153, 269,770,990] |
| P2/W8/padded | 1,226,981 [1,141,980, 1,245,374] | 815,008,479 [802,971,702, 875,672,462] |
| P4/W1/shared | 2,318,095 [2,129,812, 2,520,009] | 431,388,686 [396,823,917, 469,524,988] |
| P4/W1/adjacent | 2,636,489 [2,217,208, 2,913,378] | 379,292,338 [343,244,201, 451,017,636] |
| P4/W1/padded | 2,278,157 [2,258,229, 2,560,083] | 438,951,252 [390,612,305, 442,824,867] |
| P4/W8/shared | 8,872,936 [6,440,287, 11,463,379] | 112,702,273 [87,234,314, 155,272,574] |
| P4/W8/adjacent | 9,584,735 [7,059,586, 11,941,574] | 104,332,568 [83,741,051, 141,651,374] |
| P4/W8/padded | 975,594 [664,485, 1,381,230] | 1,025,016,974 [723,992,593, 1,504,924,640] |

With eight workers the padded layout had lower median time than adjacent at P2 and P4 but higher at P1. Single-worker ranges overlap at each P. The 128 B stride is experimental. CPU placement, alignment to cache lines and cache misses were not measured.

<a id="g07"></a>

## G07 · Go Scheduler Lab · 2026-12-25

Stacked on [PR #6](https://github.com/babyplug/GoScope/pull/6) at 7bbbee8858932de793b1c8cd843e46e42333e219. [Thai guide](docs/G07-go-scheduler.md). Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, runtime.NumCPU() 9, initial GOMAXPROCS 9. Each run restores the prior GOMAXPROCS.

```sh
go version
go env GOOS GOARCH
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -race -run '^TestCancelDuringWait$' -count=100 ./cmd/scheduler
go run ./cmd/scheduler
```

All seven packages passed tests, vet and race checks. The focused cancellation test also passed 100 times under the race detector. Each of four workers signals readiness while entering a select with a timer channel that never fires. Cancellation releases the workers and the runner joins them before returning. Tests cover 0, 3 and 19 jobs, including excess workers, malformed results and restoration after success and cancellation. No speed thresholds.

The CLI ran 18 cases × 5 trials without race instrumentation or profiling. Each trial processed IDs 0–63 exactly once and checked all 64 results against sequential checksums. Each job does 200,000 integer steps. Wait adds a 2 ms timer before those same steps. Wall time includes gate release, dispatch, timers where applicable, checksum work, peak tracking, result sends and worker join. Queue preparation, worker creation, reference computation and verification are outside timing.

P is GOMAXPROCS. Peak counts started jobs through checksum completion, including parked jobs. Each metric shows median [min, max] across five trials. Rates are 64 divided by wall seconds, rounded to whole jobs/s.

| Workload | P | Workers | Wall | Jobs/s | Peak |
|---|---:|---:|---:|---:|---:|
| cpu | 1 | 1 | 21.075487ms [18.98569ms, 26.651638ms] | 3037 [2401, 3371] | 1 [1, 1] |
| cpu | 1 | 4 | 22.831607ms [17.917916ms, 31.050376ms] | 2803 [2061, 3572] | 2 [1, 2] |
| cpu | 1 | 16 | 18.910446ms [15.626514ms, 35.510346ms] | 3384 [1802, 4096] | 2 [1, 2] |
| cpu | 2 | 1 | 16.286331ms [14.876991ms, 21.518842ms] | 3930 [2974, 4302] | 1 [1, 1] |
| cpu | 2 | 4 | 7.154386ms [7.129107ms, 7.162859ms] | 8946 [8935, 8977] | 2 [2, 2] |
| cpu | 2 | 16 | 7.133454ms [7.110705ms, 7.184116ms] | 8972 [8909, 9001] | 2 [2, 2] |
| cpu | 4 | 1 | 15.651411ms [14.453762ms, 20.442661ms] | 4089 [3131, 4428] | 1 [1, 1] |
| cpu | 4 | 4 | 3.771905ms [3.662109ms, 4.861496ms] | 16968 [13165, 17476] | 4 [4, 4] |
| cpu | 4 | 16 | 4.348105ms [3.674743ms, 5.295838ms] | 14719 [12085, 17416] | 4 [4, 4] |
| wait | 1 | 1 | 159.981065ms [157.834199ms, 167.23364ms] | 400 [383, 405] | 1 [1, 1] |
| wait | 1 | 4 | 52.650607ms [50.999657ms, 55.607497ms] | 1216 [1151, 1255] | 4 [4, 4] |
| wait | 1 | 16 | 20.130191ms [18.677491ms, 23.137156ms] | 3179 [2766, 3427] | 16 [16, 16] |
| wait | 2 | 1 | 162.691357ms [157.483996ms, 181.086991ms] | 393 [353, 406] | 1 [1, 1] |
| wait | 2 | 4 | 43.759758ms [42.565971ms, 46.190617ms] | 1463 [1386, 1504] | 4 [4, 4] |
| wait | 2 | 16 | 12.78996ms [12.365354ms, 14.972243ms] | 5004 [4275, 5176] | 16 [16, 16] |
| wait | 4 | 1 | 158.573486ms [158.124717ms, 163.757714ms] | 404 [391, 405] | 1 [1, 1] |
| wait | 4 | 4 | 43.463063ms [39.719789ms, 45.108165ms] | 1473 [1419, 1611] | 4 [4, 4] |
| wait | 4 | 16 | 13.059062ms [11.790708ms, 14.929695ms] | 4901 [4287, 5428] | 16 [16, 16] |

At P1, wait median wall fell from 159.98 to 20.13 ms with 1 versus 16 workers. CPU ranges overlapped at P1. With four workers CPU median wall fell from 22.83 ms at P1 to 3.77 ms at P4. A high peak does not establish CPU parallelism. Timers simulate waiting and do not exercise real I/O.

<a id="g08"></a>

## G08 · Worker Pool & Backpressure Lab · 2026-12-25

Stacked on [PR #7](https://github.com/babyplug/GoScope/pull/7) at e452da3fbe4621af7359cea5547a434d796def22. [Thai guide](docs/G08-backpressure.md). Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9.

```sh
go version
go env GOOS GOARCH
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -race -count=100 -run 'Test(Saturation|WaitBurst|PreCanceled)$' ./cmd/backpressure
go run ./cmd/backpressure
```

All eight packages passed tests, vet and race checks. The three focused tests passed 100 race-enabled runs. Gated tests occupy all four workers, fill each queue and cancel a sender at its blocked select before draining or canceling the accepted jobs. Checks cover per-ID execution, missing and duplicate results, pre-cancellation, mixed outcomes, nearest rank and N/A with zero successes. No timing thresholds.

The separate CLI ran five trials per case without race instrumentation. Each fresh pool has four workers and a 2 ms service timer per job. A single producer offers IDs 0–95 in order without sleeps or retries. Waiting delays later offers. Wall time covers the offer loop through queue close and worker join, excluding pool startup and verification. Throughput is completed jobs divided by wall seconds.

All 30 trials had 96 offered and zero cancellations before or after acceptance. Every accepted ID had exactly one result. Each cell below is the median [min, max] of five per-trial values.

| Policy | Capacity | Accepted | Rejected | Completed (n) | Wall (ms) | Jobs/s |
|---|---:|---:|---:|---:|---:|---:|
| wait | 0 | 96 [96, 96] | 0 [0, 0] | 96 [96, 96] | 53.196 [52.246, 59.532] | 1804.7 [1612.6, 1837.5] |
| wait | 8 | 96 [96, 96] | 0 [0, 0] | 96 [96, 96] | 53.543 [53.046, 54.244] | 1793.0 [1769.8, 1809.8] |
| wait | 64 | 96 [96, 96] | 0 [0, 0] | 96 [96, 96] | 52.781 [52.428, 55.636] | 1818.8 [1725.5, 1831.1] |
| reject | 0 | 4 [4, 4] | 92 [92, 92] | 4 [4, 4] | 2.312 [2.267, 2.356] | 1730.3 [1697.7, 1764.6] |
| reject | 8 | 12 [12, 12] | 84 [84, 84] | 12 [12, 12] | 6.713 [6.626, 6.886] | 1787.6 [1742.7, 1811.1] |
| reject | 64 | 68 [68, 68] | 28 [28, 28] | 68 [68, 68] | 38.713 [37.246, 54.228] | 1756.5 [1254.0, 1825.7] |

Only the n successful jobs per trial contribute to nearest-rank percentiles. Send ends when the producer timestamps the successful send. Queue ends when the worker starts after that timestamp is published. Even a direct handoff includes scheduling and synchronization. These values are in microseconds.

| Policy | Capacity | Send p50 (µs) | Send p95 (µs) | Queue p50 (µs) | Queue p95 (µs) |
|---|---:|---:|---:|---:|---:|
| wait | 0 | 8.382 [2.134, 11.532] | 2178.383 [2173.497, 2198.926] | 1.092 [0.541, 1.332] | 5.838 [4.567, 23.796] |
| wait | 8 | 1.753 [1.502, 1.953] | 2201.840 [2169.877, 2230.132] | 4426.309 [4377.840, 4433.614] | 4744.334 [4522.545, 5047.808] |
| wait | 64 | 0.070 [0.070, 0.100] | 2144.198 [2129.431, 2170.833] | 24216.551 [23922.871, 24377.229] | 35170.481 [34932.161, 36472.400] |
| reject | 0 | 0.151 [0.130, 0.160] | 0.471 [0.361, 0.681] | 18.568 [6.019, 37.331] | 25.178 [20.556, 99.005] |
| reject | 8 | 0.100 [0.070, 0.111] | 0.511 [0.350, 0.781] | 2310.990 [2244.369, 2349.963] | 4507.866 [4418.602, 4598.369] |
| reject | 64 | 0.070 [0.070, 0.070] | 0.200 [0.160, 0.381] | 17724.294 [17556.861, 29888.458] | 35212.140 [34811.754, 47357.447] |

Total latency starts at the individual offer and ends at successful completion. Percentiles are computed per trial before aggregation.

| Policy | Capacity | Total p50 (ms) | Total p95 (ms) |
|---|---:|---:|---:|
| wait | 0 | 2.209 [2.189, 2.240] | 4.404 [4.363, 4.719] |
| wait | 8 | 6.669 [6.622, 6.784] | 8.945 [8.817, 9.165] |
| wait | 64 | 26.350 [26.098, 26.556] | 39.377 [39.226, 40.139] |
| reject | 0 | 2.273 [2.228, 2.324] | 2.308 [2.264, 2.352] |
| reject | 8 | 4.490 [4.405, 4.528] | 6.692 [6.619, 6.874] |
| reject | 64 | 19.905 [19.726, 32.089] | 37.446 [36.971, 49.522] |

Waiting completed all 96 jobs in similar batch times across capacities while a larger buffer shifted delay into the queue. Immediate rejection at capacity zero yielded only four successes and 92 rejections. Its low p95 describes those four survivors. Admission counts can vary with scheduling. This bounded timer experiment measures neither real I/O nor sustained throughput.

<a id="g09"></a>

## G09 · SQL Connection Pool Lab · 2026-12-25

Stacked on [PR #8](https://github.com/babyplug/GoScope/pull/8) at fc2370b941d4866c3706bd4d2e4cfaa403532450. [Thai guide](docs/G09-sqlpool.md). Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9.

```sh
go version
go env GOOS GOARCH
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -race -count=100 ./cmd/sqlpool
go run ./cmd/sqlpool
```

All nine packages passed tests, vet and the three race runs. The focused package passed 100 race-enabled repetitions. With one lease held, a second acquisition reached its 20 ms deadline with zero driver executions. Cancellation after the driver signaled entry returned context.Canceled. A subsequent request succeeded on the same pool. Other tests cover concurrent slot limits, pre-cancellation and reuse after driver failure. No speed thresholds.

The 10-second-bounded CLI ran separately without race instrumentation. Each trial started 16 callers from one gate on a fresh sql.OpenDB pool with MaxIdleConns equal to MaxOpenConns. The local driver waited on a 3 ms timer per execution. All 15 trials completed 16 successful calls each, verified one simulated row affected per call and ended with InUse=0. The driver had zero open handles after each DB.Close.

Wall spans gate release through caller join, including result checks and lease return. Conn and Exec are separate per-trial means across all 16 callers. DBStats deltas subtract the pre-gate snapshot from the post-join snapshot. Cells show the median [min, max] across five trials.

| MaxOpenConns | Mean Conn (ms) | Mean Exec (ms) | Wall (ms) | ΔWaitCount | ΔWaitDuration (ms) |
|---:|---:|---:|---:|---:|---:|
| 1 | 24.024 [23.787, 24.205] | 3.196 [3.169, 3.215] | 51.247 [50.775, 51.601] | 15 [15, 15] | 384.230 [380.485, 386.738] |
| 4 | 4.788 [4.770, 4.803] | 3.193 [3.179, 3.203] | 12.801 [12.767, 12.845] | 12 [12, 12] | 76.558 [76.244, 76.784] |
| 16 | 0.012 [0.002, 0.034] | 3.206 [3.166, 3.318] | 3.252 [3.241, 3.364] | 0 [0, 0] | 0.000 [0.000, 0.000] |

Waits overlap across callers, so summed pool wait time can exceed elapsed wall time. Conn also includes acquisition overhead for callers that never queued. Execution stayed near 3.2 ms here. The simulated service models no database network, query plan, lock contention or server capacity.

<a id="g10"></a>

## G10 · HTTP Connection Reuse Lab · 2026-12-25

Stacked on [PR #9](https://github.com/babyplug/GoScope/pull/9) at 420ee17460c238278163cd570e4ff9d3e7b5fed6 after #1 merged into main. [Thai guide](docs/G10-httpconn.md). Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9.

```sh
go version
go env GOOS GOARCH
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -race -count=100 ./cmd/httpconn
go run ./cmd/httpconn
```

All ten packages passed tests, vet and three race runs. The focused package passed 100 race-enabled repetitions. Tests cover one and six requests for all modes, including Connection: close (one TCP connection per request), idle cleanup, cancellation, status, protocol, payload, EOF and read/close errors. No speed thresholds.

The CLI ran separately with a 15 s overall deadline. Each trial used a fresh loopback httptest.Server and sent 20 sequential HTTP/1.1 GET /item requests. All 300 responses returned status 200 and the exact 25-byte payload. Server ConnState counted new and closed connections. Client httptrace counted GotConn and Reused. Every trial saw all sockets close after client idle cleanup and before server shutdown.

Latency covers Client.Do through EOF, body close and validation. It excludes object construction and idle cleanup. Later is the median for requests 2–20 within each trial. Each column below shows the median [min, max] across five trials.

| Mode | Requests | TCP opened | Reused | TCP closed | First (µs) | Later (µs) |
|---|---:|---:|---:|---:|---:|---:|
| shared-client | 20 [20, 20] | 1 [1, 1] | 19 [19, 19] | 1 [1, 1] | 154.904 [133.376, 498.644] | 40.661 [17.116, 49.355] |
| new-client | 20 [20, 20] | 1 [1, 1] | 19 [19, 19] | 1 [1, 1] | 166.105 [126.181, 209.787] | 36.065 [28.073, 47.292] |
| new-transport | 20 [20, 20] | 20 [20, 20] | 0 [0, 0] | 20 [20, 20] | 188.420 [166.792, 258.501] | 139.591 [130.036, 169.961] |

Both client strategies that shared one Transport reused TCP 19 times per trial. A new Transport per request opened 20 sockets. Latency ranges for the first two strategies overlap. This sequential loopback result does not cover TLS, HTTP/2 or concurrent traffic.

<a id="g11"></a>

## G11 · Execution Trace Lab · 2026-12-25

Stacked on [PR #10](https://github.com/babyplug/GoScope/pull/10) at 5ca181a6f434bb36da5ef64afda73f8109775fb2. [Thai walkthrough](docs/G11-tracepipe.md). Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9.

```sh
go version
go env GOOS GOARCH
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -race -count=10 ./cmd/tracepipe
go run ./cmd/tracepipe
```

All 11 packages passed tests, vet and three race runs. Ten focused race repetitions passed, including decoding both traces with go tool trace, refusing existing files and removing a failed recording. Each successful run verified IDs 0–47 exactly once, their individual squares (ID + 1)² and checksum 38,024. Recording uses exclusive creation, stops the tracer, flushes buffered data and then closes the file.

### Untraced measurements

One producer, four workers, one collector and two unbuffered channels. Each job pays one 2 ms sleep in the selected stage. Wall includes pipeline setup through result channel closure and collection, excluding result verification. Five trials per case ran separately from race tests and trace capture.

| Slow stage | Five wall times (ms) | Median [min, max] (ms) |
|---|---|---|
| Worker | 26.105348, 26.084648, 26.353823, 26.043129, 26.175314 | 26.105348 [26.043129, 26.353823] |
| Collector | 103.995277, 104.270551, 104.258568, 104.077236, 104.066124 | 104.077236 [103.995277, 104.270551] |

### Trace diagnostics only

Run from the module root with new output directories. The parsed debug format below is specific to the measured toolchain.

```sh
out=$(mktemp -d)
for mode in worker collector; do
  mkdir "$out/$mode" || exit 1
  go run ./cmd/tracepipe -slow "$mode" -trace "$out/$mode/trace.out" || exit 1
  (
    cd "$out/$mode" || exit 1
    go tool trace -pprof=sync trace.out > sync.pprof &&
    go tool pprof -top sync.pprof &&
    go tool pprof -top -nodefraction=0 -focus='main.worker.func2' sync.pprof &&
    go tool trace -d=parsed trace.out > debug
  ) || exit 1
done
```

Both traces decoded successfully. Each had 48 matching begin/end pairs per region (send, work, deliver, collect), paired by goroutine and region name. The median deliver span across 48 jobs was 0.002912 ms with slow workers and 8.698368 ms with a slow collector. Region spans include scheduling and instrumentation.

| Slow stage | Trace bytes | Instrumented wall (ms) | Sync total (ms) | Producer send (ms) | Worker deliver (ms) | WaitGroup.Wait (ms) |
|---|---:|---:|---:|---:|---:|---:|
| Worker | 8,132 | 26.308 | 76.59 | 24.01 | 0.16 | 26.26 |
| Collector | 9,280 | 105.202 | 595.34 | 94.05 | 398.21 | 102.99 |

With slow workers, main.collect accumulated 26.14 ms waiting for results. With a slow collector, runtime.chansend1 accounted for 492.26 ms (82.69%) of synchronization delay. The worker output send (main.worker.func2) accounted for 398.21 ms and the producer input send for 94.05 ms. Waiting to deliver results also delays workers accepting new IDs. Concurrent goroutine waits overlap and include the closer waiting for workers. Cumulative stack entries share samples and must not be added together. Trace overhead affects scheduling, so instrumented durations are diagnostic only.

<a id="g12"></a>

## G12 · Escape Analysis Lab · 2026-12-25

Stacked on [PR #11](https://github.com/babyplug/GoScope/pull/11) at 416adbbf84a0dd948e8c370a1cbf035d38e4fd13. [Thai guide](docs/G12-escape.md). Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9, GOFLAGS unset, module language version Go 1.22.

```sh
go version
go env GOOS GOARCH GOFLAGS
go test -count=1 ./cmd/escape
go run ./cmd/escape
go build -o /dev/null -gcflags='-m=2' ./cmd/escape
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -run '^$' -bench '^BenchmarkEscape$' -benchmem -count=5 ./cmd/escape
go build -o /dev/null -gcflags='-m=2 -l' ./cmd/escape
go test -gcflags='-l' -count=1 ./cmd/escape
go run -gcflags='-l' ./cmd/escape
go test -run '^$' -bench '^BenchmarkEscape$' -benchmem -count=5 -gcflags='-l' ./cmd/escape
```

All 12 packages passed tests, vet and three race runs. The focused tests compare batches against an independent checksum calculation, check 128 distinct live pointers from two batches with the same IDs, reuse the caller's slots and verify mutation isolation. No diagnostic text, allocation count or speed threshold is asserted.

### Measurement

One op processes 64 consecutive IDs starting at 64 × iteration, constructing the same three uint64 fields and summing ID + Units × Price. Each subbenchmark keeps only its accumulated scalar checksum live via runtime.KeepAlive. Retained additionally stores pointers in a caller-owned 64-slot array reused across batches. Slot setup and final validation are outside timing. The benchmarks exclude CLI formatting and run separately from race instrumentation. Go calibrated b.N independently with its default benchmark duration.

Median [min, max] of five runs per case. Default compiler settings were measured first. The second build disables inlining only for the target package.

| Compiler | Case | ns/op | B/op | allocs/op |
|---|---|---:|---:|---:|
| default | value | 153.8 [145.6, 161.8] | 0 [0, 0] | 0 [0, 0] |
| default | immediate | 147.6 [146.7, 156.6] | 0 [0, 0] | 0 [0, 0] |
| default | retained | 1,370.0 [1,293.0, 1,443.0] | 1,536 [1,536, 1,536] | 64 [64, 64] |
| noinline | value | 213.8 [205.5, 215.7] | 0 [0, 0] | 0 [0, 0] |
| noinline | immediate | 1,541.0 [1,417.0, 1,751.0] | 1,536 [1,536, 1,536] | 64 [64, 64] |
| noinline | retained | 1,459.0 [1,411.0, 1,627.0] | 1,536 [1,536, 1,536] | 64 [64, 64] |

### Evidence by call site

Both CLI runs gave 31,178 for IDs 1–64 in all three modes and on rereading the retained records. The package tests also passed with -l. To inspect the benchmark callers themselves, we additionally compiled the tests with diagnostics only.

```sh
go test -run '^$' -gcflags='-m=2' ./cmd/escape
go test -run '^$' -gcflags='-m=2 -l' ./cmd/escape
```

- Value: record.go:26 and record_test.go:53 inline newValue by default. Neither compiler configuration incurred measured heap allocations in this case.
- Immediate: the standalone newPointer literal at record.go:16 escapes. In the default build, record.go:35 and record_test.go:60 inline newPointer and report that the literal does not escape. With -l the constructor remains separate and returns a heap pointer. The measurement changes from 0 to 64 allocations per batch.
- Retained: record.go:45 reports an escaping literal with a flow through the store at line 47. The inlined benchmark site at record_test.go:69 also reports an escape. The slots parameter at record.go:42 does not escape, which is distinct from the records referenced by its elements. Both builds measured 64 allocations × 24 bytes per batch.

Inlining also affects checksum and batch function calls. Timing differences cannot be attributed solely to heap allocation. Compiler diagnostics and optimizer decisions are version- and context-dependent.

<a id="g13"></a>

## G13 · Cache Locality Lab · 2026-12-25

Stacked on [PR #12](https://github.com/babyplug/GoScope/pull/12) at fc0c578795019502b7ccf35264d94f2ba469804a. [Thai guide](docs/G13-cache-locality.md). Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9. Sequential scans, no parallel benchmark workers.

```sh
go version
go env GOOS GOARCH GOFLAGS
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go run ./cmd/scan
go test -run '^$' -bench '^BenchmarkScan$' -benchmem -benchtime=300ms -count=5 ./cmd/scan
```

One operation traverses one layout in increasing index order. Count sums only Count. All sums Count + ID + 1 for true flags and Count + ID otherwise. The CLI returned identical checksums across all three layouts for each workload.

| Rows | Count | All |
|---:|---:|---:|
| 1,024 | 524,800 | 655,702 |
| 1,000,000 | 500,000,500,000 | 500,128,327,190 |

Dataset generation and a reference check precede timing. Each timed loop includes scan invocation and accumulation. The accumulated checksum is checked after stopping the timer. B/dataset uses element sizes on this architecture and includes struct padding but excludes slice headers and allocator overhead. B/op measures allocations during a scan. Each ns/item sample divides elapsed nanoseconds by iterations and row count.

All 13 packages passed tests, vet and three race runs. Tests cover empty input, field order, the byte rollover at 256, both benchmark sizes and independent closed-form checksums. The focused benchmark ran separately from race detection. All 60 samples reported 0 B/op and 0 allocs/op during the scan.

| Rows | Layout | Work | B/dataset | ns/item median [min, max], 5 runs | B/op | allocs/op |
|---:|---|---|---:|---:|---:|---:|
| 1,024 | poor | count | 24,576 | 0.4775 [0.3296, 0.5460] | 0 | 0 |
| 1,024 | poor | all | 24,576 | 0.9771 [0.9294, 1.2800] | 0 | 0 |
| 1,024 | well | count | 16,384 | 0.6541 [0.6172, 0.7209] | 0 | 0 |
| 1,024 | well | all | 16,384 | 0.6656 [0.6154, 0.7300] | 0 | 0 |
| 1,024 | columns | count | 10,240 | 0.6601 [0.6434, 0.7504] | 0 | 0 |
| 1,024 | columns | all | 10,240 | 1.0260 [0.9626, 1.0520] | 0 | 0 |
| 1,000,000 | poor | count | 24,000,000 | 0.8181 [0.7490, 1.1350] | 0 | 0 |
| 1,000,000 | poor | all | 24,000,000 | 1.1440 [1.0550, 1.5940] | 0 | 0 |
| 1,000,000 | well | count | 16,000,000 | 0.7208 [0.6238, 0.8067] | 0 | 0 |
| 1,000,000 | well | all | 16,000,000 | 0.6915 [0.6440, 0.9195] | 0 | 0 |
| 1,000,000 | columns | count | 10,000,000 | 0.6196 [0.6156, 0.7609] | 0 | 0 |
| 1,000,000 | columns | all | 10,000,000 | 0.8882 [0.8511, 0.9464] | 0 | 0 |

On this amd64 build the two AoS layouts use 24 and 16 bytes per row. SoA uses 10 across the three backing arrays, with an 8-byte Count stride. At one million rows, columns had the lowest Count-only median, while reordered structs had the lowest all-field median. At 1,024 rows the original struct had the lowest Count-only median. Some ranges overlap. Repeated scans reuse the same data, with no cache flush or hardware performance counters. Timings alone cannot determine cache misses or actual memory traffic.

<a id="g14"></a>

## G14 · Buffer Reuse Lab · 2026-12-25

Stacked on [PR #13](https://github.com/babyplug/GoScope/pull/13) at 6ce79331286081ed7001b204e265d0c90ca00f6f. [Thai guide](docs/G14-buffer-reuse.md). Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9.

```sh
go version
go env GOOS GOARCH GOFLAGS
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -race -run '^Test(Capacity|IndependentCopy|ParallelOwnership|Streams)$' -count=10 ./cmd/bufferpool
go run ./cmd/bufferpool
go test -run '^$' -bench '^BenchmarkBuffer$' -benchmem -benchtime=300ms -count=5 ./cmd/bufferpool
for i in 2 3 4 5; do go run ./cmd/bufferpool || exit 1; done
```

All 14 packages passed tests, vet and three race runs. Ten focused race repetitions passed. Tests cover four concurrent borrowers per policy, mutation after return, deterministic overwrite using the same buffer, empty inputs and capacities 65,535, 65,536, 65,537 and 1,048,576 with length 1. The capped policy accepts exactly 64 KiB and skips larger buffers. No test depends on Get returning a specific object.

### Timed scans of the payload stream

One operation processes 100 payloads sequentially. Small uses 100 × 1 KiB. Mixed uses 99 × 1 KiB followed by 1 × 1 MiB. Payload construction and recycler setup precede timing. Timed work includes creating or borrowing a buffer, reset, write, an independent bytes.Clone of the output, the capacity check where applicable and any Put. The benchmark keeps each output live through its operation without accumulating results. No audit counters or race instrumentation during measurement.

| Stream | Policy | ns/op median [min, max] | B/op median [min, max] | allocs/op median [min, max] |
|---|---|---:|---:|---:|
| small | fresh | 45,848 [43,279, 66,366] | 204,801 [204,801, 204,802] | 200 [200, 200] |
| small | pool-all | 25,184 [23,386, 33,343] | 102,451 [102,450, 102,452] | 100 [100, 100] |
| small | pool-capped | 27,939 [23,449, 34,123] | 102,452 [102,451, 102,453] | 100 [100, 100] |
| mixed | fresh | 940,997 [684,236, 1,249,814] | 2,299,915 [2,299,911, 2,299,924] | 200 [200, 200] |
| mixed | pool-all | 412,960 [347,762, 424,577] | 1,168,546 [1,162,834, 1,170,197] | 100 [100, 100] |
| mixed | pool-capped | 1,085,012 [925,671, 1,279,006] | 2,200,525 [2,200,478, 2,200,632] | 104 [104, 104] |

### Untimed reuse audit

Five independent CLI invocations. Each case retained all 300 caller outputs through three batches before comparing every byte. All 9,000 outputs matched. New is unset on sync.Pool, so a non-nil Get establishes reuse. Counts are events per 300 payloads, summarized as median [min, max]. Discarded counts only returns skipped for exceeding the cap.

| Stream | Policy | Created | Reused | Oversized for small | Discarded |
|---|---|---:|---:|---:|---:|
| small | fresh | 300 [300, 300] | 0 [0, 0] | 0 [0, 0] | 0 [0, 0] |
| small | pool-all | 1 [1, 1] | 299 [299, 299] | 0 [0, 0] | 0 [0, 0] |
| small | pool-capped | 1 [1, 1] | 299 [299, 299] | 0 [0, 0] | 0 [0, 0] |
| mixed | fresh | 300 [300, 300] | 0 [0, 0] | 0 [0, 0] | 0 [0, 0] |
| mixed | pool-all | 1 [1, 1] | 299 [299, 299] | 198 [198, 198] | 0 [0, 0] |
| mixed | pool-capped | 3 [3, 3] | 297 [297, 297] | 0 [0, 0] | 3 [3, 3] |

In mixed runs pool-all had the lowest median time and allocation volume. Small jobs received oversized buffers 198 times per audit. The cap prevented those handoffs at the cost of rebuilding large backing arrays. Pool contents can change across Gets or GC cycles. B/op measures allocation volume and cannot establish retained heap size. No live heap profile was taken.

<a id="g15"></a>

## G15 · GC Tuning Lab · 2026-12-25

Stacked on [PR #14](https://github.com/babyplug/GoScope/pull/14) at 0e1d8d9ba2c18286ecbd9f3fcf2ffe4755b36cce. [Thai guide](docs/G15-gc-tuning.md). Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9. Child GOMAXPROCS 4 and GOMEMLIMIT 67,108,864 B (64 MiB) held fixed. The parent validates the effective GC settings reported by runtime/metrics and runtime.GOMAXPROCS.

```sh
go version
go env GOOS GOARCH GOFLAGS
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -count=5 ./cmd/gctune
go run ./cmd/gctune
```

### Workload and measurement

Each trial pairs two fresh sequential processes with a 10 s timeout per child and 60 s overall. Starting GOGC rotates across five trials. Each child populates 128 × 64 KiB slots and performs one forced GC before the baseline snapshot. It then replaces 2,048 blocks in ring order, writing the block ID at 4 KiB intervals. This allocates 128 MiB of payload while maintaining 8 MiB of referenced block data. A change in NumForcedGC between snapshots fails the run.

Timed children measure only the replacement loop and running checksum. Startup, initialization, boundary MemStats reads and final validation are outside the timer. NumGC, TotalAlloc and PauseTotalNs are differences across those snapshots. Separate sampling children read HeapAlloc at baseline and every 16 replacements (1 MiB of payload), 129 observations each. Their timings are excluded.

All 15 packages passed tests, vet and three race runs. Five focused repetitions passed, including isolated child execution, environment overrides, cancellation, expired deadline, child failure, malformed JSON, live data corruption and acceptance of zero collections. All 30 CLI children verified 8,388,608 live payload bytes, checksum 2,368,576 and no forced collection during the interval.

### Five trial pairs per GOGC

Median [min, max] across the five trials per setting. One block is 65,536 bytes. The last column is from the separate sampling runs.

| GOGC | Blocks/s | ΔNumGC | ΔTotalAlloc (B) | ΔPauseTotalNs (ns) | Sampled max HeapAlloc (B) |
|---:|---:|---:|---:|---:|---:|
| 50 | 109,907.4 [87,170.1, 143,590.5] | 29 [26, 31] | 134,223,504 [134,218,272, 134,223,888] | 1,933,037 [1,427,216, 2,860,426] | 13,675,296 [13,277,056, 14,194,272] |
| 100 | 153,799.7 [144,281.8, 191,616.4] | 15 [14, 15] | 134,218,160 [134,217,920, 134,223,680] | 634,230 [520,164, 845,728] | 18,328,592 [18,127,280, 19,049,584] |
| 200 | 152,924.9 [14,139.5, 179,301.9] | 7 [7, 7] | 134,217,936 [134,217,728, 134,223,280] | 380,463 [251,711, 1,673,119] | 26,782,352 [26,186,944, 27,236,016] |

In these runs higher GOGC coincided with fewer collections and higher observed heap maxima. The 100 and 200 throughput ranges overlap. Trial 2 at GOGC 200 was unusually slow (14,139.5 blocks/s) and is included without assuming a cause. The maximum of 129 observations can miss intervening peaks and includes unswept objects. It measures neither exact peak memory nor RSS. GOMEMLIMIT is a soft runtime limit.

### CLI observations

```text
go1.24.4 linux/amd64 NumCPU=9 child GOMAXPROCS=4 GOMEMLIMIT=67108864 B trials=5
slots=128 blockBytes=65536 replacements=2048 sampleEvery=16
GOGC trial liveB checksum blocks/s NumGC_delta TotalAlloc_delta_B PauseTotalNs_delta samples sampledMaxHeapAlloc_B
50 1 8388608 2368576 109907.4 26 134223504 1841515 129 14194272
100 1 8388608 2368576 153799.7 15 134218016 520164 129 19049584
200 1 8388608 2368576 152924.9 7 134218016 330268 129 27236016
100 2 8388608 2368576 145451.2 15 134218160 746828 129 18127280
200 2 8388608 2368576 14139.5 7 134217728 1673119 129 26782352
50 2 8388608 2368576 87170.1 31 134223888 2860426 129 13277056
200 3 8388608 2368576 166008.1 7 134217824 380463 129 26186944
50 3 8388608 2368576 143590.5 29 134223520 1933037 129 13604848
100 3 8388608 2368576 191616.4 15 134223296 634230 129 18257424
50 4 8388608 2368576 140200.3 29 134218272 1427216 129 13675296
100 4 8388608 2368576 144281.8 14 134223680 845728 129 18388736
200 4 8388608 2368576 179301.9 7 134217936 251711 129 26253136
100 5 8388608 2368576 157463.8 15 134217920 553927 129 18328592
200 5 8388608 2368576 123020.2 7 134223280 403120 129 26978896
50 5 8388608 2368576 101050.9 31 134223328 2058925 129 13741360
```

<a id="g16"></a>

## G16 · CPU Profiling Lab · 2026-12-25

Stacked on [PR #15](https://github.com/babyplug/GoScope/pull/15) at bdc6c484aed1d523adcd39264f440eafb9ec38e0. [Thai guide](docs/G16-cpu-profiling.md). Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9.

```sh
go version
go env GOOS GOARCH GOFLAGS
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -count=5 ./cmd/cpuprof
go run ./cmd/cpuprof
go test -run '^$' -bench '^BenchmarkReport$' -benchmem -benchtime=100000x -count=5 ./cmd/cpuprof
```

All 16 packages passed tests, vet and three race runs. Five focused test repetitions passed. Both CLI variants verified 1,000 reports of 148 bytes each. Tests check exact output including the trailing LF, empty and nil item lists, empty strings, Thai text, profile readability, invalid flags, partial file cleanup and overwrite protection. No timing or symbol-rank assertions.

### Unprofiled benchmark

One operation renders a fixed six-item report into a reused bytes.Buffer and compares every byte with a literal reference. Each mode ran 100,000 requests per trial, five trials, without CPU profiling or race instrumentation. Both modes reset the buffer and execute the template. Only each parses inside the measured loop. The initial parse for once precedes the timer.

| Mode | ns/op median [min, max] | B/op median [min, max] | allocs/op median [min, max] |
|---|---:|---:|---:|
| each | 9,234 [8,927, 9,829] | 4,778 [4,778, 4,778] | 83 [83, 83] |
| once | 3,084 [2,934, 3,992] | 320 [320, 320] | 16 [16, 16] |

### Separate CPU recordings

```sh
out=$(mktemp -d)
go build -o "$out/cpuprof" ./cmd/cpuprof
for mode in each once; do
  "$out/cpuprof" -mode "$mode" -n 600000 -cpuprofile "$out/$mode.pprof" || exit 1
  go tool pprof -top "$out/cpuprof" "$out/$mode.pprof"
  go tool pprof -top -cum "$out/cpuprof" "$out/$mode.pprof"
  go tool pprof -list='main.render$' "$out/cpuprof" "$out/$mode.pprof"
  go tool pprof -raw "$out/cpuprof" "$out/$mode.pprof"
done
```

Each process verified exactly 600,000 requests and 88,800,000 bytes. Both files were written exclusively, with StopCPUProfile before flush and close. The raw profiles used a 10 ms period. Sample counts summed to 650 for each and 214 for once. The reported CPU sample totals are 6.50 s and 2.14 s respectively. These are diagnostic samples, separate from the benchmark above.

Selected rows from the actual reports (flat and cumulative CPU time). The source listing columns are flat then cumulative.

```text
each  -top
      flat  flat%   sum%        cum   cum%
     0.26s  4.00%  4.00%      1.07s 16.46%  text/template/parse.(*lexer).nextItem
     0.24s  3.69%  7.69%      0.24s  3.69%  runtime.duffcopy
     0.22s  3.38% 11.08%      0.77s 11.85%  runtime.mallocgcSmallScanNoHeader
each  -top -cum
         0     0%     0%      5.82s 89.54%  main.main
     0.01s  0.15%  0.15%      5.82s 89.54%  main.requests
         0     0%  0.15%      5.81s 89.38%  main.render
     0.01s  0.15%  0.31%      3.50s 53.85%  main.parseReport
         0     0%  0.77%      2.31s 35.54%  text/template.(*Template).Execute (inline)
each  -list main.render
         .      3.50s     41:		t, err := parseReport()
         .      2.31s     47:	return parsed.Execute(dst, data)
once  -top
      flat  flat%   sum%        cum   cum%
     0.23s 10.75% 10.75%      0.23s 10.75%  runtime.duffcopy
     0.12s  5.61% 16.36%      0.92s 42.99%  text/template.(*state).evalCommand
     0.12s  5.61% 21.96%      2.04s 95.33%  text/template.(*state).walk
once  -top -cum
         0     0%     0%      2.11s 98.60%  main.main
     0.01s  0.47%  0.47%      2.11s 98.60%  main.requests
     0.01s  0.47%  0.93%      2.10s 98.13%  main.render
         0     0%  0.93%      2.09s 97.66%  text/template.(*Template).Execute (inline)
once  -list main.render
         .          .     41:		t, err := parseReport()
      10ms      2.10s     47:	return parsed.Execute(dst, data)
```

The cumulative total of main.main includes its descendants. In each, main.render attributed 3.50 s to the parse call and 2.31 s to execution. In once, parsing happened before profiling, leaving no samples at line 41 and 2.10 s at the execute line. These stacks overlap, so their cumulative times must not be summed across callers. The sequential report workload excludes network and database costs.

## G17 · Benchmark Comparison CLI · 2026-12-25

Stacked on [G16 #16](https://github.com/babyplug/GoScope/pull/16) at b3f4587df6b3db4153c13a63799f0b848c1907ff. Added the standard-library cmd/benchdiff, two input files captured from G02 and G04, and the [Thai guide and capture commands](docs/G17-benchmark-comparison.md). This completes the approved G06–G17 backlog.

Go 1.24.4, linux/amd64, AMD EPYC 9V74 80-Core Processor. All 17 packages passed tests, vet and three race runs. The focused suite passed five normal runs and ten shuffled race runs.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -count=5 ./cmd/benchdiff
go test -race -count=10 -shuffle=on ./cmd/benchdiff
go run ./cmd/benchdiff cmd/benchdiff/testdata/before.txt cmd/benchdiff/testdata/after.txt
```

Tested the −20% time and +20% throughput fixtures, even and odd sample counts, zero baselines, package/subbenchmark/CPU suffix identity, added and removed results, unmatched units, malformed records, and missing or different environments. A +20% time regression with different CPU metadata returned success with warnings. A bad measurement returned an error with file and line.

Both captures used unchanged code, initial GOMAXPROCS 9, -benchmem -benchtime=200ms -count=5 without profiling or race instrumentation. Verified slice contents and increment totals before collecting results. G02 includes slice construction and sink assignment. G04 sets P=2 and measures setup, eight writers, synchronization and final count verification for 10,000 atomic increments per op. The CLI ran separately. Normalizing whitespace in the fixtures preserved the entire generated report. Independently checked all seven rows against the original captures.

| Case | Unit | Before median [min, max], n=5 | After median [min, max], n=5 | Change |
|---|---|---:|---:|---:|
| BenchmarkAppend/make/n=1024-9 | ns/op | 2316 [1918, 2521] | 2147 [2095, 2590] | -7.30% |
| BenchmarkAppend/make/n=1024-9 | B/op | 8192 [8192, 8192] | 8192 [8192, 8192] | 0.00% |
| BenchmarkAppend/make/n=1024-9 | allocs/op | 1 [1, 1] | 1 [1, 1] | 0.00% |
| BenchmarkCounter/P2/atomic-9 | ns/op | 51160 [49035, 54821] | 49741 [49281, 50937] | -2.77% |
| BenchmarkCounter/P2/atomic-9 | inc/s | 195466675 [182412906, 203937848] | 201043338 [196322835, 202919959] | +2.85% |
| BenchmarkCounter/P2/atomic-9 | B/op | 584 [584, 588] | 584 [584, 588] | 0.00% |
| BenchmarkCounter/P2/atomic-9 | allocs/op | 16 [16, 16] | 16 [16, 16] | 0.00% |

These differences illustrate run-to-run variation. The CLI describes samples without inferring statistical significance or applying performance thresholds.

## G18 · Cache Stampede Lab · 2026-12-26

Stacked on [G17 #17](https://github.com/babyplug/GoScope/pull/17) at 57c4c588be25dc5054b7f49dd09d2cccf945031f. [Thai walkthrough](docs/G18-cache-stampede.md). Local synthetic prices, standard library only. All 18 packages passed on AMD EPYC 9V74.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -count=50 -shuffle=on -timeout=90s ./cmd/stampede
go test -race -shuffle=on -count=20 -timeout=2m ./cmd/stampede
go run ./cmd/stampede
GOMAXPROCS=1 go run ./cmd/stampede
```

Both demos passed the gated checks. Each check joins callers and loaders, verifies returned prices and probes warm hits outside the request totals. Retry includes one extra request after the failed wave. The ten-key check completes a group while other keys are still held.

```text
check naive   calls=1000 success=1000 error=0 cancel=0
check shared  calls=1 success=1000 error=0 cancel=0
check ten     calls=10 success=1000 error=0 cancel=0
check cancel  calls=1 success=900 error=0 cancel=100
check retry   calls=2 success=1 error=1000 cancel=0
go1.24.4 linux/amd64 P=9 | timing: 5 trials, median [min,max]
naive calls=1000 [897,1000]
  success n=1000 [1000,1000] p95=7.204341ms [6.608546ms,8.994503ms] (5 trials)
  error   n=0 [0,0] p95=- (0 trials)
  cancel  n=0 [0,0] p95=- (0 trials)
shared calls=1 [1,1]
  success n=1000 [1000,1000] p95=6.276493ms [6.072705ms,6.456415ms] (5 trials)
  error   n=0 [0,0] p95=- (0 trials)
  cancel  n=0 [0,0] p95=- (0 trials)
ten calls=10 [10,10]
  success n=1000 [1000,1000] p95=6.375242ms [6.031017ms,7.565428ms] (5 trials)
  error   n=0 [0,0] p95=- (0 trials)
  cancel  n=0 [0,0] p95=- (0 trials)
cancel calls=1 [1,1]
  success n=900 [900,900] p95=5.814805ms [5.512298ms,6.35431ms] (5 trials)
  error   n=0 [0,0] p95=- (0 trials)
  cancel  n=100 [100,100] p95=1.43776ms [1.275459ms,2.183733ms] (5 trials)
retry calls=2 [2,2]
  success n=1 [1,1] p95=5.235509ms [5.222665ms,5.290071ms] (5 trials)
  error   n=1000 [1000,1000] p95=5.719141ms [5.448716ms,6.620218ms] (5 trials)
  cancel  n=0 [0,0] p95=- (0 trials)
```

Timing uses fresh caches, a 5 ms simulated load and a 1 ms deadline for the short waiters. Each p95 is nearest rank within one outcome in one trial. Only nonempty trials contribute to the p95 summary. Some late naive requests hit the cache. The retry success has only one observation per trial. These local measurements cannot predict production tail latency.

## G19 · Retry Amplification · 2026-12-26

Stacked on [G18 #19](https://github.com/babyplug/GoScope/pull/19) at 0a70fbf7f137f5dd817188348e0a3cecb483179e. [Thai guide](docs/G19-retry-amplification.md). Local standard-library simulation with three attempts including the first. Only temporary failures are retried. Counts are per request, with a fresh budget on each nested invocation.

Go 1.24.4 linux/amd64 passed tests, vet and three race runs across 19 packages. Focused tests cover all 27 recovery points, exhaustion, wrapped errors, permanent failures, cancellation and deadline stops. The compiled CLI rejected 28 as out of range.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 ./cmd/retry
go test -race -shuffle=on -count=20 ./cmd/retry
go run ./cmd/retry
go run ./cmd/retry -recover-at 3
```

Default output

```text
scenario       retry   gateway service client origin result
always-fail    every         3       9     27     27 origin unavailable
always-fail    client        1       1      3      3 origin unavailable
recover-10     every         2       4     10     10 success
recover-10     client        1       1      3      3 origin unavailable
permanent      every         1       1      1      1 invalid request
permanent      client        1       1      1      1 invalid request
cancel-2       every         1       1      2      2 context canceled
cancel-2       client        1       1      2      2 context canceled
expired        every         0       0      0      0 context deadline exceeded
expired        client        0       0      0      0 context deadline exceeded
```

With recovery on call 3 both policies succeed with 1, 1, 3 layer attempts. On call 4 only the nested policy succeeds, with 1, 2, 4 attempts. Recovery follows call index, without network I/O or elapsed-time claims.

## G20 · Deadline Budget · 2026-12-26

Stacked on [G19 #20](https://github.com/babyplug/GoScope/pull/20) at ea5b975c547db59bbb3a1881cb23a7dd118275b7. [Thai walkthrough](docs/G20-deadline-budget.md). All 20 packages passed tests, vet and three race runs. The compiled command produced identical logical output at P=9 and P=1.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=60s ./cmd/deadline
go test -race -shuffle=on -count=20 -timeout=60s ./cmd/deadline
go run ./cmd/deadline
go run ./cmd/deadline -timing
```

The logical clock advances in 10 ms units. Normal work takes 90/80/30 ms. Slow stock takes 250 ms. Explicit cancellation occurs at 120 ms. Ties favor the deadline. Late counts include only units started after the caller returned and completed successfully. The detached baseline waits for that return signal before continuing. The harness joins every worker.

```text
Logical clock | API 300ms | one unit 10ms | remaining / stage budget / completed / late
normal independent caller=ok worker=ok late=0
  stock   300ms / 300ms /  9 /  0  ok
  price   210ms / 300ms /  8 /  0  ok
  combine 130ms / 300ms /  3 /  0  ok
normal parent      caller=ok worker=ok late=0
  stock   300ms / 300ms /  9 /  0  ok
  price   210ms / 210ms /  8 /  0  ok
  combine 130ms / 130ms /  3 /  0  ok
normal capped      caller=ok worker=ok late=0
  stock   300ms / 150ms /  9 /  0  ok
  price   210ms / 100ms /  8 /  0  ok
  combine 130ms /  50ms /  3 /  0  ok
slow independent caller=context deadline exceeded worker=ok late=6
  stock   300ms / 300ms / 25 /  0  ok
  price    50ms / 300ms /  8 /  3  ok
  combine    0s / 300ms /  3 /  3  ok
slow parent      caller=context deadline exceeded worker=context deadline exceeded late=0
  stock   300ms / 300ms / 25 /  0  ok
  price    50ms /  50ms /  4 /  0  context deadline exceeded
slow capped      caller=context deadline exceeded worker=context deadline exceeded late=0
  stock   300ms / 150ms / 14 /  0  context deadline exceeded
cancel independent caller=context canceled worker=ok late=8
  stock   300ms / 300ms /  9 /  0  ok
  price   210ms / 300ms /  8 /  5  ok
  combine 130ms / 300ms /  3 /  3  ok
cancel parent      caller=context canceled worker=context canceled late=0
  stock   300ms / 300ms /  9 /  0  ok
  price   210ms / 210ms /  2 /  0  context canceled
cancel capped      caller=context canceled worker=context canceled late=0
  stock   300ms / 150ms /  9 /  0  ok
  price   210ms / 100ms /  2 /  0  context canceled
```

Separate local timer run on AMD EPYC 9V74 80-Core Processor. Caller and joined durations share the same start. Capped stages use 150/100/50 ms limits. Timer scheduling can shift both durations and unit counts. These measurements are descriptive and have no speed thresholds.

```text
go1.24.4 linux/amd64 P=9 slow stock, 5 trials, median [min,max]
independent caller=300.76ms [300.25ms,301.043ms] joined=370.035ms [368.022ms,371.05ms] late=6 [6,6] outcomes=map[context deadline exceeded:5]
parent      caller=300.527ms [300.111ms,301.198ms] joined=300.528ms [300.112ms,301.198ms] late=0 [0,0] outcomes=map[context deadline exceeded:5]
capped      caller=150.722ms [150.364ms,151.134ms] joined=150.722ms [150.365ms,151.135ms] late=0 [0,0] outcomes=map[context deadline exceeded:5]
```

## G21 · Fan-out Tail Latency · 2026-12-26

Stacked on [G20 #21](https://github.com/babyplug/GoScope/pull/21) at b4aa130d7dc351c5d645d898c511f147baa1fc04. [Thai walkthrough](docs/G21-fanout-tail-latency.md). Go 1.24.4 linux/amd64 passed tests, vet and three race runs for all 21 packages.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -run 'Test(MaxBeforeRank|Ranks|Invalid|Seed)$' -shuffle=on -count=100 ./cmd/fanout
go test -race -shuffle=on -count=5 ./cmd/fanout
go run ./cmd/fanout
go run ./cmd/fanout -seed 101
```

The model starts all calls together and waits for every successful response. Request latency is the row maximum. Each trial uses the same endpoint prefixes at all widths. Alignment preserves every endpoint's latency multiset while matching its slow rows to endpoint 1. Each endpoint is summarized separately. Nearest ranks are computed within each trial before taking medians and ranges across seeds 21–25.

```text
MODELED ms | 5 trials | first seed 21 (+1/trial) | median [min,max]
Each trial: 10000 requests, 10000 observations per endpoint, slow >= 100 ms
Each endpoint in both modes: p50=20 p99=149 slow=200/10000
mode           N   calls request p50     request p99      slow requests
independent    1   10000 20 [20,20]      149 [149,149]    200 [200,200]
independent    5   50000 27 [27,27]      189 [189,189]    962 [958,972]
independent   20  200000 29 [29,29]      197 [197,197]    3312 [3270,3340]
independent   50  500000 131 [130,131]   198 [198,198]    6353 [6330,6379]
correlated     1   10000 20 [20,20]      149 [149,149]    200 [200,200]
correlated     5   50000 27 [27,27]      186 [186,187]    200 [200,200]
correlated    20  200000 29 [29,29]      196 [196,196]    200 [200,200]
correlated    50  500000 29 [29,29]      198 [198,198]    200 [200,200]
```

At width 50 the median slow counts were 6,353 and 200 despite matching request p99. With seeds 101–105 they were 6,367 and 200. These are modeled values with fixed marginal distributions. No wall-clock waits, goroutines, external services or performance thresholds are involved.

## G22 · Hedged Reads · 2026-12-26

Stacked on [G21 #22](https://github.com/babyplug/GoScope/pull/22) at 0bb387424d4747caeb7e5cbcc21190b8f7a52787. [Thai walkthrough](docs/G22-hedged-reads.md). All 22 packages passed tests, vet and three race runs. Channel gates control the order of replies and cancellation independently of the measured trials. The coordinator returns one result, cancels in-flight work and joins its replicas.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=30s ./cmd/hedge
go test -race -shuffle=on -count=20 -timeout=60s ./cmd/hedge
go run -race ./cmd/hedge
go build -o ../hedge ./cmd/hedge
../hedge
```

Uninstrumented CLI on AMD EPYC 9V74 80-Core Processor. Each policy replays the same 1,000 precomputed replica pairs per seed, alternating policy order. Local timers simulate 2–4 ms reads, a 10% slow branch at 20–29 ms and independently sampled 2% errors. Latency starts at worker pickup and includes cleanup. Nearest ranks are calculated per trial, both for all outcomes and for the same request IDs succeeding under both policies.

```text
go1.24.4 linux/amd64 P=9 workers=32 delay=8ms | measured wall time | seeds 22..26 | median [min,max]
primary only
  all n=1000 [1000,1000] p50=3.543ms [3.495ms,3.601ms] p99=28.77ms [28.528ms,29.198ms]
  paired success n=981 [975,984] p50=3.542ms [3.49ms,3.6ms] p99=29.031ms [28.722ms,29.299ms]
  extra=0 [0,0] delayed=0 [0,0] fallback=0 [0,0]
  requests total=1000 [1000,1000] success=981 [975,984] error=19 [16,25] cancel=0 [0,0]
  calls total=1000 [1000,1000] success=981 [975,984] error=19 [16,25] cancel=0 [0,0]
hedged
  all n=1000 [1000,1000] p50=3.599ms [3.521ms,3.61ms] p99=22.016ms [16.456ms,23.971ms]
  paired success n=981 [975,984] p50=3.581ms [3.513ms,3.596ms] p99=21.214ms [16.456ms,23.325ms]
  extra=111 [105,130] delayed=95 [87,109] fallback=16 [15,21]
  requests total=1000 [1000,1000] success=1000 [1000,1000] error=0 [0,0] cancel=0 [0,0]
  calls total=1111 [1105,1130] success=1000 [1000,1001] error=18 [18,23] cancel=93 [85,108]
```

Extra calls include both delayed hedges and immediate fallback on early failure. Canceled attempts are distinct from canceled requests. Each metric is summarized independently. This synthetic read-only workload assumes interchangeable replicas and cooperative cancellation. No live services or speed assertions.

## G23 · Coordinated Omission · 2026-12-26

Stacked on [G22 #23](https://github.com/babyplug/GoScope/pull/23) at 3bfde7f77cf00473e5e76b602c6e37816b2c97f7. [Thai walkthrough](docs/G23-coordinated-omission.md). Go 1.24.4 linux/amd64 passed tests, vet and three race runs across 23 packages.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 ./cmd/omission
go test -race -shuffle=on -count=20 ./cmd/omission
go run ./cmd/omission
go run ./cmd/omission -trace
go run ./cmd/omission -capacity 16
```

Deterministic logical milliseconds. Both callers share the same offer IDs and single FIFO server. The synchronous caller may send late within a slot and skips expired slots. Open-loop admission caps outstanding work including service. Completions free capacity before simultaneous arrivals. All admitted work drains. Nearest ranks exclude unsent IDs and missed rates use all offers.

```text
MODELED ms | interval=10 service=5 pause=[2000,2500) open capacity=64
closed offered=1000 submitted=951 completed=951 missed=49 (4.90%) sent_late=1
  due->done   n=951 p50=5 p95=5 p99=5 max=505
  sent->done  n=951 p50=5 p95=5 p99=5 max=505
  sent->start n=951 p50=0 p95=0 p99=0 max=500
  start->done n=951 p50=5 p95=5 p99=5 max=5
open offered=1000 submitted=1000 completed=1000 missed=0 (0.00%) sent_late=0
  due->done   n=1000 p50=5 p95=255 p99=455 max=505
  sent->done  n=1000 p50=5 p95=255 p99=455 max=505
  sent->start n=1000 p50=0 p95=250 p99=450 max=500
  start->done n=1000 p50=5 p95=5 p99=5 max=5
```

Checked all 1,000 IDs per mode at capacities 64 and 16. Closed misses IDs 201–249 and sends ID 250 at 2,505 ms, five milliseconds late. Open at capacity 16 misses 35 offers (3.50%) with 965 completions and scheduled p50/p95/p99 of 5/5/460 ms. The CLI rejects zero capacity. No wall-clock trials or external I/O are used for the simulation.

## G24 · HTTP Phase Timing · 2026-12-26

Stacked on [G23 #24](https://github.com/babyplug/GoScope/pull/24) at 47fa98cf0ec8f556f7a608baabced4c2db5334e0. [Thai walkthrough](docs/G24-http-phase-timing.md). All 24 packages passed tests, vet and three race runs. The focused suite checks event prefixes at gates, cancellation, response validation and body closure without speed assertions.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=60s ./cmd/httpphase
go test -race -shuffle=on -count=20 -timeout=60s ./cmd/httpphase
go run -race ./cmd/httpphase
go build -o ../httpphase ./cmd/httpphase
../httpphase
```

Uninstrumented build on AMD EPYC 9V74 80-Core Processor with httptrace enabled. Each trial warms one connection on a fresh plaintext httptest server. The handler waits for the write hook before responding. One gate per delayed case holds the warm response, delays headers, or delays the body after flushed headers reach the client. All 20 measured reads reused the connection and validated status, protocol and payload.

```text
go1.24.4 linux/amd64 P=9 | loopback HTTP/1.1 MaxConnsPerHost=1 | delay=25ms trials=5 | median [min,max]
baseline reused=5/5 status=200 body=verified
  GetConn->GotConn     2µs [1µs,8µs]
  WroteRequest->first  79µs [50µs,277µs]
  first->EOF           9µs [8µs,28µs]
  Do return->EOF       4µs [3µs,13µs]
  GetConn->EOF         108µs [64µs,317µs]
connection reused=5/5 status=200 body=verified
  GetConn->GotConn     25.331ms [25.266ms,25.452ms]
  WroteRequest->first  247µs [90µs,317µs]
  first->EOF           39µs [14µs,90µs]
  Do return->EOF       19µs [5µs,79µs]
  GetConn->EOF         25.649ms [25.449ms,25.826ms]
header reused=5/5 status=200 body=verified
  GetConn->GotConn     3µs [2µs,3µs]
  WroteRequest->first  25.383ms [25.363ms,25.498ms]
  first->EOF           37µs [36µs,576µs]
  Do return->EOF       14µs [12µs,31µs]
  GetConn->EOF         25.442ms [25.424ms,25.948ms]
body reused=5/5 status=200 body=verified
  GetConn->GotConn     2µs [2µs,3µs]
  WroteRequest->first  88µs [29µs,145µs]
  first->EOF           25.424ms [25.367ms,25.523ms]
  Do return->EOF       25.408ms [25.351ms,25.494ms]
  GetConn->EOF         25.504ms [25.461ms,25.646ms]
```

The first response byte can precede header completion. First-to-EOF includes Do-return-to-EOF. Intervals overlap and independently summarized medians do not add up to total latency. EOF is recorded after ReadAll and before Close. Loopback IP excludes DNS and TLS. These local timings include scheduling and tracing overhead.

## G25 · Slow Reader · 2026-12-26

Stacked on [G24 #25](https://github.com/babyplug/GoScope/pull/25) at 619e3f0fcce256d1cbbdaeaa129aa11bc2558811. [Thai walkthrough](docs/G25-slow-reader.md). All 25 packages passed tests, vet and three race runs. The focused suite covers a partial net.Pipe write interrupted by an expired deadline, cancellation after a flushed prefix, short writes, flush errors and exact fast-reader payloads.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/slowreader
go test -race -shuffle=on -count=20 -timeout=90s ./cmd/slowreader
go run -race ./cmd/slowreader
go build -o ../slowreader ./cmd/slowreader
../slowreader
```

AMD EPYC 9V74 80-Core Processor, normal build. Each trial uses one fresh local TCP connection, keep-alive disabled and a single absolute write deadline. Fast readers check the full 1 MiB body through EOF. Slow readers validate the first 20 KiB and close early. Handler duration covers socket setup through the final write or flush outcome.

```text
go1.24.4 linux/amd64 P=9 | HTTP/1.1 loopback payload=1048576 requested SO_SNDBUF=16384 flush per chunk
slow reader: 20 x 1024 B, wait 5ms before each | 5 trials median [min,max]
slow=false chunk=1024 deadline=2s outcomes=map[complete/complete:5]
  accepted=1048576 [1048576,1048576] read=1048576 [1048576,1048576] handler=6.94ms [4.134ms,7.569ms]
  active after Body.Close=0 [0,0] after join=0 [0,0]
slow=true chunk=1024 deadline=1s outcomes=map[flush/disconnected:5]
  accepted=140288 [133120,140288] read=20480 [20480,20480] handler=109.172ms [105.281ms,111.568ms]
  active after Body.Close=1 [1,1] after join=0 [0,0]
slow=true chunk=1024 deadline=40ms outcomes=map[flush/timeout:5]
  accepted=88064 [71680,136192] read=20480 [20480,20480] handler=40.49ms [40.086ms,40.979ms]
  active after Body.Close=0 [0,0] after join=0 [0,0]
slow=false chunk=32768 deadline=2s outcomes=map[complete/complete:5]
  accepted=1048576 [1048576,1048576] read=1048576 [1048576,1048576] handler=4.319ms [1.661ms,7.925ms]
  active after Body.Close=0 [0,0] after join=0 [0,0]
slow=true chunk=32768 deadline=1s outcomes=map[write/disconnected:5]
  accepted=151040 [151040,183808] read=20480 [20480,20480] handler=106.478ms [105.409ms,107.349ms]
  active after Body.Close=1 [1,1] after join=0 [0,0]
slow=true chunk=32768 deadline=40ms outcomes=map[write/timeout:5]
  accepted=98304 [98304,183808] read=20480 [20480,20480] handler=40.911ms [40.671ms,41.125ms]
  active after Body.Close=0 [0,0] after join=0 [0,0]
```

Accepted bytes sum the counts from ResponseWriter.Write including partial writes. Flush does not confirm application delivery. A handler still active immediately after Body.Close may be reacting to the disconnect. All 30 trials reached zero active handlers after server shutdown. TCP buffering, scheduling and disconnect errors vary by host.

## G26 · Circuit Breaker · 2026-12-26

Stacked on [G25 #26](https://github.com/babyplug/GoScope/pull/26) at a8576db9b9c49d555a2fde8468874d9c83c3cb4e. [Thai walkthrough](docs/G26-circuit-breaker.md). Go 1.24.4 linux/amd64 passed tests, vet and three race runs across 26 packages.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=60s ./cmd/breaker
go test -race -shuffle=on -count=20 -timeout=60s ./cmd/breaker
go run ./cmd/breaker
go run -race ./cmd/breaker
go run ./cmd/breaker -probes 4
```

Local logical clock and gated callbacks. The CLI passed all quotas 1 through 32 and rejected zero. Each burst holds admitted probes until every caller has either entered upstream or been rejected. The default trace matched the race-enabled build.

```text
logical time | threshold=3 cooldown=5s quota=2 success target=2
    0s ok                     closed    epoch=0 failures=0 successes=0 active=0
    0s unavailable            closed    epoch=0 failures=1 successes=0 active=0
    0s unavailable            closed    epoch=0 failures=2 successes=0 active=0
    0s unavailable            open      epoch=1 failures=0 successes=0 active=0
4.999s rejected               open      epoch=1 failures=0 successes=0 active=0
    5s probe started          half-open epoch=2 failures=0 successes=0 active=1
    5s probe failed           open      epoch=3 failures=0 successes=0 active=0
    5s rejected               open      epoch=3 failures=0 successes=0 active=0
   10s burst held             half-open epoch=4 failures=0 successes=0 active=2
   10s burst completed        closed    epoch=5 failures=0 successes=0 active=0
burst offered=4 admitted=2 rejected=2
   10s ok                     closed    epoch=5 failures=0 successes=0 active=0
upstream=8 rejected=4
```

The lab counts consecutive closed-state failures in completion order. The probe limit doubles as the number of current-epoch successes required to close. A current probe failure resets the cooldown. Caller cancellation matching the returned error is neutral. Stale completions release physical probe capacity without changing the new epoch's score. Focused tests include repeated 64-caller bursts, exact cooldown boundaries, late successes and failures, cancellation and panic cleanup. No external calls or timing benchmarks.

## G27 · Micro-batching · 2026-12-26

Stacked on [G26 #27](https://github.com/babyplug/GoScope/pull/27) at debecfb7d92bcbb78132783786f7913498f9fbe1. [Thai walkthrough](docs/G27-micro-batching.md). All 27 packages passed tests, vet and three race runs. Fake time and channel gates cover full batches, first-item expiry, stale timers, overload, cancellation on both sides of dispatch, reordered and missing results, duplicate IDs, failures and shutdown racing 128 submitters.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=45s ./cmd/batch
go test -race -shuffle=on -count=20 -timeout=60s ./cmd/batch
go test -race -shuffle=on -count=100 -cpu=1,4,9 -run 'TestCloseRace|TestBoundaryAndStaleTimer|TestBoundAndCancel' -timeout=60s ./cmd/batch
go run -race ./cmd/batch
go build -o ../batch ./cmd/batch
../batch
```

AMD EPYC 9V74 80-Core Processor, normal build. The same 64 requests across four repeating SKUs arrive singly or in groups of 32. The local lookup reverses the response order. Wait is admission to dispatch per request. Service is measured once per lookup and excludes worker scheduling before the call. Nearest ranks within each trial precede the five-trial summary.

```text
go1.24.4 linux/amd64 P=9 | 64 offers, size=32 slots=2 wait=6ms service timer=1ms | 5 trials median [min,max]
burst=1 gap=10ms batches=64 [64,64] mean size=1 [1,1]
  wait per request p50=6.202ms [6.201ms,6.217ms] p95=7.145ms [6.377ms,9.196ms] max=9.101ms [7.269ms,15.95ms]
  service per batch p50=1.107ms [1.104ms,1.111ms]
burst=32 gap=10ms batches=2 [2,2] mean size=32 [32,32]
  wait per request p50=12µs [3µs,316µs] p95=147µs [53µs,1.245ms] max=153µs [63µs,1.262ms]
  service per batch p50=1.114ms [1.103ms,1.136ms]
```

Timer callbacks can run later than the target. These are local observations without latency assertions. A partial batch reserves one of two slots. Saturation rejects new work. Closing stops admission, dispatches pending items and joins callbacks and workers. The synthetic lookup honors its one-second context timeout.

## G28 · Lock Contention Profiles · 2026-12-27

Based on integrated main at da0ce985335b46d689b47c001e4434ce6085b6f5 after #28 merged. The G01–G27 source tree matched 3e0dcec0226f587d33e9962dfa7ed58888975681. See [Thai lab and capture commands](docs/G28-lock-contention.md).

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=45s ./cmd/contention
go test -race -shuffle=on -count=30 -cpu=1,4,9 -timeout=90s ./cmd/contention
export GOMAXPROCS=4
out=$(mktemp -d)
go build -trimpath -buildvcs=false -o "$out/contention" ./cmd/contention
"$out/contention"
go test ./cmd/contention -run '^$' -bench '^BenchmarkBatch$' -benchmem -benchtime=3x -count=1 -timeout=45s
```

All 28 packages passed. Each trial checks the full 4 MiB of output, count and center-pixel sum against serial execution. Static stripes and a shared start gate keep the worker count and lock acquisitions fixed. Input arrays are copied by value. Indexed writes and integer accumulation under the mutex are independent of completion order. Tests cover the filter response, uneven workloads, concurrent input reuse and independent result storage.

Unprofiled alternating order, five runs per variant. Separate fixed-iteration benchmark below.

```text
go1.24.4 linux/amd64 GOMAXPROCS=4 workers=16 rows=32768
inside median=65.900731ms range=[65.519679ms,69.883586ms] trials=5
outside median=19.974613ms range=[17.471996ms,22.946204ms] trials=5
matched serial output count=32768 sum=4257588 (center pixels)
goos: linux
goarch: amd64
pkg: github.com/babyplug/GoScope/cmd/contention
cpu: INTEL(R) XEON(R) PLATINUM 8573C
BenchmarkBatch/inside-4         	       3	  72947596 ns/op	  57.50 MB/s	 4204128 B/op	      66 allocs/op
BenchmarkBatch/outside-4        	       3	  25012473 ns/op	 167.69 MB/s	 4201242 B/op	      37 allocs/op
PASS
ok  	github.com/babyplug/GoScope/cmd/contention	0.464s
```

Four independent processes, one batch each, mutex fraction 1 or block rate 1. Selected flat delay from `go tool pprof -top -sample_index=delay -nodefraction=0` in milliseconds.

| Variant | Mutex Unlock | Block Lock | Block WaitGroup.Wait | Block chanrecv1 |
|---|---:|---:|---:|---:|
| inside | 1053.02 | 755.52 | 69.19 | 0.61 |
| outside | 78.81 | 143.52 | 29.98 | 2.51 |

Mutex attributes cumulative waiter delay to the releasing stack. Block records the waiting stack. Concurrent waits overlap and instrumentation affects scheduling. These observations are machine-specific. The delivery ZIP includes the four profiles and top reports separately from the source tree.

Archive check: compare extracted GoScope files against the staged tree including PROGRESS.md, rerun all package tests and the CLI, and read all four profiles with pprof against the rebuilt binary.

## G29 · Read-mostly Config · 2026-12-27

Stacked on [G28 #29](https://github.com/babyplug/GoScope/pull/29) at efeb5e9d6fe884c2b753feb4195b5c608f0bb730. The parent tree matched c48bc343d30f2dd078abb7f87270dfd305f30e9c. See the [Thai guide](docs/G29-read-mostly-config.md).

One writer publishes increasing, complete policies. Each request copies one snapshot under RLock or through one atomic.Pointer load. The four tier limits are an array of values. Tests reject mixed versions, check both copy boundaries and hold eight readers across a forced swap. Stress checks all fields, monotonic reads and final state.

All 29 packages passed tests, vet and three race runs. The race build also completed the full matrix. Timings below use the ordinary build.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=60s ./cmd/readconfig
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/readconfig
export GOMAXPROCS=4
go run -race ./cmd/readconfig
go run ./cmd/readconfig
go test ./cmd/readconfig -run '^$' -bench '^BenchmarkConfig$' -benchmem -benchtime=500000x -count=5 -timeout=60s
```

Intel Xeon Platinum 8573C. Alternating order, same 8,192 reads per round and either 8 or 256 writes triggered after reader zero's first quarter. Scheduling determines overlap. Read and write costs are per-trial means over timed loops including validation for reads and policy construction for writes. Wall throughput includes coordination. Process allocation deltas use all operations as denominator.

```text
go1.24.4 linux/amd64 GOMAXPROCS=4 rounds=64 trials=5 median [min,max]
readers=1 reads=524288 writes=512
  rwmutex read-ns=28.673 [26.300,30.070] write-ns=618.205 [588.531,924.246] Mops/s=31.963 [30.593,35.263] B/op=0.000 [0.000,0.000] allocs/1k=0.000 [0.000,0.000]
  atomic read-ns=10.615 [10.115,11.350] write-ns=228.336 [128.842,360.818] Mops/s=83.559 [78.536,85.423] B/op=0.047 [0.047,0.047] allocs/1k=0.976 [0.976,0.976]
readers=8 reads=524288 writes=512
  rwmutex read-ns=207.421 [174.135,208.074] write-ns=3383.244 [2894.635,4007.568] Mops/s=17.169 [16.265,19.662] B/op=0.000 [0.000,0.000] allocs/1k=0.000 [0.000,0.000]
  atomic read-ns=12.311 [11.863,17.454] write-ns=371.953 [242.016,532.658] Mops/s=106.850 [64.122,123.650] B/op=0.047 [0.047,0.057] allocs/1k=0.976 [0.976,0.985]
readers=1 reads=524288 writes=16384
  rwmutex read-ns=37.801 [28.139,38.400] write-ns=489.483 [67.341,534.881] Mops/s=25.630 [25.352,34.771] B/op=0.000 [0.000,0.000] allocs/1k=0.000 [0.000,0.000]
  atomic read-ns=9.445 [9.088,10.370] write-ns=65.323 [58.717,104.618] Mops/s=82.971 [62.976,84.215] B/op=1.455 [1.455,1.455] allocs/1k=30.303 [30.303,30.320]
readers=8 reads=524288 writes=16384
  rwmutex read-ns=280.426 [215.857,289.663] write-ns=918.376 [856.959,988.372] Mops/s=12.825 [11.964,13.713] B/op=0.000 [0.000,0.000] allocs/1k=0.000 [0.000,0.002]
  atomic read-ns=16.334 [14.918,17.069] write-ns=126.094 [111.547,147.474] Mops/s=94.237 [90.612,95.331] B/op=1.455 [1.455,1.455] allocs/1k=30.303 [30.303,30.303]
```

Isolated serial benchmarks, five samples per method, 500,000 operations per sample. Allocation readings were identical across all five samples. Snapshot reads omit the mixed workload's validation loop.

| Method | Median ns/op [min, max] | B/op | allocs/op |
|---|---:|---:|---:|
| rwmutex/read | 20.2 [20.11, 20.62] | 0 | 0 |
| rwmutex/write | 42.33 [39.86, 45.37] | 0 | 0 |
| atomic/read | 2.777 [2.764, 2.932] | 0 | 0 |
| atomic/write | 42.9 [41.37, 45.05] | 48 | 1 |

## G30 · Sharded Map · 2026-12-27

Stacked on [G29 #30](https://github.com/babyplug/GoScope/pull/30) at e433effb433bc06d51086a5f7c500f819b7ea751. Parent tree 1eb5f5243a2d33cefa589d6a423c249805b2f09e. See the [Thai guide](docs/G30-sharded-map.md).

One mutex per map, including the one-map baseline. Each trial starts with 4,096 zeroed counters and the same aggregate capacity hint. Each seed-30 trace contains 196,608 increments and 65,536 reads. Uniform ends at 48 per key. Hot ends at 147,468 on key zero and 12 elsewhere. Every run checks operation totals and each final value after joining all workers. Read order may vary. Routing counts are computed from the trace outside the timed loop.

All 30 packages passed tests, vet and three race runs. Focused tests check invalid counts, exact loads, uneven splits, ordered reads and 16 concurrent writers on one key. The race-enabled demo also completed all cases.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=10 -timeout=60s ./cmd/shardmap
go test -race -shuffle=on -count=20 -cpu=1,4,9 -run 'TestHotKey|TestReadsAndRemainder' -timeout=90s ./cmd/shardmap
export GOMAXPROCS=4
go run -race ./cmd/shardmap
go run ./cmd/shardmap
go test ./cmd/shardmap -run '^$' -bench '^BenchmarkReplay$' -benchmem -benchtime=3x -count=1 -timeout=60s
```

Intel Xeon Platinum 8573C, normal build. Rotating order, five trials per case. Setup and replay allocation deltas are process-wide totals per trial. Timing includes worker coordination and excludes setup, routing statistics and final validation. A benchmark op below is a full eight-worker replay.

```text
go1.24.4 linux/amd64 GOMAXPROCS=4 keys=4096 trials=5 median [min,max]
uniform operations=262144
workers=1 shards=1 peak=262144 (100.0000%) Mops/s=39.603 [38.283,41.418] setup-B=147840 [147840,147840] replay-B=296 [296,936] replay-allocs=5 [5,8]
workers=1 shards=4 peak=65536 (25.0000%) Mops/s=40.688 [36.585,41.588] setup-B=148032 [148032,148032] replay-B=296 [296,744] replay-allocs=5 [5,6]
workers=1 shards=16 peak=16384 (6.2500%) Mops/s=38.077 [34.872,40.157] setup-B=153216 [153216,153216] replay-B=296 [296,296] replay-allocs=5 [5,5]
workers=1 shards=64 peak=4096 (1.5625%) Mops/s=41.527 [32.491,42.909] setup-B=154240 [154240,154240] replay-B=296 [296,296] replay-allocs=5 [5,5]
workers=8 shards=1 peak=262144 (100.0000%) Mops/s=6.823 [6.189,7.246] setup-B=147840 [147840,147840] replay-B=1648 [1360,5424] replay-allocs=13 [12,27]
workers=8 shards=4 peak=65536 (25.0000%) Mops/s=6.481 [5.781,6.868] setup-B=148032 [148032,148032] replay-B=3856 [2352,8048] replay-allocs=18 [15,21]
workers=8 shards=16 peak=16384 (6.2500%) Mops/s=12.901 [12.128,13.996] setup-B=153216 [153216,153216] replay-B=3984 [1648,4624] replay-allocs=21 [15,24]
workers=8 shards=64 peak=4096 (1.5625%) Mops/s=19.48 [18.068,20.166] setup-B=154240 [154240,154240] replay-B=2896 [1904,3984] replay-allocs=16 [14,21]
hot operations=262144
workers=1 shards=1 peak=262144 (100.0000%) Mops/s=39.916 [36.958,42.676] setup-B=147840 [147840,147840] replay-B=296 [296,296] replay-allocs=5 [5,5]
workers=1 shards=4 peak=212992 (81.2500%) Mops/s=42.465 [35.092,43.173] setup-B=148032 [148032,148032] replay-B=296 [296,296] replay-allocs=5 [5,5]
workers=1 shards=16 peak=200704 (76.5625%) Mops/s=39.219 [35.594,42.147] setup-B=153216 [153216,153216] replay-B=296 [296,296] replay-allocs=5 [5,5]
workers=1 shards=64 peak=197632 (75.3906%) Mops/s=41.339 [34.794,43.112] setup-B=154240 [154240,154240] replay-B=296 [296,296] replay-allocs=5 [5,5]
workers=8 shards=1 peak=262144 (100.0000%) Mops/s=7.893 [6.825,8.186] setup-B=147840 [147840,147840] replay-B=1360 [1360,6608] replay-allocs=12 [12,17]
workers=8 shards=4 peak=212992 (81.2500%) Mops/s=7.151 [7.068,7.516] setup-B=148032 [148032,148032] replay-B=1360 [1360,2992] replay-allocs=12 [12,18]
workers=8 shards=16 peak=200704 (76.5625%) Mops/s=7.457 [6.819,7.781] setup-B=153216 [153216,153216] replay-B=1360 [1360,3536] replay-allocs=12 [12,20]
workers=8 shards=64 peak=197632 (75.3906%) Mops/s=7.169 [6.486,8.007] setup-B=154240 [154240,154256] replay-B=1808 [1360,2352] replay-allocs=13 [12,18]
goos: linux
goarch: amd64
pkg: github.com/babyplug/GoScope/cmd/shardmap
cpu: INTEL(R) XEON(R) PLATINUM 8573C
BenchmarkReplay/hot=false/shards=1-4         	       3	  40815793 ns/op	         6.423 Mops/s	    2960 B/op	      17 allocs/op
BenchmarkReplay/hot=false/shards=4-4         	       3	  41707017 ns/op	         6.285 Mops/s	    3130 B/op	      18 allocs/op
BenchmarkReplay/hot=false/shards=16-4        	       3	  21134231 ns/op	        12.40 Mops/s	    1541 B/op	      12 allocs/op
BenchmarkReplay/hot=false/shards=64-4        	       3	  13485253 ns/op	        19.44 Mops/s	    1541 B/op	      12 allocs/op
BenchmarkReplay/hot=true/shards=1-4          	       3	  35283323 ns/op	         7.430 Mops/s	    2810 B/op	      17 allocs/op
BenchmarkReplay/hot=true/shards=4-4          	       3	  36606429 ns/op	         7.161 Mops/s	    1509 B/op	      12 allocs/op
BenchmarkReplay/hot=true/shards=16-4         	       3	  35782265 ns/op	         7.326 Mops/s	    2112 B/op	      14 allocs/op
BenchmarkReplay/hot=true/shards=64-4         	       3	  34761038 ns/op	         7.541 Mops/s	    1360 B/op	      12 allocs/op
PASS
ok  	github.com/babyplug/GoScope/cmd/shardmap	1.114s
```

## G31 · Channel Ownership · 2026-12-27

Stacked on [G30 #31](https://github.com/babyplug/GoScope/pull/31) at 3c3c86b0f70a426ef945bb2bb19043f34d75122f. Parent tree 41ba8257c557b1b02780b0e8a8152c284613a52b. See the [Thai guide](docs/G31-channel-ownership.md).

The receiver acknowledges receipt of the slice header before the sender overwrites the buffer. The receiver waits for the overwrite to complete before reading bytes. No sleeps or concurrent access to the bytes during mutation. Cloning before sending preserves the original payload.

All 31 packages passed test, vet and three race runs. Nine input cases per mode include nil, empty, spare capacity, unequal lengths and binary payloads. Concurrent stress uses 16 independent workers with 64 transfers each.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=60s ./cmd/ownership
go test -race -shuffle=on -count=50 -cpu=1,4,9 -timeout=90s ./cmd/ownership
export GOMAXPROCS=4
go run ./cmd/ownership
go run -race ./cmd/ownership
go test ./cmd/ownership -run '^$' -bench '^BenchmarkPrepare$' -benchmem -benchtime=2000x -count=5 -timeout=60s
```

Five normal binary runs and one race-enabled run produced byte-identical output.

```text
shared original="order-01" reused="order-02" receiver="order-02"
cloned original="order-01" reused="order-02" receiver="order-01"
```

Go 1.24.4 linux/amd64, Intel Xeon Platinum 8573C, GOMAXPROCS=4. Median [min, max] of five samples, 2,000 operations each. Measures preparation with an escaping result only. Channel synchronization, goroutines and overwrite are excluded. Small timings and allocation deltas can vary with runtime activity.

| Bytes | Mode | ns/op | B/op | allocs/op |
|---:|---|---:|---:|---:|
| 64 | shared | 1.559 [1.131, 2.659] | 0 [0, 0] | 0 [0, 0] |
| 64 | cloned | 56.41 [44.77, 80.07] | 64 [64, 66] | 1 [1, 1] |
| 4096 | shared | 1.44 [1.421, 2.188] | 0 [0, 0] | 0 [0, 0] |
| 4096 | cloned | 1920.0 [1268.0, 2390.0] | 4096 [4096, 4096] | 1 [1, 1] |
| 65536 | shared | 2.063 [1.133, 2.259] | 0 [0, 0] | 0 [0, 0] |
| 65536 | cloned | 16836.0 [14040.0, 18961.0] | 65536 [65536, 65536] | 1 [1, 1] |

## G32 · Select and Cancellation · 2026-12-27

Stacked on [G31 #32](https://github.com/babyplug/GoScope/pull/32) at 70325738e37df10843cb1bba5ac69f0e66bd8ce2. Parent tree 6e94c1b9db07b8a5115c3ecdd97a95b3decc113b. See the [Thai guide](docs/G32-select-cancellation.md).

Each run queues eight jobs and waits for Done to close either before the loop or immediately after its first context check. First-data, first-done and skipped partition the runs. Extra-jobs counts every processed job after cancellation. The plain loop can take the entire finite queue. A check on each iteration skips select when already canceled but still allows one job in the forced gap for this single consumer.

All 32 packages passed tests, vet and three race runs. Focused tests include closed channels, zero-valued jobs, a barrier between check and select, FIFO prefix sums, concurrent independent runs and count bounds. No sleeps, ratio assertions or speed thresholds.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=60s ./cmd/selectcancel
go test -race -shuffle=on -count=30 -cpu=1,4,9 -timeout=90s ./cmd/selectcancel
GOMAXPROCS=4 go run ./cmd/selectcancel
GOMAXPROCS=4 go run -race ./cmd/selectcancel
```

Intel Xeon Platinum 8573C, normal build. Five trials per mode. Counts can vary because the runtime chooses among ready cases. Both normal and race-enabled runs satisfied the accounting bounds.

```text
go1.24.4 linux/amd64 GOMAXPROCS=4 runs/trial=10000 backlog=8
mode trial first-data first-done skipped extra-jobs max-extra
plain 1 4957 5043 0 9949 8
plain 2 4962 5038 0 9893 8
plain 3 5031 4969 0 9896 8
plain 4 4916 5084 0 9795 8
plain 5 4973 5027 0 9983 8
already-canceled 1 0 0 10000 0 0
already-canceled 2 0 0 10000 0 0
already-canceled 3 0 0 10000 0 0
already-canceled 4 0 0 10000 0 0
already-canceled 5 0 0 10000 0 0
after-check 1 5042 4958 0 5042 1
after-check 2 4999 5001 0 4999 1
after-check 3 5056 4944 0 5056 1
after-check 4 4980 5020 0 4980 1
after-check 5 5043 4957 0 5043 1
```

## G33 · Ordered Parallel Map · 2026-12-28

Stacked on [G32 #33](https://github.com/babyplug/GoScope/pull/33) at 5f1d02d5699510dcba928a9ad02f4c63c950589d. Parent tree 3cac5b0a5a80df585f19fcbd06a6c8cc0bc5a810. See the [Thai guide](docs/G33-ordered-parallel-map.md).

Both modes map 512 inputs with 37 repeating values using eight workers. Index zero opens the start gate and waits until the collector has forwarded or parked the other 511 results. Every run checks the complete indexed multiset against serial results and verifies exact position in ordered mode. Peak counts only entries held for reordering. Cancellation propagates the first cause and joins workers before closing the results channel.

All 33 packages passed tests, vet and three race runs. Focused tests cover input and worker limits, empty and repeated inputs, delayed first output, cancellation while parked, mapper and sink failures and independent concurrent runs.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/orderedmap
go test -race -shuffle=on -count=30 -cpu=1,4,9 -run 'TestDelayedFirst|TestCancelWhileParked|TestErrors|TestConcurrent' -timeout=90s ./cmd/orderedmap
GOMAXPROCS=4 go run -race ./cmd/orderedmap
GOMAXPROCS=4 go run ./cmd/orderedmap
```

Intel Xeon Platinum 8573C. Five alternating trials per mode, normal build. Time to first emission includes queue and worker setup. Peak and pre-release counts also matched in the race build. These timings reflect a deliberately stalled first item and are not throughput measurements.

```text
go1.24.4 linux/amd64 GOMAXPROCS=4 workers=8 items=512
unordered trial=1 first=207.343µs peak=0 emitted-before-release=511
ordered trial=1 first=3.208224ms peak=511 emitted-before-release=0
ordered trial=2 first=2.872442ms peak=511 emitted-before-release=0
unordered trial=2 first=69.552µs peak=0 emitted-before-release=511
unordered trial=3 first=65.159µs peak=0 emitted-before-release=511
ordered trial=3 first=2.527192ms peak=511 emitted-before-release=0
ordered trial=4 first=2.556182ms peak=511 emitted-before-release=0
unordered trial=4 first=49.602µs peak=0 emitted-before-release=511
unordered trial=5 first=61.778µs peak=0 emitted-before-release=511
ordered trial=5 first=2.429736ms peak=511 emitted-before-release=0
unordered first median=65.159µs range=[49.602µs,207.343µs]
ordered first median=2.556182ms range=[2.429736ms,3.208224ms]
```

## G34 · Weighted Semaphore · 2026-12-28

Stacked on [G33 #34](https://github.com/babyplug/GoScope/pull/34) at df754900b5739c3e5cf525e91e8cc9000f84dc51. Parent tree 8309630ddbba16e3959e78ac5e8b18538f13db10. See the [Thai guide](docs/G34-weighted-semaphore.md).

Deterministic finite simulation. Capacity 8, weights 1 and 8, releases before arrivals and admission at each tick. Each trace is shared by strict FIFO and first-fit. Time and waiting are logical ticks. Busy and idle are permit-ticks. Queued-idle counts unused capacity while work remains queued after admission. No wall-clock or throughput claims.

All 34 packages passed tests, vet and three race runs. Tests reconstruct occupancy from start and end times, check tie order, completion, exact permit accounting, invalid traces and growing bypass delays. Concurrent replays share read-only input. Normal and race-enabled commands produced byte-identical output with Go 1.24.4 linux/amd64.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/weighted
go test -race -shuffle=on -count=30 -cpu=1,4,9 -run 'TestConcurrentReplay|TestBypass|TestSeeded|TestExample' -timeout=90s ./cmd/weighted
go run ./cmd/weighted
go run -race ./cmd/weighted
```

```text
capacity=8 logical ticks
trace policy completed elapsed busy idle queued-idle utilization max-wait-8
example FIFO 9 12 62 34 21 64.58% 3
example first-fit 9 9 62 10 3 86.11% 6
stream-8 FIFO 10 11 43 45 14 48.86% 2
stream-8 first-fit 10 13 43 61 54 41.35% 10
stream-64 FIFO 66 67 211 325 14 39.37% 2
stream-64 first-fit 66 69 211 341 334 38.22% 66
seed-34 FIFO 80 76 489 119 75 80.43% 36
seed-34 first-fit 80 66 489 39 30 92.61% 44
seed-101 FIFO 86 149 890 302 290 74.66% 110
seed-101 first-fit 86 113 890 14 14 98.45% 79
seed-2026 FIFO 81 103 604 220 208 73.30% 65
seed-2026 first-fit 81 81 604 44 32 93.21% 43
```

## G35 · Once on Failure · 2026-12-28

Stacked on [G34 #35](https://github.com/babyplug/GoScope/pull/35) at 6eeb162d59ab9ed85abfc610ba800dfaa1c57397. Parent tree b4169e1fb6ad140520e46d09e6933ef9b15ed937. See the [Thai guide](docs/G35-once-on-failure.md).

Each loader receives three waves of four calls. The source recovers only after the first wave returns. Once explicitly stores the initial error. Retry joins callers to a single attempt, drops partial config on failure and caches success. The demo waits for three followers before completing each retry fetch. No sleep or wall-clock assumptions. The source contract requires returning a value or error and does not expose cancellation.

All 35 packages passed tests, vet and three race runs. Focused tests cover persistent errors, successful zero values, a paused waiter spanning recovery and unscripted concurrent calls. The ordinary binary at P=1,4,9 and the race-enabled demo produced byte-identical output on Go 1.24.4 linux/amd64.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/oncefailure
go test -race -shuffle=on -count=50 -cpu=1,4,9 -timeout=90s ./cmd/oncefailure
go run ./cmd/oncefailure
go run -race ./cmd/oncefailure
```

```text
once down attempts=1
  caller=1 config={host: port:0} err=source unavailable
  caller=2 config={host: port:0} err=source unavailable
  caller=3 config={host: port:0} err=source unavailable
  caller=4 config={host: port:0} err=source unavailable
once recovered attempts=1
  caller=1 config={host: port:0} err=source unavailable
  caller=2 config={host: port:0} err=source unavailable
  caller=3 config={host: port:0} err=source unavailable
  caller=4 config={host: port:0} err=source unavailable
once repeat attempts=1
  caller=1 config={host: port:0} err=source unavailable
  caller=2 config={host: port:0} err=source unavailable
  caller=3 config={host: port:0} err=source unavailable
  caller=4 config={host: port:0} err=source unavailable
retry down attempts=1
  caller=1 config={host: port:0} err=source unavailable
  caller=2 config={host: port:0} err=source unavailable
  caller=3 config={host: port:0} err=source unavailable
  caller=4 config={host: port:0} err=source unavailable
retry recovered attempts=2
  caller=1 config={host:cache.local port:6379} err=<nil>
  caller=2 config={host:cache.local port:6379} err=<nil>
  caller=3 config={host:cache.local port:6379} err=<nil>
  caller=4 config={host:cache.local port:6379} err=<nil>
retry repeat attempts=2
  caller=1 config={host:cache.local port:6379} err=<nil>
  caller=2 config={host:cache.local port:6379} err=<nil>
  caller=3 config={host:cache.local port:6379} err=<nil>
  caller=4 config={host:cache.local port:6379} err=<nil>
```

## G36 · Pipeline Shutdown · 2026-12-28

Stacked on [G35 #36](https://github.com/babyplug/GoScope/pull/36) at 136b2a955d4a2fb24931b4f46faef0eb9aea5b9e. Parent tree 3ba3883f57a736d04d2a9372defbd9a987cb6da3. See the [Thai guide](docs/G36-pipeline-shutdown.md).

Two producers, three transform workers, two consumers and two channel coordinators join before return. Each coordinator closes its channel after all senders for that channel exit. Acknowledgment of item zero gates the injected failure at index one. The caller receives the wrapped first cause and the accepted subset. The demo sorts by index only for display. Blocking callbacks must cooperate with cancellation.

All 36 packages passed tests, vet and three race runs. Shuffled stress covers empty input, competing failures, parent cancellation, stalled receives and downstream failure while both sends are blocked at buffer sizes 0, 1 and 4. The ordinary binary at P=1,4,9 and the race-enabled demo produced byte-identical output on Go 1.24.4 linux/amd64.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/shutdown
go test -race -shuffle=on -count=50 -cpu=1,4,9 -timeout=90s ./cmd/shutdown
go run ./cmd/shutdown
go run -race ./cmd/shutdown
```

```text
complete=true accepted=[{0 20} {1 40} {2 60} {3 80}] joined=9/9 cause=<nil> injected=false
complete=false accepted=[{0 20}] joined=9/9 cause=transform item 1: injected failure injected=true
```

## G37 · Deadlock Replay · 2026-12-28

Stacked on [G36 #37](https://github.com/babyplug/GoScope/pull/37) at 373406c502ec971241b2c96195cbdf0947d509f4. Parent tree 35718dc8fd56f61294ed7b9e029d24a15cb463a7. See the [Thai guide](docs/G37-deadlock-replay.md).

Opposite mode records both first acquisitions behind a barrier, then failed second-lock probes immediately before blocking Lock calls. The parent follows worker requests and lock ownership from the transcript and stops the child on a cycle. A timeout without that evidence is an error. Ordered mode uses A then B for both workers and checks completion and release. Each started child is waited on, with separate bounded stream capture, a five-second context deadline and one-second WaitDelay.

All 37 packages passed tests, vet and three race runs. Focused cases cover reordered and fragmented transcripts, missing evidence, abnormal exit, cancellation, concurrent child pairs and reaping a stalled child. The focused race stress disables the race detector's exit sleep only.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=10 -timeout=90s ./cmd/deadlock
GORACE=atexit_sleep_ms=0 go test -race -shuffle=on -count=5 -cpu=1,4,9 -timeout=120s ./cmd/deadlock
go run ./cmd/deadlock
go run -race ./cmd/deadlock
```

Go 1.24.4 linux/amd64. Normal and race-enabled samples below. Event order and whether runtime diagnostics arrive before termination may vary.

```text
opposite
W1 hold A
W2 hold B
W2 blocked A
W1 blocked B
cycle=W1 -> B -> W2 -> A -> W1 runtime-diagnostic=true reaped=true
ordered
W1 hold A
W1 hold B
W1 release B
W1 release A
W2 hold A
W2 hold B
W2 release B
W2 release A
completed=2 reaped=true

opposite
W1 hold A
W2 hold B
W2 blocked A
W1 blocked B
cycle=W1 -> B -> W2 -> A -> W1 runtime-diagnostic=false reaped=true
ordered
W2 hold A
W2 hold B
W2 release B
W2 release A
W1 hold A
W1 hold B
W1 release B
W1 release A
completed=2 reaped=true
```

## G38 · Slice vs Map Lookup · 2026-12-28

Stacked on [G37 #38](https://github.com/babyplug/GoScope/pull/38) at 4485ddbba26110aeba590aa881f532ee4fa35a24. Parent tree a4dac9294d31db52c4bcb109723c116aeff2a1c9. See the [Thai guide](docs/G38-slice-vs-map.md).

Every method receives the same unique shuffled records and identical 4,096-query traces. Check price and found status outside timing. Linear uses the existing slice. Binary copies and sorts. Map builds a fresh pre-sized price index. Break-even is the ceiling of median extra build ns divided by median savings per query against linear. Overlapping lookup ranges are marked noisy. A slower index with disjoint ranges has no positive crossover.

All 38 packages passed tests, vet and three race runs. Focused tests include empty and singleton catalogs, zero price, boundary hits and misses, immutable input, mixed concurrent shuffles and synthetic crossover calculations.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=10 -timeout=90s ./cmd/skulookup
go test -race -shuffle=on -count=20 -cpu=1,4,9 -run 'TestBoundaries|TestConcurrentShuffles|TestCrossover' -timeout=90s ./cmd/skulookup
export GOMAXPROCS=4
go run ./cmd/skulookup
go test ./cmd/skulookup -run '^$' -bench '^BenchmarkBuild$' -benchmem -benchtime=128x -count=5 -timeout=90s
go test ./cmd/skulookup -run '^$' -bench '^BenchmarkQuery$' -benchmem -benchtime=16384x -count=5 -timeout=90s
```

AMD EPYC 9V74 80-Core Processor. Five trials alternating the two builds and rotating query order across methods. Each lookup pass repeats the trace 32, 4 or 1 times for 8, 128 or 2,048 SKUs respectively. Single-threaded local observations, no speed assertions.

```text
go1.24.4 linux/amd64 GOMAXPROCS=4 queries=4096 trials=5 median [min,max]
n=8 build-ns binary=220.11 [158.14,286.59] map=195.54 [181.26,550.85]
hit=0% linear ns/query=29.36 [27.70,29.86] break-even=-
hit=0% binary ns/query=22.51 [22.07,24.49] break-even=33
hit=0% map ns/query=13.40 [12.40,14.95] break-even=13
hit=50% linear ns/query=26.57 [23.74,30.68] break-even=-
hit=50% binary ns/query=26.84 [24.05,30.32] break-even=noisy
hit=50% map ns/query=13.42 [13.20,16.27] break-even=15
hit=100% linear ns/query=24.58 [19.29,27.60] break-even=-
hit=100% binary ns/query=27.16 [23.83,28.96] break-even=noisy
hit=100% map ns/query=15.44 [13.12,21.62] break-even=noisy
n=128 build-ns binary=5596.62 [4884.05,6359.00] map=3564.91 [2844.50,4887.97]
hit=0% linear ns/query=436.08 [404.43,520.96] break-even=-
hit=0% binary ns/query=64.71 [56.11,87.82] break-even=16
hit=0% map ns/query=10.26 [9.90,13.94] break-even=9
hit=50% linear ns/query=330.00 [304.83,350.34] break-even=-
hit=50% binary ns/query=66.41 [55.75,81.31] break-even=22
hit=50% map ns/query=15.67 [13.15,25.24] break-even=12
hit=100% linear ns/query=215.79 [213.67,223.17] break-even=-
hit=100% binary ns/query=67.99 [53.70,74.43] break-even=38
hit=100% map ns/query=12.07 [11.96,13.10] break-even=18
n=2048 build-ns binary=150786.06 [142559.09,190690.03] map=63436.44 [49484.12,65217.44]
hit=0% linear ns/query=6599.24 [6522.04,8041.30] break-even=-
hit=0% binary ns/query=125.49 [105.66,133.14] break-even=24
hit=0% map ns/query=23.94 [13.73,39.50] break-even=10
hit=50% linear ns/query=4747.20 [4611.74,5550.00] break-even=-
hit=50% binary ns/query=120.70 [105.43,140.87] break-even=33
hit=50% map ns/query=37.54 [22.78,42.73] break-even=14
hit=100% linear ns/query=3218.69 [3039.88,3332.69] break-even=-
hit=100% binary ns/query=111.68 [105.22,154.40] break-even=49
hit=100% map ns/query=29.56 [17.01,32.79] break-even=20
```

BenchmarkBuild median [min,max] across five runs. BenchmarkQuery measured 0 B/op and 0 allocs/op for all 27 cases in all five runs. These are allocations during the operation, not retained heap measurements.

| SKUs | Method | B/op | allocs/op |
|---:|---|---:|---:|
| 8 | linear | 0 [0,0] | 0 [0,0] |
| 8 | binary | 192 [192,192] | 1 [1,1] |
| 8 | map | 256 [256,256] | 2 [2,2] |
| 128 | linear | 0 [0,0] | 0 [0,0] |
| 128 | binary | 3200 [3200,3200] | 1 [1,1] |
| 128 | map | 6616 [6616,6616] | 4 [4,4] |
| 2048 | linear | 0 [0,0] | 0 [0,0] |
| 2048 | binary | 49152 [49152,49152] | 1 [1,1] |
| 2048 | map | 109264 [109264,109265] | 10 [10,10] |

## G39 · Composite Keys · 2026-12-28

Stacked on [G38 #39](https://github.com/babyplug/GoScope/pull/39) at b97be27b52cfa94dade4f7abdf2e60395e279787. Parent tree 9f675b64573c5f5916cccbc342105c97181b49d2. See the [Thai guide](docs/G39-composite-keys.md).

Two signed int64 fields versus canonical decimal strings separated by a colon. All four methods check price and presence against the same shuffled trace before timing. Tests include 100 signed pair round trips, zero price versus absence, boundary values, ambiguous concatenations and concurrent read-only shuffles.

All 39 packages passed tests, vet and three race runs. Normal and race-enabled demos produced identical output.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/composite
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/composite
go run ./cmd/composite
go run -race ./cmd/composite
GOMAXPROCS=4 go test ./cmd/composite -run '^$' -bench '^BenchmarkLookup$' -benchmem -benchtime=524288x -count=1 -timeout=90s
```

```text
records=4096 queries=8192 hits=4096 misses=4096 verified=4 methods
(0,1) -> "0:1" price=0 found=false
(0,0) -> "0:0" price=0 found=true
(1,23) -> "1:23" price=1 found=true
(12,3) -> "12:3" price=2 found=true
(23,1) -> "23:1" price=3 found=true
(-1,23) -> "-1:23" price=4 found=true
(1,-23) -> "1:-23" price=5 found=true
(-9223372036854775808,9223372036854775807) -> "-9223372036854775808:9223372036854775807" price=6 found=true
(9223372036854775807,-9223372036854775808) -> "9223372036854775807:-9223372036854775808" price=7 found=true
```

Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, GOMAXPROCS=4. Five alternating forward/reverse trials within one benchmark run. Each method replays 64 full traces per trial. Timed operations exclude building maps and precomputing keys. Allocation deltas exclude retained index storage.

| Method | ns/op median [min, max] | B/op | allocs/op |
|---|---:|---:|---:|
| struct-prebuilt | 13.9 [12.55, 15.97] | 0 [0, 0] | 0 [0, 0] |
| string-prebuilt | 18.09 [17.14, 40.85] | 0 [0, 0] | 0 [0, 0] |
| struct-per-query | 32.12 [27.91, 39.13] | 0 [0, 0] | 0 [0, 0] |
| string-per-query | 121.1 [110.5, 198.8] | 31 [31, 31] | 2 [2, 2] |

```text
BenchmarkLookup/trial=1/struct-prebuilt-4 524288 12.91 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=1/string-prebuilt-4 524288 17.88 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=1/struct-per-query-4 524288 39.13 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=1/string-per-query-4 524288 198.8 ns/op 31 B/op 2 allocs/op
BenchmarkLookup/trial=2/string-per-query-4 524288 120.0 ns/op 31 B/op 2 allocs/op
BenchmarkLookup/trial=2/struct-per-query-4 524288 33.82 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=2/string-prebuilt-4 524288 21.99 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=2/struct-prebuilt-4 524288 15.97 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=3/struct-prebuilt-4 524288 13.90 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=3/string-prebuilt-4 524288 18.09 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=3/struct-per-query-4 524288 32.12 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=3/string-per-query-4 524288 139.9 ns/op 31 B/op 2 allocs/op
BenchmarkLookup/trial=4/string-per-query-4 524288 110.5 ns/op 31 B/op 2 allocs/op
BenchmarkLookup/trial=4/struct-per-query-4 524288 28.92 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=4/string-prebuilt-4 524288 17.14 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=4/struct-prebuilt-4 524288 13.93 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=5/struct-prebuilt-4 524288 12.55 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=5/string-prebuilt-4 524288 40.85 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=5/struct-per-query-4 524288 27.91 ns/op 0 B/op 0 allocs/op
BenchmarkLookup/trial=5/string-per-query-4 524288 121.1 ns/op 31 B/op 2 allocs/op
```

## G40 · Sparse vs Dense Sets · 2026-12-28

Stacked on [G39 #40](https://github.com/babyplug/GoScope/pull/40) at 14d72e2634181511c7da26d4f8d0128dfeacfa8c. Parent tree a59776402e8efa4e130a3e3f4a5b015e05d77757. See the [Thai guide](docs/G40-sparse-vs-dense-sets.md).

Fixed 4,096 unique members, one hit and one miss per bucket, shuffled identically for both indexes. Validate spans and input sizes before allocation. Each bitset has at most 1 MiB of words. Tests cover zero, word boundaries, padding, duplicates, invalid input, extreme integers, deterministic traces and concurrent reads.

All 40 packages passed tests, vet and three race runs. The normal and race-enabled demos produced identical output.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/idset
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/idset
go run ./cmd/idset
go run -race ./cmd/idset
export GOMAXPROCS=4
go test ./cmd/idset -run '^$' -bench '^BenchmarkBuild$' -benchmem -benchtime=128x -count=1 -timeout=90s
go test ./cmd/idset -run '^$' -bench '^BenchmarkLookup$' -benchmem -benchtime=1048576x -count=1 -timeout=90s
```

Logical word storage only, excluding slice metadata and other allocations.

```text
members=4096 hits=4096 misses=4096
span=8192 density=50.00000% bitset-word-bytes=1024 word-bytes/member=0.25 verified=8192
span=131072 density=3.12500% bitset-word-bytes=16384 word-bytes/member=4.00 verified=8192
span=1048576 density=0.39062% bitset-word-bytes=131072 word-bytes/member=32.00 verified=8192
span=8388608 density=0.04883% bitset-word-bytes=1048576 word-bytes/member=256.00 verified=8192
```

Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, GOMAXPROCS=4. Five trials alternating which method runs first. Median [min, max]. Build includes validation and insertion. Measured bytes per member divide median build B/op by 4,096. These allocation deltas do not measure retained heap.

| Span | Set | ns/build | B/build | allocs/build | B/member |
|---:|---|---:|---:|---:|---:|
| 8,192 | map | 97041.0 [86094.0, 248473.0] | 147824 [147824, 147824] | 18 [18, 18] | 36.09 |
| 8,192 | bitset | 11076.0 [8787.0, 16932.0] | 1024 [1024, 1024] | 1 [1, 1] | 0.25 |
| 131,072 | map | 122093.0 [96681.0, 348612.0] | 147824 [147824, 147824] | 18 [18, 18] | 36.09 |
| 131,072 | bitset | 50790.0 [7922.0, 68709.0] | 16384 [16384, 16384] | 1 [1, 1] | 4.00 |
| 1,048,576 | map | 99045.0 [77659.0, 115320.0] | 147824 [147824, 147824] | 18 [18, 18] | 36.09 |
| 1,048,576 | bitset | 33861.0 [31289.0, 100551.0] | 131072 [131072, 131072] | 1 [1, 1] | 32.00 |
| 8,388,608 | map | 93168.0 [78517.0, 101817.0] | 147824 [147824, 147825] | 18 [18, 18] | 36.09 |
| 8,388,608 | bitset | 107195.0 [74327.0, 117254.0] | 1048579 [1048577, 1048582] | 1 [1, 1] | 256.00 |

Lookup excludes construction and repeats the same 8,192 queries 128 times per trial. Local observations without speed thresholds.

| Span | Set | ns/lookup | B/lookup | allocs/lookup |
|---:|---|---:|---:|---:|
| 8,192 | map | 8.486 [8.33, 9.012] | 0 [0, 0] | 0 [0, 0] |
| 8,192 | bitset | 2.096 [2.081, 2.28] | 0 [0, 0] | 0 [0, 0] |
| 131,072 | map | 8.415 [8.24, 8.935] | 0 [0, 0] | 0 [0, 0] |
| 131,072 | bitset | 2.155 [2.104, 2.511] | 0 [0, 0] | 0 [0, 0] |
| 1,048,576 | map | 8.891 [8.329, 9.357] | 0 [0, 0] | 0 [0, 0] |
| 1,048,576 | bitset | 2.302 [2.164, 2.422] | 0 [0, 0] | 0 [0, 0] |
| 8,388,608 | map | 8.394 [8.11, 8.894] | 0 [0, 0] | 0 [0, 0] |
| 8,388,608 | bitset | 2.704 [2.562, 2.805] | 0 [0, 0] | 0 [0, 0] |

## G41 · Top-K Products · 2026-12-28

Stacked on [G40 #41](https://github.com/babyplug/GoScope/pull/41) at ca74b71c5059fb662311821c4a4b14a230379f7d. Verified parent tree 788cf7178dd94c33f4e4cc1cee096394be826e8c. [Thai guide](docs/G41-top-k-products.md)

Compare full sort and a bounded max heap on identical shuffled store records (seed 41). Both return detached copies ordered by distance in meters then unique store ID. Setup rejects duplicate IDs and negative distances. Tests include hand-ranked cutoffs, a separate rank-counting oracle across three seeds, invalid k, empty and oversized queries, input ownership and concurrent reads.

All 41 packages passed tests, vet and three race runs. Focused shuffle and race stress passed. The regular and race demos produced identical output.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/topk
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/topk
go run ./cmd/topk
go run -race ./cmd/topk
GOMAXPROCS=4 go test ./cmd/topk -run '^$' -bench '^BenchmarkClosest$' -benchmem -benchtime=150ms -count=1 -timeout=90s
```

```text
n=100 matched=10 (ID/meters) 3/225 83/232 79/383 84/559 94/797 66/951 28/1038 47/1048 40/1097 89/1183
n=1000 matched=10 (ID/meters) 429/14 521/53 685/60 474/64 646/110 802/129 911/154 170/168 3/225 83/232
n=10000 matched=10 (ID/meters) 7797/1 8065/1 6027/2 1032/4 1204/5 6825/10 2678/11 5252/11 1021/12 7881/12
n=100000 matched=10 (ID/meters) 18461/0 48337/0 57567/0 67083/0 77312/0 7797/1 8065/1 11911/1 33697/1 35866/1
```

Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, GOMAXPROCS=4. Median [min, max] across five trials alternating the first method. Each query includes copying and final ordering for k=10. Generation, catalog validation and result checks are outside the timer. Local measurements only, with no speed threshold.

| Stores | Method | ns/op | B/op | allocs/op |
|---:|---|---:|---:|---:|
| 100 | sort | 2,449.0 [2,392.0, 2,541.0] | 1,952 [1,952, 1,952] | 2 [2, 2] |
| 100 | heap | 722.9 [715.8, 732.9] | 160 [160, 160] | 1 [1, 1] |
| 1,000 | sort | 40,400.0 [38,533.0, 44,359.0] | 16,544 [16,544, 16,544] | 2 [2, 2] |
| 1,000 | heap | 3,373.0 [3,347.0, 3,971.0] | 160 [160, 160] | 1 [1, 1] |
| 10,000 | sort | 909,558.0 [886,037.0, 957,576.0] | 164,000 [164,000, 164,000] | 2 [2, 2] |
| 10,000 | heap | 27,249.0 [26,550.0, 28,237.0] | 160 [160, 160] | 1 [1, 1] |
| 100,000 | sort | 12,789,420.0 [12,325,392.0, 13,998,286.0] | 1,605,798 [1,605,792, 1,605,805] | 2 [2, 2] |
| 100,000 | heap | 279,271.0 [261,980.0, 280,610.0] | 160 [160, 160] | 1 [1, 1] |

## G42 · JSON Shape · 2026-12-28

Stacked on [G41 #42](https://github.com/babyplug/GoScope/pull/42) at 176e983bad6a1912d1b9ce6a4afc6632364c6647. Verified parent tree c74eb1e10b81bdfe6a9ce2689e94239d759eb6df. [Thai guide](docs/G42-json-shape.md)

Decode one shared array into a typed struct, a map with UseNumber, and selected RawMessage fields. Compare every projected ID, SKU and stock state/value in input order against independently constructed expectations. The fixture uses unique lowercase keys. Only the selected fields have business rules. Tests cover int64 boundaries, missing/null/zero, wrong types, overflow, trailing content, malformed skipped data, raw byte ownership and concurrent readers.

All 42 packages passed tests, vet and three race runs. Focused shuffled tests and race stress passed. Regular and race demos matched byte for byte.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/jsonshape
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/jsonshape
go run ./cmd/jsonshape
go run -race ./cmd/jsonshape
GOMAXPROCS=4 go test ./cmd/jsonshape -run '^$' -bench '^BenchmarkDecode$' -benchmem -benchtime=250ms -count=1 -timeout=90s
```

```text
products=256 bytes=33961
struct matched=256
map matched=256
raw matched=256
id=9007199254740993 sku=SKU-000 stock=missing
id=9223372036854775807 sku=SKU-001 stock=null
id=9007199254740995 sku=SKU-002 stock=0
id=9007199254740996 sku=SKU-003 stock=3
```

Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, GOMAXPROCS=4. Median [min, max] across five trials rotating the starting method. One operation includes decoding, field checks and projection of all 256 records. Fixture setup and comparison with expected values are outside the timer. Local results only, with no speed thresholds.

| Method | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| struct | 345,829 [337,103, 353,982] | 38,400 [38,400, 38,400] | 785 [785, 785] |
| map | 635,970 [631,505, 653,627] | 424,440 [424,440, 424,441] | 8,025 [8,025, 8,025] |
| raw | 490,266 [465,744, 546,719] | 181,800 [181,800, 181,801] | 2,449 [2,449, 2,449] |

## G43 · Streaming JSON · 2026-12-28

Stacked on [G42 #43](https://github.com/babyplug/GoScope/pull/43) at bfb22ae59fd03be691ea24de96b84b214421f1aa. Verified parent tree 2c08acb1afa927f1a337c41bf8e72c5ac19da9f6. [Thai guide](docs/G43-streaming-json.md)

Compare whole-array and per-record decoding on the same bounded temporary file. Both check exact int64 totals, last ID and EOF. Full returns no result on error. Streaming returns the accepted prefix with the error, including on missing closing brackets and trailing values. Inject a syntax error after timing and verify the file byte against the whole-array syntax offset.

All 43 packages passed tests, vet and three race runs. Focused tests cover one-byte reads, malformed tails, signed overflow, invalid inputs, early and one-shot read failures and stalled readers. The full fixture runs both decoders concurrently in tests. Race stress used 20 repetitions for small cases and three for the large fixture at each P.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=25 -timeout=90s ./cmd/stockstream
go test -race -shuffle=on -count=20 -cpu=1,4,9 -skip '^TestFixture$' -timeout=90s ./cmd/stockstream
go test -race -shuffle=on -count=3 -cpu=1,4,9 -run '^TestFixture$' -timeout=90s ./cmd/stockstream
GOMAXPROCS=4 go run ./cmd/stockstream
```

AMD EPYC 9V74 80-Core Processor. Five alternating trials after warmup, median [min, max]. Time and TotalAlloc delta come from an uninstrumented decode with process stats read outside the timer. Separate passes measure a post-GC baseline and 16 post-GC HeapAlloc samples at 4,096-record aggregation intervals. The sampled high can miss transient decoder buffers, especially during full-array parsing before aggregation. No speed threshold.

| Method | ms | Allocated B | Baseline B | Sampled high B | High minus baseline B |
|---|---:|---:|---:|---:|---:|
| full | 41.031 [40.361, 50.327] | 14,975,872 [14,975,872, 14,975,984] | 104,776 [104,360, 105,256] | 2,349,496 [2,349,032, 2,349,896] | 2,244,672 [2,244,624, 2,244,720] |
| stream | 33.35 [31.801, 33.865] | 2,099,672 [2,099,672, 2,099,672] | 104,872 [104,488, 105,256] | 106,872 [106,488, 107,544] | 2,096 [2,000, 2,288] |

```text
go1.24.4 linux/amd64 P=4 bytes=2354065 count=65536 sum=9007199258049408 lastID=9007199254806528
trial=1 full ms=40.906 allocated=14975888 baseline=104360 high=2349032 delta=2244672 samples=16
trial=1 stream ms=33.441 allocated=2099672 baseline=104488 high=106488 delta=2000 samples=16
trial=2 stream ms=33.865 allocated=2099672 baseline=104584 high=106680 delta=2096 samples=16
trial=2 full ms=50.327 allocated=14975872 baseline=104680 high=2349400 delta=2244720 samples=16
trial=3 full ms=40.361 allocated=14975872 baseline=104776 high=2349496 delta=2244720 samples=16
trial=3 stream ms=33.350 allocated=2099672 baseline=104872 high=106872 delta=2000 samples=16
trial=4 stream ms=31.801 allocated=2099672 baseline=104872 high=107064 delta=2192 samples=16
trial=4 full ms=41.031 allocated=14975984 baseline=105256 high=2349880 delta=2244624 samples=16
trial=5 full ms=42.805 allocated=14975872 baseline=105256 high=2349896 delta=2244640 samples=16
trial=5 stream ms=33.347 allocated=2099672 baseline=105256 high=107544 delta=2288 samples=16
malformed item=65534 byte=2353988 (one-based)
full count=0 sum=0 lastID=0 error=array: invalid character '!' looking for beginning of value
stream count=65533 sum=9007199258049303 lastID=9007199254806525 error=item 65534: invalid character '!' looking for beginning of value
```

## G44 · String Assembly · 2026-12-28

Stacked on [G43 #44](https://github.com/babyplug/GoScope/pull/44) at 6db2226c0a520ed0f0b26ff973ddc69ab9e4854c. Verified parent tree 4e314b5ec08bdba230a37859f4c2cbe09e58eb0a. [Thai guide](docs/G44-string-assembly.md)

Compare loop concatenation, strings.Builder and per-field fmt.Fprintf for seven CSV records. Prepare fields with encoding/csv once and compare all three strings byte for byte against a whole-record csv.Writer before timing. Tests include literal expected bytes, embedded quotes, commas, CR/LF, empty fields, Unicode, long fields, seed 44 and concurrent reads.

All 44 packages passed tests, vet and three race runs. Focused shuffle and race stress passed. Normal and race demos matched byte for byte.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/csvline
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/csvline
go run ./cmd/csvline
go run -race ./cmd/csvline
GOMAXPROCS=4 go test ./cmd/csvline -run '^$' -bench '^BenchmarkAssembly$' -benchmem -benchtime=120ms -count=1 -timeout=120s
```

```text
mixed fields=6 bytes=53 matched=3
record="SKU-42,\"ชา,เย็น\",\"size \"\"L\"\"\",,\"a\nb\",50%\n"
2x1 fields=2 bytes=4 matched=3
2x256 fields=2 bytes=514 matched=3
32x1 fields=32 bytes=64 matched=3
32x256 fields=32 bytes=8224 matched=3
8x4095 fields=8 bytes=32768 matched=3
128x255 fields=128 bytes=32768 matched=3
```

Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, GOMAXPROCS=4. Median [min, max] per record across five trials rotating the first method. Shapes give field count × bytes per field. Both builder variants call Grow once per operation with the precomputed record size. Preparation, size calculation and checks are outside the timer. Local results only, no performance thresholds.

| Shape | Method | ns/op | B/op | allocs/op |
|---|---|---:|---:|---:|
| mixed | concat | 202.0 [193.2, 256.6] | 304 [304, 304] | 6 [6, 6] |
| mixed | builder | 51.85 [49.89, 64.46] | 64 [64, 64] | 1 [1, 1] |
| mixed | fmt | 363.2 [359.9, 386.7] | 176 [176, 176] | 7 [7, 7] |
| 2x1 | concat | 42.78 [42.06, 44.01] | 8 [8, 8] | 2 [2, 2] |
| 2x1 | builder | 26.59 [24.56, 29.39] | 8 [8, 8] | 1 [1, 1] |
| 2x1 | fmt | 146.3 [142.1, 157.9] | 72 [72, 72] | 4 [4, 4] |
| 2x256 | concat | 249.5 [222.9, 331.1] | 1,152 [1,152, 1,152] | 2 [2, 2] |
| 2x256 | builder | 138.4 [122.2, 179.5] | 576 [576, 576] | 1 [1, 1] |
| 2x256 | fmt | 234.9 [225.1, 268.3] | 640 [640, 640] | 4 [4, 4] |
| 32x1 | concat | 944.5 [934.1, 1,058.0] | 1,264 [1,264, 1,264] | 32 [32, 32] |
| 32x1 | builder | 165.0 [163.7, 173.3] | 64 [64, 64] | 1 [1, 1] |
| 32x1 | fmt | 1,730.0 [1,718.0, 1,842.0] | 608 [608, 608] | 34 [34, 34] |
| 32x256 | concat | 38,334.0 [23,376.0, 42,877.0] | 156,992 [156,992, 156,992] | 32 [32, 32] |
| 32x256 | builder | 1,984.0 [1,265.0, 2,108.0] | 9,472 [9,472, 9,472] | 1 [1, 1] |
| 32x256 | fmt | 3,311.0 [2,932.0, 3,562.0] | 10,018 [10,018, 10,018] | 34 [34, 34] |
| 8x4095 | concat | 35,853.0 [35,002.0, 36,632.0] | 176,128 [176,128, 176,128] | 8 [8, 8] |
| 8x4095 | builder | 6,771.0 [4,371.0, 6,978.0] | 32,768 [32,768, 32,768] | 1 [1, 1] |
| 8x4095 | fmt | 6,616.0 [6,184.0, 7,804.0] | 32,961 [32,958, 32,964] | 10 [10, 10] |
| 128x255 | concat | 467,894.0 [307,403.0, 549,322.0] | 2,245,129 [2,245,128, 2,245,133] | 128 [128, 128] |
| 128x255 | builder | 6,592.0 [6,098.0, 6,847.0] | 32,768 [32,768, 32,768] | 1 [1, 1] |
| 128x255 | fmt | 12,219.0 [11,922.0, 13,102.0] | 34,856 [34,856, 34,857] | 130 [130, 130] |

## G45 · Sorted Merge · 2026-12-28

Stacked on [G44 #45](https://github.com/babyplug/GoScope/pull/45) at 038c1620ea3772544ed4ef13e27e2676f8fe3066. Verified parent tree 0143a415a34befd1d0d54c2220d73905c0260cf3. [Thai guide](docs/G45-sorted-merge.md)

Merge two sorted snapshots by SKU with a two-way scan or map aggregation followed by sorting. Highest version wins, with the last occurrence in A-then-B order breaking ties. Compare exact ordered records against a separate stable-sort reference, hand-ranked examples and seeded cases. Tests check invalid order, empty inputs, duplicate runs, nonmutation, independent output and concurrent reads.

All 45 packages passed tests, vet and three race runs. Focused shuffled tests and race stress passed. Normal and race demos matched byte for byte.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/sortedmerge
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/sortedmerge
go run ./cmd/sortedmerge
go run -race ./cmd/sortedmerge
GOMAXPROCS=4 go test ./cmd/sortedmerge -run '^$' -bench '^BenchmarkMerge$' -benchmem -benchtime=150ms -count=1 -timeout=120s
```

```text
keys/side=64 overlap=0% rows=80+80 unique=128 verified=both
keys/side=64 overlap=50% rows=80+80 unique=96 verified=both
keys/side=64 overlap=100% rows=80+80 unique=64 verified=both
keys/side=4096 overlap=0% rows=5120+5120 unique=8192 verified=both
keys/side=4096 overlap=50% rows=5120+5120 unique=6144 verified=both
keys/side=4096 overlap=100% rows=5120+5120 unique=4096 verified=both
keys/side=32768 overlap=0% rows=40960+40960 unique=65536 verified=both
keys/side=32768 overlap=50% rows=40960+40960 unique=49152 verified=both
keys/side=32768 overlap=100% rows=40960+40960 unique=32768 verified=both
```

Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, GOMAXPROCS=4. Median [min, max] per merge across five alternating trials. Both output slices and the map use the combined input row count as a capacity hint. Setup, input validation and correctness checks are outside the timer. Timings include allocation and final sorting where needed. No speed thresholds.

| Unique SKUs per side | Overlap | Method | ns/op | B/op | allocs/op |
|---:|---:|---|---:|---:|---:|
| 64 | 0% | twoWay | 1,307 [951.4, 1,455] | 4,096 [4,096, 4,096] | 1 [1, 1] |
| 64 | 0% | mapSort | 13,126 [12,400, 15,688] | 13,608 [13,608, 13,608] | 4 [4, 4] |
| 64 | 50% | twoWay | 1,063 [980.1, 1,267] | 4,096 [4,096, 4,096] | 1 [1, 1] |
| 64 | 50% | mapSort | 10,763 [10,246, 11,096] | 13,608 [13,608, 13,608] | 4 [4, 4] |
| 64 | 100% | twoWay | 1,110 [950.2, 1,332] | 4,096 [4,096, 4,096] | 1 [1, 1] |
| 64 | 100% | mapSort | 9,179 [9,019, 9,531] | 13,608 [13,608, 13,608] | 4 [4, 4] |
| 4,096 | 0% | twoWay | 67,796 [60,120, 76,400] | 245,760 [245,760, 245,760] | 1 [1, 1] |
| 4,096 | 0% | mapSort | 1,314,192 [1,280,785, 1,553,308] | 901,764 [901,761, 901,767] | 34 [34, 34] |
| 4,096 | 50% | twoWay | 70,706 [62,527, 123,209] | 245,760 [245,760, 245,761] | 1 [1, 1] |
| 4,096 | 50% | mapSort | 1,144,508 [1,133,211, 1,175,067] | 901,766 [901,764, 901,766] | 34 [34, 34] |
| 4,096 | 100% | twoWay | 59,408 [55,757, 65,382] | 245,761 [245,760, 245,761] | 1 [1, 1] |
| 4,096 | 100% | mapSort | 904,865 [804,060, 970,798] | 901,765 [901,761, 901,766] | 34 [34, 34] |
| 32,768 | 0% | twoWay | 341,380 [318,008, 383,006] | 1,966,083 [1,966,082, 1,966,084] | 1 [1, 1] |
| 32,768 | 0% | mapSort | 11,269,047 [10,493,824, 12,556,865] | 7,214,208 [7,214,208, 7,214,227] | 258 [258, 258] |
| 32,768 | 50% | twoWay | 358,181 [326,684, 410,912] | 1,966,083 [1,966,082, 1,966,083] | 1 [1, 1] |
| 32,768 | 50% | mapSort | 9,695,770 [8,774,959, 10,806,791] | 7,214,213 [7,214,208, 7,214,217] | 258 [258, 258] |
| 32,768 | 100% | twoWay | 472,215 [453,504, 531,215] | 1,966,083 [1,966,081, 1,966,084] | 1 [1, 1] |
| 32,768 | 100% | mapSort | 8,623,914 [7,463,285, 9,773,906] | 7,214,208 [7,214,208, 7,214,213] | 258 [258, 258] |

## G46 · Nil, Empty and Missing · 2026-12-28

Stacked on [G45 #46](https://github.com/babyplug/GoScope/pull/46) at 91ca79ee8108b76868d28a9b05b1f4ca4e136652. Verified parent tree 6f0d6098c5f9d2e9c9320ec7b6b439919c75a912. [Thai guide](docs/G46-nil-empty-missing.md)

Compare a fresh plain slice with omitempty against a patch that tracks key presence. This lab treats omission as keep, null as clear to nil and arrays as replacement, including a non-nil empty list. Test direct storage separately from forwarding the request and replaying it against the same original state. Plain decoding loses explicit null and forwarding drops the empty list. The presence-aware path preserves all four intents.

All 46 packages passed tests, vet and three race runs on Go 1.24.4 linux/amd64. Focused shuffle and race stress passed, including invalid input, receiver reuse, nil versus empty storage and independent results from concurrent readers. Normal and race demos matched byte for byte.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/patchlist
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/patchlist
go run ./cmd/patchlist
go run -race ./cmd/patchlist
```

```text
initial={"tags":["old"]}
input={}
  plain decoded=null action=keep stored={"tags":["old"]} forwarded={} replayed={"tags":["old"]}
  aware decoded=missing action=keep stored={"tags":["old"]} forwarded={} replayed={"tags":["old"]}
input={"tags":null}
  plain decoded=null action=keep stored={"tags":["old"]} forwarded={} replayed={"tags":["old"]}
  aware decoded=null action=clear stored={"tags":null} forwarded={"tags":null} replayed={"tags":null}
input={"tags":[]}
  plain decoded=[] action=replace stored={"tags":[]} forwarded={} replayed={"tags":["old"]}
  aware decoded=[] action=replace stored={"tags":[]} forwarded={"tags":[]} replayed={"tags":[]}
input={"tags":["new"]}
  plain decoded=["new"] action=replace stored={"tags":["new"]} forwarded={"tags":["new"]} replayed={"tags":["new"]}
  aware decoded=["new"] action=replace stored={"tags":["new"]} forwarded={"tags":["new"]} replayed={"tags":["new"]}
```

## G47 · Value vs Pointer Slices · 2026-12-28

Stacked on [G46 #47](https://github.com/babyplug/GoScope/pull/47) at e4fcaf149ea16c2a0de90434e9e4e0faf70720b8. Verified parent tree ad2a13ecf4a54199a6eb87a06f49a1226275fdce. [Thai guide](docs/G47-value-vs-pointer-slices.md)

Compare values, one allocation per pointee and pointers into a private contiguous copy. Each layout holds 8,192 records of 16 or 256 bytes. Tests check full payloads, unchanged inputs, alternating flag updates, shared pointers, independent value clones and concurrent owners.

All 47 packages passed tests, vet and three race runs. Focused shuffle and race stress passed. Normal and race demos matched byte for byte.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/recordslice
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/recordslice
go run ./cmd/recordslice
go run -race ./cmd/recordslice
GOMAXPROCS=4 go test ./cmd/recordslice -run '^$' -bench '^BenchmarkSlices$' -benchmem -benchtime=150ms -count=1 -timeout=120s
```

```text
bytes=16 rows=8192 updated=1024 sum=33562624 -> 33561600 verified=3
bytes=256 rows=8192 updated=1024 sum=33562624 -> 33561600 verified=3
after editing clones: value original=0 clone=1 pointer original=1 clone=1
```

Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor, GOMAXPROCS=4. Median [min, max] across five trials rotating the first layout. One operation builds a complete copy, reads two words from every record or toggles 1,024 flags. Read and update exclude construction. Verification after timing accounts for iteration parity. Local observations only, with no speed thresholds.

| Bytes per record | Operation | Layout | ns/op | B/op | allocs/op |
|---:|---|---|---:|---:|---:|
| 16 | build | values | 16,151 [9,505, 26,047] | 131,072 [131,072, 131,073] | 1 [1, 1] |
| 16 | build | individual | 139,349 [125,710, 146,144] | 196,608 [196,608, 196,608] | 8,193 [8,193, 8,193] |
| 16 | build | contiguous | 46,242 [32,425, 63,524] | 196,609 [196,608, 196,609] | 2 [2, 2] |
| 16 | read | values | 4,259 [4,117, 4,355] | 0 [0, 0] | 0 [0, 0] |
| 16 | read | individual | 3,850 [3,622, 3,948] | 0 [0, 0] | 0 [0, 0] |
| 16 | read | contiguous | 3,704 [3,633, 3,817] | 0 [0, 0] | 0 [0, 0] |
| 16 | update | values | 595.5 [577.3, 613.3] | 0 [0, 0] | 0 [0, 0] |
| 16 | update | individual | 1,174 [1,154, 1,226] | 0 [0, 0] | 0 [0, 0] |
| 16 | update | contiguous | 1,151 [1,143, 1,185] | 0 [0, 0] | 0 [0, 0] |
| 256 | build | values | 583,197 [464,769, 852,789] | 2,097,159 [2,097,157, 2,097,163] | 1 [1, 1] |
| 256 | build | individual | 691,925 [588,602, 980,604] | 2,162,690 [2,162,689, 2,162,691] | 8,193 [8,193, 8,193] |
| 256 | build | contiguous | 515,059 [411,495, 709,551] | 2,162,693 [2,162,691, 2,162,696] | 2 [2, 2] |
| 256 | read | values | 7,654 [7,552, 8,937] | 0 [0, 0] | 0 [0, 0] |
| 256 | read | individual | 8,774 [7,885, 9,787] | 0 [0, 0] | 0 [0, 0] |
| 256 | read | contiguous | 8,189 [8,049, 8,987] | 0 [0, 0] | 0 [0, 0] |
| 256 | update | values | 6,933 [6,764, 7,093] | 0 [0, 0] | 0 [0, 0] |
| 256 | update | individual | 8,064 [7,860, 8,625] | 0 [0, 0] | 0 [0, 0] |
| 256 | update | contiguous | 7,969 [7,853, 8,569] | 0 [0, 0] | 0 [0, 0] |

## G48 · Typed Nil Errors · 2026-12-28

Stacked on [G47 #48](https://github.com/babyplug/GoScope/pull/48) at d0f2519c189d04d4fed0d102037907b863a10562. Verified parent tree 7bdffd3b01bdf73eec4aa8c9972281d3153c53f7. [Thai guide](docs/G48-typed-nil-errors.md)

Compare typed nil and literal nil through identical HTTP middleware using httptest in memory. Returning nil explicitly at the producer changes successful requests from 500 to 200 while real failures still return 500. Tests cover nil-safe Error, direct and wrapped errors.As targets, status, headers, exact response bytes and 32 independent concurrent requests.

All 48 packages passed tests, vet and three race runs on Go 1.24.4 linux/amd64. Focused shuffle and race stress passed. Normal and race demos matched byte for byte.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/typednil
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/typednil
go run ./cmd/typednil
go run -race ./cmd/typednil
```

```text
broken sku=ready type=*main.lookupError err==nil=false As=true target=nil status=500 body="internal error\n"
fixed sku=ready type=<nil> err==nil=true As=false target=n/a status=200 body="ok\n"
broken sku=offline type=*main.lookupError err==nil=false As=true target=non-nil status=500 body="internal error\n"
fixed sku=offline type=*main.lookupError err==nil=false As=true target=non-nil status=500 body="internal error\n"
```

## G49 · Error Classification · 2026-12-28

Stacked on [G48 #49](https://github.com/babyplug/GoScope/pull/49) at 1d55739c4f4bf76bd15e27cfa5e03807a3541bfd. Verified parent tree 9a2c716edafe9d5421437a8e476648a08cb901dc. [Thai guide](docs/G49-error-classification.md)

Trace a storage sentinel and typed validation failures through repository, service and handler. Compare wrapping, text conversion, joined causes and nil. Validation takes precedence over retry. Only trees with exclusively busy sentinel leaves qualify for retry. Unknown and ambiguous cases stop. This lab reports decisions without external calls or retry execution.

All 49 packages passed tests, vet and three race runs on Go 1.24.4 linux/amd64. Focused shuffled tests and race stress passed, including nested causes, matching text with distinct identity and concurrent classification. The 14 rows in the Thai guide match the demo. Normal and race demos matched byte for byte.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/errorclass
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/errorclass
go run ./cmd/errorclass
go run -race ./cmd/errorclass
```

```text
case                 IsBusy   AsInvalid action
nil                  false    false     success
busy/wrap            true     false     retry
busy/text            false    false     unknown
invalid/wrap         false    true      validation
invalid/text         false    false     unknown
same-text            false    false     unknown
join/nil             false    false     success
join/busy+nil        true     false     retry
join/busy+busy       true     false     retry
join/busy+invalid    true     true      validation
join/invalid+busy    true     true      validation
join/busy+unknown    true     false     unknown
join/nested-invalid  true     true      validation
join/text            false    false     unknown
```

## G50 · HTTP Response Commit · 2026-12-28

Stacked on [G49 #50](https://github.com/babyplug/GoScope/pull/50) at 5016e357983191038c5a565059a72e9aa641d241. Verified parent tree 59292b3d30562ebb95990bc062d8feb582b16a2f. [Thai guide](docs/G50-http-response-commit.md)

Compare early success writes with preparing a complete response before committing. A loopback httptest server and HTTP client verify four outcomes. On late failure the early handler keeps HTTP 200 and the original headers, then appends a second JSON value. The prepared handler sends 500 and one JSON error. A recorder checks ordering separately. The demo makes no assumptions about network delivery time.

All 50 packages passed tests, vet and three race runs on Go 1.24.4 linux/amd64. Focused shuffled tests and race stress passed, including 16 concurrent mixed requests. Normal and race demos matched byte for byte.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/httpcommit
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/httpcommit
go run ./cmd/httpcommit
go run -race ./cmd/httpcommit
```

```text
/early status=200 Content-Type=application/json X-Result=success X-Final="" validJSON=true body="{\"ok\":true}\n"
/early?fail=1 status=200 Content-Type=application/json X-Result=success X-Final="" validJSON=false body="{\"ok\":true}\n{\"error\":\"final step failed\"}\n"
/prepared status=200 Content-Type=application/json X-Result=success X-Final="done" validJSON=true body="{\"ok\":true}\n"
/prepared?fail=1 status=500 Content-Type=application/json X-Result=failure X-Final="done" validJSON=true body="{\"error\":\"final step failed\"}\n"
```

## G51 · Short Reads · 2026-12-28

Stacked on [G50 #51](https://github.com/babyplug/GoScope/pull/51) at 639f0c926c58d96b4cda6fe3606310cd91132b1a. Verified parent tree a9b212446f37c3b9b94d3a010e5324ddf5ca8961. [Thai guide](docs/G51-short-reads.md)

Compare a deliberately naive single Read per field with io.ReadFull for four-byte big-endian lengths and payloads up to 64 KiB. Deliver complete frames before reporting terminal errors, reject oversized lengths before allocation and distinguish clean EOF from truncation. Tests cover every cut of a three-frame stream, data with EOF or another error, stalled readers and 16 independent decoders.

All 51 packages passed tests, vet and three race runs on Go 1.24.4 linux/amd64. Focused shuffled tests and race stress passed. Normal and race demos matched byte for byte.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/shortreads
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/shortreads
go run ./cmd/shortreads
go run -race ./cmd/shortreads
```

```text
naive limit=4 bodyRead=4 emitted="GoSc" err=<nil>
full limit=4 frame="GoScope" err=EOF
naive limit=8 bodyRead=7 emitted="" err=EOF
full limit=8 frame="GoScope" err=EOF
multiple limit=1 frame="A" frame="" frame="ไทย" err=EOF
empty-stream limit=2 err=EOF
cut-header limit=2 err=header 2/4: unexpected EOF
cut-body limit=2 err=body 3/7: unexpected EOF
oversize limit=4 err=frame exceeds 64 KiB: 65537 bytes
partial+error limit=2 err=body 3/7: interrupted
complete+error limit=2 frame="GoScope" err=interrupted
```

## G52 · Defer in a Loop · 2026-12-28

Stacked on [handbook #53](https://github.com/babyplug/GoScope/pull/53) at 1500b7ea276bb4bf87317cbb9477267f151023f0. Verified parent tree 74c37a4105c8ea01d11627e95ec8447435ab2134. [Thai guide](docs/G52-defer-in-a-loop.md)

Each sequential batch opens one simulated resource per attempted item. Peak is sampled at every open. Batch-scoped defer closes IDs in reverse order at return. The helper closes each ID before the next iteration. Failure occurs after opening item 5,001, so 5,000 items complete and 5,001 must close. Tests check the error cause, exact ID coverage, order on small batches, peak and zero remaining resources. These counts do not measure OS handles, memory or wall time.

Go 1.24.4 linux/amd64 passed tests, vet and three race runs across all 52 packages. Focused shuffled tests and race stress passed. Both demos produced identical bytes. The G01–G51 offline handbook remains unchanged.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/deferloop
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/deferloop
go run ./cmd/deferloop
go run -race ./cmd/deferloop
```

```text
outer failAt=0 opened=10000 completed=10000 peak=10000 closed=10000 live=0 err=<nil>
per-item failAt=0 opened=10000 completed=10000 peak=1 closed=10000 live=0 err=<nil>
outer failAt=5001 opened=5001 completed=5000 peak=5001 closed=5001 live=0 err=item 5001: injected processing failure
per-item failAt=5001 opened=5001 completed=5000 peak=1 closed=5001 live=0 err=item 5001: injected processing failure
```

## G53 · Graceful HTTP Shutdown · 2026-12-28

Stacked on [G52 #54](https://github.com/babyplug/GoScope/pull/54) at 53c9603ff096c686906e8bb287e7a1d5fc3b399b. Verified parent tree c5672df2ae6b808650cf14d05e234de932a71a11. [Thai guide](docs/G53-graceful-http-shutdown.md)

A real loopback HTTP/1.1 client holds one synthetic stock check open. After listener closure, a fresh TCP dial must be refused. Release the handler before waiting for Shutdown or withhold release until Shutdown returns DeadlineExceeded. In both cases the original request context is live before release and the client receives the full 200 response. Tests cover an already expired budget, dial error classification and separate request/application cancellation. Cleanup bounds the trial with a parent timeout, closes the test server and joins both client and shutdown goroutines.

Go 1.24.4 linux/amd64 passed tests, vet and three race runs across all 53 packages. Focused shuffled tests, race stress and both CLI builds passed. The offline G01–G51 handbook is unchanged.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/gracefulhttp
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/gracefulhttp
go run ./cmd/gracefulhttp
go run -race ./cmd/gracefulhttp
```

One normal run. Both elapsed times start just before creating the shutdown context and launching Shutdown. The handler timestamps its own exit in a defer. Event gates establish ordering independently of the measured durations.

```text
finish-before budget=3s listener=closed dial=refused
  Shutdown=<nil> returnedAt=1.467556ms activeAtReturn=false
  handlerExitAt=256.63µs client=200 body="stock checked\n"
finish-after budget=20ms listener=closed dial=refused
  Shutdown=context deadline exceeded returnedAt=20.933879ms activeAtReturn=true
  handlerExitAt=20.946558ms client=200 body="stock checked\n"
```

## G54 · Bounded Request Body · 2026-12-28

Stacked on [G53 #55](https://github.com/babyplug/GoScope/pull/55) at b95400e4b35e04491dbca405af91d77531db39d9. Verified parent tree 3bf379d4f2366eabb486ad665254d25dc5b1378f. [Thai guide](docs/G54-bounded-request-body.md)

Synthetic stock JSON over real HTTP/1.1 loopback. The valid 64-byte payload and the 65-byte payload differ only by one trailing space. Known oversized lengths are rejected before application reads. For oversized chunked input MaxBytesReader reads one extra byte, returns at most 64 bytes and signals a size error. The handler discards that prefix. Counts exclude transport framing, buffering and cleanup drains. A separate headers-only Expect test reads the final 413 response without uploading a body.

Tests verify framing, exact counts, business calls and values, empty and malformed bodies, trailing JSON, short reads, interrupted streams and body closure. Go 1.24.4 linux/amd64 passed tests, vet and three race runs across 54 packages. Focused shuffled and race stress passed. Normal and race CLI output matched byte for byte. The G01–G51 HTML handbook is unchanged.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=20 -timeout=90s ./cmd/boundedbody
go test -race -shuffle=on -count=10 -cpu=1,4,9 -timeout=90s ./cmd/boundedbody
go test -race -shuffle=on -count=100 -run 'TestBodyLifecycle|TestBusinessInput' ./cmd/boundedbody
go run ./cmd/boundedbody
go run -race ./cmd/boundedbody
```

```text
limit=64 bytes
exact sent=64 length=64 chunked=false read=64 delivered=64 status=200 outcome=accepted calls=1
exact sent=64 length=-1 chunked=true read=64 delivered=64 status=200 outcome=accepted calls=1
over sent=65 length=65 chunked=false read=0 delivered=0 status=413 outcome=length-over calls=0
over sent=65 length=-1 chunked=true read=65 delivered=64 status=413 outcome=read-over calls=0
malformed sent=7 length=7 chunked=false read=7 delivered=7 status=400 outcome=invalid-payload calls=0
malformed sent=7 length=-1 chunked=true read=7 delivered=7 status=400 outcome=invalid-payload calls=0
empty sent=0 length=0 chunked=false read=0 delivered=0 status=400 outcome=invalid-payload calls=0
empty sent=0 length=-1 chunked=true read=0 delivered=0 status=400 outcome=invalid-payload calls=0
```

## G55 · Buffered Output · 2026-12-28

Stacked on [G54 #56](https://github.com/babyplug/GoScope/pull/56) at b7bf35d34a6ee6ab779657b6aba9feb572190ac7. Verified parent tree afca0c1a0b31d374aba525656352f48fbd2748c3. [Thai guide](docs/G55-buffered-output.md)

Exported 1,001 synthetic orders one row at a time. All successful paths produced identical 16,016-byte output. Direct and 64/256/4096-byte buffered variants made 1,001/251/63/4 underlying Write calls respectively. These are in-memory counts only. With a sink that fails after 19 bytes, the 64-byte buffer accepted all four rows before the final Flush reported failure. Tests also cover direct and mid-loop failures, short writes, empty exports and size bounds.

Go 1.24.4 linux/amd64 passed tests, vet and three race runs across all 55 packages. Focused shuffled tests and race stress passed. Normal and race demos matched byte for byte. The G01–G51 HTML handbook is unchanged.

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/bufferedoutput
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/bufferedoutput
go run ./cmd/bufferedoutput
go run -race ./cmd/bufferedoutput
```

```text
orders=1001 rowBytes=16 buffer=0 means direct
buffer=0 attempts=1001 accepted=16016 tail=0 calls=1001 written=16016 match=true
buffer=64 attempts=1001 accepted=16016 tail=16 calls=251 written=16016 match=true
buffer=256 attempts=1001 accepted=16016 tail=144 calls=63 written=16016 match=true
buffer=4096 attempts=1001 accepted=16016 tail=3728 calls=4 written=16016 match=true
orders=4 failAfter=19
buffer=0 attempts=2 accepted=19 calls=2 written=19 err=write row 2: injected sink failure
buffer=40 attempts=3 accepted=40 calls=1 written=19 err=write row 3: injected sink failure
buffer=64 attempts=4 accepted=64 calls=1 written=19 err=final flush: injected sink failure
```

## G56 · Compression Threshold · 2026-12-28

Stacked on [G55 #57](https://github.com/babyplug/GoScope/pull/57) at 60f400bcfe34a407c688c79587b6761828e9da23. Verified parent tree 347af54cca79e61f2a5b039332c9b27647db19c8. [Thai guide with all 24 measurements, ranges and modeled transfer times](docs/G56-compression-threshold.md)

- Measured on Go 1.24.4 linux/amd64, AMD EPYC 9V74, GOMAXPROCS=1. Five separately timed batches of 64 fresh encodes per case with rotating order. Compared plain copies and gzip speed/default/best using repeat and seeded random JSON at 128, 4,096 and 65,536 bytes. Verified all 7,680 bodies byte for byte outside timing.
- For 4,096 bytes of random JSON (seed 56), plain vs default gave 4,096 vs 3,129 bytes. Elapsed µs per body (median [min,max]) were 0.210 [0.204,0.752] vs 80.605 [78.972,89.298]. Linux process CPU µs were 0.234 [0.219,0.766] vs 80.641 [78.984,89.328].
- Serial encoding plus modeled body transfer puts this crossover near 96.2 Mbps. At 100 Mbps the totals were 327.89 vs 330.93 µs. Repeated JSON of the same size compressed to 70 bytes with default and modeled 51.49 µs total. No real network timing or universal size cutoff.
- Tests, vet and race ×3 passed across 56 packages. Focused shuffle and race stress passed. Preserved G01–G51 HTML handbook.

```sh
GOMAXPROCS=1 go run ./cmd/compressionthreshold
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=50 -timeout=120s ./cmd/compressionthreshold
go test -race -shuffle=on -count=10 -cpu=1,4 -timeout=120s ./cmd/compressionthreshold
```

## G57 · Time Boundary Lab · 2026-12-28

Stacked on [G56 #58](https://github.com/babyplug/GoScope/pull/58) at df860dc4918f918ee9f8a015c3f7f3e22ade1f09. Verified parent tree 367ce2cb605d714c92315a31b2b51b474ae9f5f6. [Thai guide with timelines, complete output and a PostgreSQL example](docs/G57-time-boundary.md)

- Compared half-open windows using local AddDate and midnight plus 24h. All 19 synthetic UTC orders matched exactly one local calendar date. Target-day counts and minor-unit sums from Go 1.24.4 linux/amd64 follow below.
- Bangkok 2024-02-29 (24h) agreed across the month boundary. New York 2024-03-10 (23h) double-counted O6 and O7 across midnight-anchored fixed reports. On 2024-11-03 (25h) those fixed reports missed O5 and O6. Both distinct 01:30 instants were counted. Chaining fixed windows from their previous end instead keeps coverage but shifts the local cutoff.
- Checked 2,928 boundary probes across every 2024 date in both zones. Test, vet and race ×3 passed across 57 packages. Focused shuffled and race stress passed. Normal and race demo output matched byte for byte with a changed host TZ. Preserved G01–G51 HTML handbook.

```sh
go run ./cmd/timeboundary
TZ=Pacific/Honolulu go run -race ./cmd/timeboundary
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=120s ./cmd/timeboundary
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=120s ./cmd/timeboundary
```

```text
Asia/Bangkok 2024-02-29 start=2024-02-29T00:00:00+07:00 calendarEnd=2024-03-01T00:00:00+07:00 (24h0m0s) fixedEnd=2024-03-01T00:00:00+07:00
target count/amount calendar=2/500 fixed24=2/500
America/New_York 2024-03-10 start=2024-03-10T00:00:00-05:00 calendarEnd=2024-03-11T00:00:00-04:00 (23h0m0s) fixedEnd=2024-03-11T01:00:00-04:00
target count/amount calendar=4/1400 fixed24=6/2700
America/New_York 2024-11-03 start=2024-11-03T00:00:00-04:00 calendarEnd=2024-11-04T00:00:00-05:00 (25h0m0s) fixedEnd=2024-11-03T23:00:00-05:00
target count/amount calendar=5/2000 fixed24=3/900
```

## G58 · Benchmark Noise · 2026-12-28

Stacked on [G57 #59](https://github.com/babyplug/GoScope/pull/59) at 0d0768f4fead1ecb0f61d71200eee9bb1ea48ed4. Verified parent tree ae555427d399c272a106571bba235f75c121a38e. [Thai guide and interpretation](docs/G58-benchmark-noise.md) · [Eight raw G17 inputs](cmd/benchnoise/testdata)

- Each BenchmarkOrders op sums the same 4,096 synthetic orders to 81,562,195 minor units. The A/A control runs indexed on both sides before A/B compares indexed and range by value. One test binary, 40 sequential processes, five AB and five BA pairs per phase. Go 1.24.4 linux/amd64, AMD EPYC 9V74, GOMAXPROCS=1, 150ms benchmark target.
- G17 medians [min–max] in ns/op follow below. Each comparison keeps A as baseline even in BA. The direction changed across order groups for both phases. Descriptive observations only. All rows reported 0 B/op and 0 allocs/op.
- Passed test, vet and race ×3 across 58 packages plus focused shuffle and race stress. Preserved G17 and the G01–G51 HTML handbook.

| Phase/order | A | B | Change |
|---|---:|---:|---:|
| A/A AB | 2463 [2335–2551] | 2805 [2341–2896] | +13.89% |
| A/A BA | 2385 [2296–2586] | 2364 [2317–2603] | −0.88% |
| A/B AB | 2379 [2320–2526] | 2551 [2330–2620] | +7.23% |
| A/B BA | 2474 [2303–2598] | 2430 [2272–2600] | −1.78% |

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 -timeout=90s ./cmd/benchnoise
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/benchnoise
out=$(mktemp -d)
GOMAXPROCS=1 go run ./cmd/benchnoise "$out/logs"
d=cmd/benchnoise/testdata
for pair in control-AB control-BA compare-AB compare-BA; do
  go run ./cmd/benchdiff "$d/$pair-A.txt" "$d/$pair-B.txt"
done
```

## G59 · Benchmark Setup Trap · 2026-12-28

Stacked on [G58 #60](https://github.com/babyplug/GoScope/pull/60) at 49dd4d2294df5c7cec59aa3101699ba711ac9312. Verified parent tree a881b2d0f51c0156791b8919dc1317974facf1a7. [Thai guide, alternating schedule and all 12 benchmark rows](docs/G59-benchmark-setup-trap.md)

Both paths sum shortages for 8,192 synthetic SKUs to 54,345 units. BuildAndScan creates a fresh snapshot per op. ScanOnly creates one per sub-benchmark invocation before ResetTimer. Both stop timing before checking the final total.

Go 1.24.4 linux/amd64, AMD EPYC 9V74, GOMAXPROCS=1. Six samples per method in separate processes, alternating AB/BA pairs, 200 ms target. Allocation metrics were constant within each method. The two scopes measure different work around the same scan.

| Scope | Median ns/op [min–max] | B/op | allocs/op |
|---|---:|---:|---:|
| BuildAndScan | 28,146.5 [26,172–35,902] | 131,072 | 1 |
| ScanOnly | 5,115.5 [4,716–5,574] | 0 | 0 |

Passed tests, vet and race ×3 across 59 packages plus focused shuffle and race stress. Normal and race demos matched. G01–G51 HTML handbook unchanged.

```sh
go run ./cmd/benchsetup
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 ./cmd/benchsetup
go test -race -shuffle=on -count=20 -cpu=1,4 ./cmd/benchsetup
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkReplenish$' -benchmem -benchtime=200ms -count=6 ./cmd/benchsetup
```

## G60 · Allocation Budget · 2026-12-28

Stacked on [G59 #61](https://github.com/babyplug/GoScope/pull/61) at 4fa7d455873b26100f1e26267872eaf3bdd76e5f. Verified parent tree 8c3f4adb5fa626cffc5aae7b0d7af51d6992563e. [Thai guide with CI example](docs/G60-allocation-budget.md)

Both paths return the same 128 ordered IDs from 256 synthetic SKUs. Fixture creation and verification stay outside testing.AllocsPerRun (one warm-up, 100 measured calls, P=1). Go 1.24.4 linux/amd64 on AMD EPYC 9V74. The inclusive ceiling allows one allocation above the preallocated baseline. TestExpectedRegressionRejected requires the budget error when reservation is removed. No timing or byte budget.

```text
go1.24.4 linux/amd64 rows=256 matches=128 identical=true runs=100 ceiling=2
baseline allocs/op=1 headroom=+1
regression allocs/op=8 headroom=-6
expected rejection: allocation budget exceeded: 8 > 2
```

Passed tests, vet and race ×3 across 60 packages plus focused shuffle and race stress. No budget checks skipped. Normal and race demo outputs matched. G01–G51 HTML handbook unchanged.

```sh
go run ./cmd/allocbudget
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=100 ./cmd/allocbudget
go test -race -shuffle=on -count=20 -cpu=1,4 ./cmd/allocbudget
```

## G61 · Heap Profile Detective · 2026-12-28

Stacked on [G60 #62](https://github.com/babyplug/GoScope/pull/62) at d79456f5dd500d8f861598fa2b620437aeea418e. Verified parent tree 838d92f10a3510ef9ae37ed2ec843f0b08c3d025. [Thai guide with top, list and raw evidence](docs/G61-heap-profile-detective.md)

Go 1.24.4 linux/amd64, GOMAXPROCS=1, MemProfileRate=1. One heap profile after two forced GCs with the cache kept alive through capture.

- Requested payloads were 4,096 temporary 8 KiB buffers and 32 retained 128 KiB pages. Checksum 522240.
- Measured alloc_space flat for main.scratch was 33,554,560 B at line 24. Raw showed 33,554,432 B of buffers plus 16 B and 112 B on that stack, all with zero inuse_space.
- Measured main.cache flat was 4,195,200 B in both views, including 896 B at line 40 and 4,194,304 B at line 42. It accounted for 99.15% of profile inuse_space. These are process heap profile observations, distinct from RSS and peak memory.
- Passed test, vet and race ×3 across 61 packages and focused shuffle/race tests. Kept the G01–G51 HTML handbook unchanged.

```sh
out=$(mktemp -d)
go build -o "$out/lab" ./cmd/heapdetective
GOMAXPROCS=1 GODEBUG=memprofilerate=1 "$out/lab" "$out/heap.pprof"
for metric in alloc_space inuse_space; do
  go tool pprof -sample_index="$metric" -unit=bytes -top "$out/lab" "$out/heap.pprof"
  go tool pprof -sample_index="$metric" -unit=bytes -list='main\.(scratch|cache)$' "$out/lab" "$out/heap.pprof"
done
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=10 ./cmd/heapdetective
go test -race -shuffle=on -count=5 ./cmd/heapdetective
```

## G62 · Goroutine Stack Groups · 2026-12-28

Stacked on [G61 #63](https://github.com/babyplug/GoScope/pull/63) at f08045a3df8c299bb0642426b0aece2792c876aa. Verified parent tree c49eafdfce9f1ce5bd411524433bf8ee0a7726fc. [Thai walkthrough](docs/G62-goroutine-stack-groups.md)

Go 1.24.4 linux/amd64. Captured runtime.Stack with all=true and grouped by wait state and named top frame. The two result senders remained blocked after all four job receivers finished. Draining both results joined all six workers. Full buffers retry up to 1 MiB before returning an error. Tests cover fixture parsing, real snapshots, truncation and cleanup on failure.

```text
phase waitForJob[chan receive] sendResult[chan send]
before 0 0
waiting 4 2
jobs-drained 0 2
after 0 0
joined=6/6
```

Test, vet and race ×3 passed across 62 packages. Focused shuffle and race stress passed. Normal and race demos matched. G01–G51 HTML handbook unchanged.

```sh
go run ./cmd/stackgroups
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -shuffle=on -count=50 -cpu=1,4 -timeout=60s ./cmd/stackgroups
go test -race -shuffle=on -count=10 -cpu=1,4 -timeout=60s ./cmd/stackgroups
```
