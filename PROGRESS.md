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
