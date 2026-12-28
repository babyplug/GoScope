# GoScope

[คู่มือภาษาไทย G01–G51 แบบออฟไลน์](docs/GoScope-Handbook.html) · เลือก Download raw file แล้วเปิดไฟล์ HTML ในเบราว์เซอร์เพื่ออ่านคำอธิบาย โค้ด ผลทดลอง และแบบฝึกหัดได้โดยไม่ต้องต่ออินเทอร์เน็ต

## G01 · Struct Layout Explorer

ลองทายก่อนรัน ถ้า `bool` และ `byte` ใช้ตัวละ 1 ไบต์ ส่วน `int64` ใช้ 8 ไบต์ ทั้งสองแบบจะใช้พื้นที่แค่ 10 ไบต์เท่ากันไหม ถ้าเก็บหนึ่งล้านรายการ การย้าย Count ขึ้นมาจะประหยัดได้เท่าไร?

| แบบ | ฟิลด์แรก | ฟิลด์ที่สอง | ฟิลด์สุดท้าย |
|---|---|---|---|
| original | Flag bool | Count int64 | ID byte |
| reordered | Count int64 | Flag bool | ID byte |

### วิธีทดลอง

ใช้ Go 1.22 ขึ้นไป เปิดเทอร์มินัลที่โฟลเดอร์ซึ่งมี go.mod ใช้เฉพาะ standard library

```sh
go version
go run ./cmd/layout
```

อ่าน GOARCH และเวอร์ชัน Go ที่บรรทัดแรก เพราะผลอาจต่างกันตามสถาปัตยกรรมและคอมไพเลอร์ โปรแกรมอ่านตำแหน่งจริงจาก `reflect.Type` โดย `byte` แสดงเป็น `uint8` เพราะเป็นชื่อเรียกของชนิดเดียวกัน

- Offset คือระยะจากต้น struct ถึงต้นฟิลด์ หน่วยเป็นไบต์
- Size คือขนาดฟิลด์ ส่วน Alignment บอกว่าตำแหน่งเริ่มต้องหารด้วยเลขใดลงตัว
- Padding before คือช่องว่างจากจุดสิ้นสุดของฟิลด์ก่อนหน้าถึง Offset ปัจจุบัน รวมกันได้ internal padding
- Tail padding คือพื้นที่หลังฟิลด์สุดท้ายจนถึงขนาดเต็มของ struct เพื่อให้สมาชิกถัดไปในอาร์เรย์เริ่มตรงแนว

### เฉลยสำหรับเครื่องที่จัดแนวแบบตัวอย่าง

เมื่อ Count และ struct ต้องเริ่มตรงแนว 8 ไบต์ และได้ offset ตามตารางนี้ จะเห็นผลดังนี้

| แบบ | Offset ตามลำดับฟิลด์ | ข้อมูล + ช่องว่างภายใน + ท้าย | หนึ่งล้านรายการ |
|---|---|---|---|
| original | 0, 8, 16 | 10 + 7 + 7 = 24 ไบต์ | 24,000,000 ไบต์ |
| reordered | 0, 8, 9 | 10 + 0 + 6 = 16 ไบต์ | 16,000,000 ไบต์ |

แบบแรก Flag อยู่ที่ไบต์ 0 จึงต้องเว้นไบต์ 1–7 ก่อนวาง Count ที่ไบต์ 8–15 เมื่อวาง ID ที่ไบต์ 16 แล้วต้องเติมอีก 7 ไบต์จึงครบ 24 ไบต์

พอย้าย Count มาไว้ที่ไบต์ 0–7 วาง Flag กับ ID ต่อกันได้ทันที แล้วเติมท้าย 6 ไบต์จนครบ 16 ไบต์ จึงประหยัด 8 ไบต์ต่อรายการ หรือ 8,000,000 ไบต์สำหรับหนึ่งล้านรายการในอาร์เรย์ ตัวเลขนี้คำนวณจากขนาดสมาชิก ไม่รวมค่าใช้จ่ายของ allocator หรือ slice header และไม่ได้จองหน่วยความจำหนึ่งล้านรายการจริง

ถ้า Count ต้องจัดแนวเพียง 4 ไบต์ ให้ลองไล่ Offset ใหม่โดยเริ่มที่ 0 แล้วเทียบกับผลบนเครื่องนั้น

### ตรวจสอบ

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
```

การทดสอบตรวจผลรวมขนาดฟิลด์และ padding กับ Type.Size() ทั้งสองแบบ และเทียบยอดรวมกับขนาดชนิดอาร์เรย์ที่สร้างผ่าน reflect.ArrayOf ส่วนการตรวจ race ต้องใช้แพลตฟอร์มที่รองรับและเปิด cgo

## G02 · Slice Allocation Lab

ลองทายก่อนรัน ถ้าเพิ่มจำนวนเต็ม 16 ตัวทีละตัว ทั้งสองวิธีเริ่มด้วย len เท่าไร และ cap เปลี่ยนกี่ครั้ง ถ้าไม่เพิ่มเลยจะมีการจอง heap หรือเปล่า?

```sh
go run ./cmd/slices -n 16
go run ./cmd/slices -n 0
go run ./cmd/slices -n 1024
```

ค่าเริ่มต้นคือ 16 ตัว เลือกได้ตั้งแต่ 0 ถึง 10,000 เพื่อจำกัดความยาวของตาราง แถว initial แสดงสถานะก่อนเริ่ม แถวถัดไปแสดง len และ cap หลัง append ทีละตัว คอลัมน์ change ระบุความจุเดิมและใหม่เฉพาะตอนที่เปลี่ยน จำนวนครั้งที่เปลี่ยนจึงไม่นับการจองครั้งแรก

- `var values []int` เริ่มด้วย len และ cap เท่ากับ 0 เมื่อพื้นที่ไม่พอ append ต้องหาอาร์เรย์ใหม่และคัดลอกสมาชิกเดิม อัตราการเพิ่ม cap อาจเปลี่ยนตามขนาดข้อมูลและเวอร์ชัน Go
- `make([]int, 0, n)` เริ่มด้วย len เท่ากับ 0 และ cap เท่ากับ n จึงใส่ครบ n ตัวได้โดยไม่ต้องขยาย แต่ถ้าประเมินสูงเกินไป พื้นที่ที่จองไว้บางส่วนอาจไม่ได้ใช้
- ทั้งคู่สร้างค่า 0 ถึง n−1 ตามลำดับ โปรแกรมใช้ slices.Equal ตรวจสมาชิก เมื่อ n เป็น 0 ทั้งคู่ไม่มีสมาชิก แม้แบบแรกเป็น nil ส่วนแบบที่สองเป็น slice ว่างที่ไม่ใช่ nil

### วัดต้นทุนต่อการสร้างหนึ่งชุด

```sh
go version
go env GOOS GOARCH
go test -run '^$' -bench . -benchmem -count=5 ./...
```

หนึ่ง op คือการสร้าง slice ใหม่พร้อม append ครบทั้งชุด อ่าน ns/op เป็นเวลาเฉลี่ยต่อชุด B/op เป็นจำนวนไบต์ที่จัดสรรบน heap สะสมต่อชุด และ allocs/op เป็นจำนวนครั้งที่จัดสรรบน heap ต่อชุด จึงอาจเห็น B/op มากกว่าขนาดข้อมูลสุดท้าย

benchmark ปิดการเก็บประวัติและไม่พิมพ์ตาราง แต่ยังมีการตรวจว่าเปิดเก็บประวัติหรือไม่ ทุกครั้งที่สร้างเสร็จจะเก็บ slice ลงตัวแปรระดับแพ็กเกจเพื่อให้ compiler ตัดงานทิ้งไม่ได้ วิธีนี้ทำให้ผลลัพธ์ออกนอกฟังก์ชัน โค้ดที่ใช้ slice ภายในฟังก์ชันอย่างเดียวอาจมีจำนวน allocation ต่างออกไป โดยเฉพาะกรณี n เป็น 0 เวลาที่เห็นรวมต้นทุนเรียกฟังก์ชันและเก็บผลด้วย

ดูค่าทั้งห้ารอบใน [PROGRESS.md](PROGRESS.md) แล้วลองเทียบกับเครื่องของคุณ CPU ภาระงาน GC เวอร์ชัน Go และขนาด int บนแต่ละสถาปัตยกรรมมีผลต่อการวัด เลือกจองล่วงหน้าเมื่อรู้ขนาดค่อนข้างแน่นอน แล้ววัดซ้ำกับข้อมูลที่ใช้งานจริง

## G03 · Cancellation & Goroutine Leak Lab

ลองทายก่อนรัน ถ้า producer ต้องส่ง 1, 2, 3 ผ่าน channel ที่ไม่มี buffer แต่ consumer รับเพียง 1 แล้วหยุด การเรียก `cancel()` จะช่วยให้คำสั่ง `values <- 2` จบได้เองไหม ใครต้องรับผิดชอบรอให้ producer จบ?

```sh
go run ./cmd/cancel
```

| รูปแบบ | เมื่อไม่มีคนรับรายการที่ 2 | ผลหลังรอ producer จบ |
|---|---|---|
| ส่งตรง | ต้องมีผู้รับ ฝั่ง cleanup จึงรับ 2 และ 3 ทิ้ง | ส่งครบ 3 ค่า ไม่มี error |
| ส่งผ่าน select ที่ฟัง ctx.Done() | เมื่อยกเลิก context จะออกได้โดยไม่มีใครรับเพิ่ม | ส่ง 1 ค่า แล้วจบด้วย context canceled |

**ทำไมคำสั่งส่งจึงค้าง** การส่งบน unbuffered channel ต้องจับคู่กับผู้รับ ถ้า consumer หยุดอ่านและไม่มีทางออกอื่น producer จะรอไปเรื่อย ๆ แม้ฟังก์ชันที่สร้างมันจะคืนค่าไปแล้ว ในตัวอย่างนี้การเริ่มรับทิ้งผ่าน drainAndJoin เป็นสัญญาณให้การส่งตรงเดินต่อได้ การรับทิ้งเหมาะกับงานที่รู้ว่าส่งจบแน่นอนอย่างตัวอย่าง 3 ค่านี้

**จังหวะที่ใช้ตรวจ** ก่อนส่งรายการที่ 2 ตัวอย่างลองส่งด้วย select ที่มี default ถ้ายังไม่มีผู้รับ producer จะปิด blocked เพื่อแจ้งผล แล้วจึงเข้าสู่การส่งจริง ฝั่งทดลองรอสัญญาณนี้ก่อนเรียก cancel จึงรู้ว่าการลองส่งไม่สำเร็จ โดยไม่ต้องเดาเวลาหรืออ้างว่า runtime จอด goroutine ไปแล้ว ถ้ามีผู้รับพร้อมตั้งแต่ตอนลองส่ง ค่านั้นจะส่งเพียงครั้งเดียว

**การยกเลิกและเจ้าของ channel** ฝั่งที่สร้าง context เป็นผู้เรียก cancel ส่วน producer เป็นผู้ส่งและปิด values แล้วจึงปิด done เป็นขั้นตอนสุดท้าย ผู้เรียกรอ done ก่อนอ่าน sent และ err การปิด values จากฝั่งผู้รับระหว่างที่ยังมีคนส่งอาจทำให้ panic ได้ ถ้าใน select ทั้งการส่งและการยกเลิกพร้อมกัน Go อาจเลือกได้ทั้งคู่ ในการทดลองยกเลิกนี้ไม่มีผู้รับเพิ่มจนกว่า producer จะจบ

**ทำไมไม่นับ goroutine อย่างเดียว** runtime.NumGoroutine บอกจำนวนรวม ณ ขณะหนึ่ง งานอื่นอาจจบพอดีกับตอนที่งานของเราค้างอยู่ จึงต้องตรวจสัญญาณจบของ producer แต่ละตัวโดยตรง ชุดทดสอบลงทะเบียน t.Cleanup ก่อนตรวจผลเพื่อยกเลิก รับค่าที่เหลือทิ้ง และรอ done แม้หยุดด้วย t.Fatal

```sh
go test -v -count=1 ./cmd/cancel
go test -race -shuffle=on -count=100 -timeout=60s ./cmd/cancel
```

กรณี deadline ไม่มีคนรับตั้งแต่แรกและรอให้ context หมดเวลาจริง ตรวจว่าได้ context.DeadlineExceeded ส่วนกรณียกเลิกเองจะได้ context.Canceled กรณีปกติต้องรับครบ 1, 2, 3 ตามลำดับทั้งสองแบบ

## G04 · Mutex, Atomic & Channel Benchmark

ลองทายก่อนรัน เมื่อ goroutine 8 ตัวช่วยกันเพิ่มเลข **ตัวเดียว** รวม 10,000 ครั้ง ถ้าเปลี่ยน GOMAXPROCS จาก 1 เป็น 4 จะนับได้เร็วขึ้นทุกวิธีไหม แล้วถ้าผู้ส่งใส่ข้อมูลลง channel ครบแล้ว เราอ่านยอดสุดท้ายได้ทันทีหรือยัง?

```sh
go run ./cmd/counter
go run ./cmd/counter -n 10003
```

ค่า n คือยอดรวมทั้งชุด โปรแกรมแบ่งงานให้ผู้เขียน 8 ตัว ถ้าหารไม่ลงตัวจะให้ผู้เขียนกลุ่มแรกทำเพิ่มคนละหนึ่งครั้ง ทุกคนแจ้งว่าพร้อมแล้วรอสัญญาณเริ่มเดียวกัน การเปิดทางให้เริ่มพร้อมกันไม่ได้รับประกันว่า CPU จะรันทุก goroutine ในเวลาเดียวกัน

- **Mutex** ผู้เขียนล็อกก่อนเพิ่มค่าแล้วปลดล็อกทุกครั้ง ถ้าหลายคนต้องใช้ล็อกเดียวกันจะต้องรอคิวกัน สามารถขยายขอบเขตล็อกให้ครอบคลุมหลายค่าที่ต้องแก้พร้อมกันได้
- **Atomic** ใช้ atomic.Int64.Add(1) เพื่อเพิ่มค่าเดียวในหนึ่งปฏิบัติการ เมื่อหลายคอร์เขียนตำแหน่งเดียวกันก็ยังมีต้นทุนประสานข้อมูลระหว่างแคช การเพิ่มแบบ atomic ไม่ได้ทำให้การแก้หลายค่ารวมกันเป็นธุรกรรมเดียว
- **Channel** ผู้เขียนส่งสัญญาณครั้งละหนึ่งรายการผ่าน channel ที่มี buffer 64 ช่อง มี goroutine เพิ่มอีกหนึ่งตัวเป็นเจ้าของ counter เพียงคนเดียว ผู้ส่งเสร็จแล้วอาจยังมีรายการค้างใน buffer ตัวควบคุมจึงรอผู้ส่งครบ ปิด channel แล้วรอเจ้าของอ่านจนหมดและจบการทำงานก่อนตรวจยอด

### วิธีวัดซ้ำ

```sh
go version
go env GOOS GOARCH
go test -count=1 ./...
go vet ./...
go test -race -count=3 ./...
go test -run '^$' -bench '^BenchmarkCounter$' -benchmem -benchtime=300ms -count=5 -timeout=2m ./cmd/counter
```

หนึ่ง op คือหนึ่งชุด 10,000 ครั้งเท่ากันทุกวิธี แม้จำนวนชุดที่ Go เลือกรันเพื่อวัดเวลาอาจต่างกัน ค่า ns/op, B/op และ allocs/op คิดต่อชุด ส่วน inc/s คือจำนวนครั้งที่เพิ่มสำเร็จต่อวินาที ตัวอย่างเช่น 200,000 ns/op เท่ากับ 50 ล้านครั้งต่อวินาที

เวลารวมการสร้างตัวนับและโครงสร้างประสานงาน การสร้าง goroutine การรอสัญญาณเริ่ม การเรียกฟังก์ชันเพิ่มค่า การล็อกหรือสื่อสาร การรอทุกตัวจบ และการตรวจยอด ไม่มีการพิมพ์ผลระหว่างจับเวลา ตั้ง GOMAXPROCS ก่อนเริ่มวัดแต่ละกรณีและคืนค่าเดิมหลังหยุดเวลา อ่าน P1, P2, P4 ในชื่อการทดสอบเป็นค่าที่ใช้จริงระหว่างวัด เลขต่อท้ายชื่อที่ Go แสดงอาจเป็นค่าเริ่มต้นของโปรแกรมทดสอบ

ดูผลทั้งห้ารอบใน [PROGRESS.md](PROGRESS.md) การวัดนี้แยกจากการตรวจ race และใช้ตัวนับเดียวที่มีการแข่งขันสูง ผลขึ้นกับ CPU ภาระเครื่อง Go เวอร์ชันที่ใช้ จำนวนผู้เขียน ขนาด buffer และงานที่ทำระหว่างเพิ่มค่า ลองพิจารณาว่างานจริงต้องรักษาความสัมพันธ์ของหลายค่า หรือส่งงานให้เจ้าของข้อมูลจัดการด้วยหรือไม่ก่อนเลือกวิธี

## G05 · GC & Heap Retention Lab

ลองทายก่อนรัน ถ้าคุณอ่านข้อมูล 8 MiB แต่เก็บไว้แค่ 64 ไบต์ และทั้งสองวิธีมี len กับ cap เท่ากับ 64 หลัง GC จะเหลือข้อมูลบน heap ใกล้เคียงกันไหม?

```sh
go version
go env GOOS GOARCH
go run ./cmd/retention
```

โปรแกรมแม่เรียกโปรเซสลูกทีละตัวและรอให้จบก่อนเริ่มตัวถัดไป แต่ละตัวมีเวลาไม่เกิน 30 วินาที ทั้งคู่สร้างบัฟเฟอร์ 8 MiB ของตัวเองและเติมข้อมูลแบบเดียวกัน โปรแกรมแม่ตรวจว่าข้อมูลที่เก็บไว้ตรงกันครบ 64 ไบต์

- **slice** เก็บ `buf[:64:64]` การกำหนด cap จำกัดขอบเขตที่ขยาย slice ได้ แต่ยังอ้างถึงอาร์เรย์เดิม GC จึงยังเก็บอาร์เรย์ทั้งก้อนเอาไว้
- **copy** สร้าง `make([]byte, 64)` แล้วคัดลอก 64 ไบต์แรก เมื่อฟังก์ชันสร้างข้อมูลคืนค่า จะเหลือเพียงผลลัพธ์ที่มีอาร์เรย์ของตัวเอง บัฟเฟอร์ใหญ่จึงถูกเก็บคืนได้ วิธีนี้มีต้นทุนจัดสรรและคัดลอกเพิ่มเติม

แต่ละโปรเซสเรียก GC แล้วอ่าน HeapAlloc เป็น before จากนั้นสร้างข้อมูล เก็บผลลัพธ์ บังคับ GC สองรอบเพื่อให้การบันทึกการคืนหน่วยความจำใน profile มีเวลาตามทัน แล้วอ่าน after ค่า delta คือ after ลบ before ของโปรเซสนั้น หน่วยเป็นไบต์ โปรแกรมเรียก runtime.KeepAlive หลังวัดและเขียน profile เสร็จ เพื่อให้ผลลัพธ์ยังมีชีวิตตลอดช่วงที่สนใจ

### อ่าน heap profile ด้วย pprof

รันจากโฟลเดอร์ go.mod เลือกโฟลเดอร์ผลลัพธ์ใหม่ทุกครั้ง โปรแกรมจะไม่เขียนทับไฟล์เดิม

```sh
go build -o retention ./cmd/retention
./retention -profiles profiles-g05
go tool pprof -top -unit=bytes -sample_index=inuse_space ./retention profiles-g05/slice.pprof
go tool pprof -top -unit=bytes -sample_index=inuse_space ./retention profiles-g05/copy.pprof
go tool pprof -top -unit=bytes -sample_index=alloc_space ./retention profiles-g05/slice.pprof
go tool pprof -top -unit=bytes -sample_index=alloc_space ./retention profiles-g05/copy.pprof
```

ดูบรรทัด main.create ซึ่งเป็นจุดสร้างบัฟเฟอร์ใหญ่ ใน alloc_space จะเห็นปริมาณที่เคยจัดสรรสะสม รวมส่วนที่คืนไปแล้ว ส่วน inuse_space แสดงปริมาณที่ยังใช้อยู่ตามข้อมูลที่เก็บได้ ดังนั้นบัฟเฟอร์ 8 MiB อาจปรากฏใน alloc_space ทั้งสองวิธี แต่เหลือใน inuse_space เฉพาะฝั่ง slice

Heap profile ใช้การสุ่มตัวอย่าง การจัดสรรเล็ก ๆ อย่าง 64 ไบต์อาจไม่ปรากฏเลย ส่วน HeapAlloc รวมออบเจ็กต์อื่นของ Go ในโปรเซสด้วย ค่า delta จึงผันผวนตาม runtime เวอร์ชัน Go และจังหวะ GC อย่าตั้งเกณฑ์ว่าต้องต่างกัน 8 MiB พอดี การคืนพื้นที่ให้ Go ใช้ซ้ำไม่ได้แปลว่า RSS ที่ระบบปฏิบัติการรายงานจะลดลงทันที ดูผลการทดลองห้ารอบและผล pprof ใน [PROGRESS.md](PROGRESS.md)

## G06 · False Sharing Lab

แยกตัวนับให้แต่ละ worker แล้ว ยังต้องเว้นระยะอีกไหม? [ลองรัน `cmd/sharing` และเทียบความเร็วกับพื้นที่ที่ใช้](docs/G06-false-sharing.md)

## G07 · Go Scheduler Lab

ถ้า GOMAXPROCS เท่ากับ 1 การเพิ่ม worker ยังช่วยให้งานเสร็จเร็วขึ้นได้ไหม? [ทดลองกับงานคำนวณและงานที่ต้องรอใน `cmd/scheduler`](docs/G07-go-scheduler.md)

## G08 · Worker Pool & Backpressure Lab

ถ้า worker ทั้ง 4 ตัวไม่ว่าง ควรรอหรือปฏิเสธทันที? [ลองเปลี่ยนขนาดคิวใน `cmd/backpressure` แล้วอ่าน p95 คู่กับจำนวนงานที่สำเร็จ](docs/G08-backpressure.md)

## G09 · SQL Connection Pool Lab

คำขอหมดเวลาก่อนถึง driver ได้ไหม? [แยกเวลารอ connection ออกจากเวลา ExecContext ใน `cmd/sqlpool`](docs/G09-sqlpool.md) ด้วย driver จำลองในเครื่อง โดยไม่ต้องติดตั้งฐานข้อมูล

## G10 · HTTP Connection Reuse Lab

สร้าง `http.Client` ใหม่ทุกครั้งแล้วต้องเปิด TCP ใหม่ด้วยไหม? [ลองนับ connection จากทั้ง client และ server ใน `cmd/httpconn`](docs/G10-httpconn.md)

## G11 · Execution Trace Lab

เมื่อ producer ส่งงานช้า จุดที่รออยู่ตรงไหน? [ลองย้ายเวลาหน่วงระหว่าง worker กับ collector แล้วอ่าน trace ของ `cmd/tracepipe`](docs/G11-tracepipe.md)

## G12 · Escape Analysis Lab

คืน `*Record` แล้วต้องจอง heap ทุกครั้งไหม? [เทียบการคืนค่า การอ่าน pointer ทันที และการเก็บ pointer ข้ามรอบใน `cmd/escape`](docs/G12-escape.md)

## G13 · Cache Locality Lab

ถ้าอ่านเฉพาะ `Count` จากหนึ่งล้านรายการ การจัดฟิลด์ใหม่กับการแยกคอลัมน์ให้ผลต่างกันแค่ไหน? [ลองรัน `cmd/scan` แล้วเทียบกับการอ่านครบสามฟิลด์](docs/G13-cache-locality.md)

## G14 · Buffer Reuse Lab

ถ้ามีงาน 1 MiB แทรกทุก 100 ครั้ง ควรคืนบัฟเฟอร์ใหญ่ให้ `sync.Pool` ไหม? [ลองเปรียบเทียบสามวิธีใน `cmd/bufferpool` และตรวจว่าผลลัพธ์เดิมยังอ่านได้หลังคืนบัฟเฟอร์](docs/G14-buffer-reuse.md)

## G15 · GC Tuning Lab

ถ้าปริมาณข้อมูลที่ยังใช้งานเท่าเดิม การเปลี่ยน GOGC มีผลต่อจำนวนรอบ GC และพื้นที่ heap อย่างไร? [ลองวัดด้วย `cmd/gctune` โดยคง GOMEMLIMIT ไว้เท่ากัน](docs/G15-gc-tuning.md)

## G16 · CPU Profiling Lab

ฟังก์ชันที่มีเวลา cumulative สูงสุดควรแก้ก่อนเสมอไหม? [ใช้ pprof ไล่จากฟังก์ชันถึงบรรทัดที่ parse รายงานซ้ำใน `cmd/cpuprof`](docs/G16-cpu-profiling.md)

## G17 · Benchmark Comparison CLI

ถ้ารันโค้ดเดิมสองครั้งแล้ว median ลดลง 7% เราควรสรุปอย่างไร? [ใช้ `cmd/benchdiff` เทียบผล G02 และ G04 พร้อมดูจำนวนตัวอย่าง ช่วงค่า และสภาพแวดล้อม](docs/G17-benchmark-comparison.md)

## G18 · Cache Stampede Lab

ถ้า 1,000 คำขอเจอ cache ว่างพร้อมกัน แล้ว 100 คนเลิกรอ จะเหลืองานที่ origin กี่ครั้ง? [ทดลองรวมคำขอตาม SKU และแยกวัด p95 ด้วย `cmd/stampede`](docs/G18-cache-stampede.md)

## G19 · Retry Amplification

ถ้า gateway, service และ client ลองได้ชั้นละ 3 ครั้ง คำขอเดียวจะถึงปลายทาง 9 หรือ 27 ครั้ง? [ทดลองย้าย retry ไปไว้ที่ client แล้วเลือกครั้งที่ปลายทางฟื้นด้วย `cmd/retry`](docs/G19-retry-amplification.md)

## G20 · Deadline Budget

ถ้า stock ใช้ไป 250 จาก 300 ms แล้ว price ได้เวลาใหม่อีก 300 ms ใครยังทำงานอยู่ตอนผู้เรียกเลิกรอ? [ลองส่ง deadline ต่อและจำกัดเวลารายขั้นด้วย `cmd/deadline`](docs/G20-deadline-budget.md)

## G21 · Fan-out Tail Latency

เมื่อรอครบ 50 ปลายทาง ทำไม p99 เท่ากันแต่จำนวนคำขอที่ช้าอาจต่างกันกว่า 30 เท่า? [ลองจัดช่วงช้าให้ตรงกันด้วย `cmd/fanout`](docs/G21-fanout-tail-latency.md)

## G22 · Hedged Reads

ถ้า replica แรกยังไม่ตอบใน 8 ms การส่งคำขอสำรองช่วยลด p99 เท่าไร และเพิ่มงานให้ระบบกี่ครั้ง? [ลองรับผลสำเร็จแรกและยกเลิกงานที่เหลือด้วย `cmd/hedge`](docs/G22-hedged-reads.md)

## G23 · Coordinated Omission

ทำไม server หยุด 500 ms แต่รายงาน p99 ได้แค่ 5 ms? [ตาม ID ที่หายจากรอบส่งและเทียบเวลารอคิวด้วย `cmd/omission`](docs/G23-coordinated-omission.md)

## G24 · HTTP Phase Timing

ถ้า HTTP ใช้เวลา 25 ms เหมือนกัน จะรู้ได้อย่างไรว่ารอ connection รอไบต์แรก หรืออ่าน body อยู่? [แยกช่วงด้วย `httptrace` ใน `cmd/httpphase`](docs/G24-http-phase-timing.md)

## G25 · Slow Reader

ถ้า client อ่านไปแค่ 20 KiB ทำไม server จึงเขียนได้เกิน 100 KiB และตอนปิด client ยังมี handler ทำงานอยู่? [ทดลองเปลี่ยน chunk และ write deadline ด้วย `cmd/slowreader`](docs/G25-slow-reader.md)

## G26 · Circuit Breaker

เมื่อครบเวลาพักแล้วมี 4 คำขอเข้ามาพร้อมกัน จะยอมให้กี่คำขอไปทดสอบปลายทาง? [ปรับโควตา probe และตามผลที่กลับมาช้าด้วย `cmd/breaker`](docs/G26-circuit-breaker.md)

## G27 · Micro-batching

ถ้ารวมคำขอราคาได้ครั้งละ 32 รายการ คนแรกต้องรอนานแค่ไหนเมื่อคำขอเข้ามาห่างกัน? [เทียบโหลดบางกับโหลดหนาและตามผลด้วย request ID ใน `cmd/batch`](docs/G27-micro-batching.md)

## G28 · Lock Contention Profiles

ทำไม `Unlock` จึงติดอันดับแรกทั้งที่คนรอเรียก `Lock`? [ย้ายงานกรองพิกเซลออกจาก mutex แล้วเทียบโปรไฟล์ผู้ถือกับผู้รอใน `cmd/contention`](docs/G28-lock-contention.md)

## G29 · Read-mostly Config

ถ้าเปลี่ยนโควตาระหว่าง request จะป้องกันการใช้เพดานเก่าคู่กับเวอร์ชันใหม่ได้อย่างไร? [ลองสลับ config ระหว่างที่มีคนอ่าน แล้วเทียบ RWMutex กับ atomic.Pointer ใน `cmd/readconfig`](docs/G29-read-mostly-config.md)

## G30 · Sharded Map

ถ้าแบ่ง map เป็น 64 ส่วน แต่ 3 ใน 4 คำสั่งเจาะจงคีย์เดียว จะกระจายงานได้แค่ไหน? [เทียบ throughput และสัดส่วนงานของ shard ที่รับงานมากที่สุดใน `cmd/shardmap`](docs/G30-sharded-map.md)

## G31 · Channel Ownership

ส่ง `order-01` ผ่าน channel แล้วผู้รับยืนยันว่ารับแล้ว ทำไมยังอ่านได้ `order-02` แม้ไม่มี data race? [ลองส่ง slice เดิมเทียบกับสำเนาใน `cmd/ownership`](docs/G31-channel-ownership.md)

## G32 · Select and Cancellation

ถ้า `ctx.Done()` กับคิวงานพร้อมกัน เขียน case ยกเลิกไว้ก่อนจะช่วยไหม? [ลองนับงานที่ทำหลังยกเลิก เมื่อเช็ก context ก่อนเข้า select ใน `cmd/selectcancel`](docs/G32-select-cancellation.md)

## G33 · Ordered Parallel Map

ถ้างานชิ้นแรกยังไม่เสร็จ แต่ชิ้นอื่นเสร็จหมดแล้ว ผู้รับจะได้ผลแรกเมื่อไร? [เทียบการส่งทันทีและการพักผลไว้เรียงตามตำแหน่งใน `cmd/orderedmap`](docs/G33-ordered-parallel-map.md)

## G34 · Weighted Semaphore

ถ้ามีทรัพยากรว่าง 7 หน่วย แต่งานหัวคิวต้องใช้ 8 หน่วย ควรให้งานเล็กแซงไหม? [ลองเทียบเวลารอของงานใหญ่กับทรัพยากรที่ว่างใน `cmd/weighted`](docs/G34-weighted-semaphore.md)

## G35 · Once on Failure

ถ้าโหลด config ครั้งแรกพลาดแล้วแหล่งข้อมูลกลับมาทำงาน คนถัดไปจะได้อะไร? [เทียบ sync.Once กับตัวโหลดที่รวมคำขอและลองใหม่ได้ใน `cmd/oncefailure`](docs/G35-once-on-failure.md)

## G36 · Pipeline Shutdown

ถ้า worker ตรงกลางพลาด ขณะที่ producer ยังส่งงานอยู่ ใครต้องปิด channel และผู้เรียกจะเห็น error ใด? [ติดตามการหยุดงานทั้ง 9 goroutine ใน `cmd/shutdown`](docs/G36-pipeline-shutdown.md)

## G37 · Deadlock Replay

ถ้างานหนึ่งถือ A แล้วรอ B ส่วนอีกงานถือ B แล้วรอ A เราจะยืนยันวงจรนี้ได้อย่างไรโดยไม่ต้องเดาจากเวลาที่ค้าง? [ดูเหตุการณ์จากโปรเซสลูกและลองแก้ด้วยลำดับล็อกเดียวกันใน `cmd/deadlock`](docs/G37-deadlock-replay.md)

## G38 · Slice vs Map Lookup

ถ้ามีรายการ SKU อยู่แล้ว ต้องค้นกี่ครั้งจึงคุ้มกับการสร้างดัชนี? [เทียบ linear scan, binary search และ map ตามขนาดข้อมูลและสัดส่วนที่ค้นพบใน `cmd/skulookup`](docs/G38-slice-vs-map.md)

## G39 · Composite Keys

คู่ร้านและสินค้า `(1,23)` กับ `(12,3)` อาจกลายเป็นคีย์เดียวกันได้อย่างไร? [เทียบ struct กับ string ทั้งแบบเตรียมคีย์ไว้และสร้างเมื่อค้นใน `cmd/composite`](docs/G39-composite-keys.md)

## G40 · Sparse vs Dense Sets

ถ้ามีผู้ได้รับสิทธิ์ 4,096 คนเท่าเดิม แต่ ID กระจายห่างขึ้น การใช้บิตเซตยังประหยัดพื้นที่ไหม? [เทียบต้นทุนสร้างชุดสิทธิ์และเวลาตรวจสมาชิกด้วย map กับ bitset ใน `cmd/idset`](docs/G40-sparse-vs-dense-sets.md)

## G41 · Top-K Products

ถ้าต้องการแค่ 10 ร้านที่ใกล้ที่สุดจาก 100,000 ร้าน เราต้องเรียงทุกร้านไหม? [ลองใช้ max heap ใน `cmd/topk` แล้วเทียบลำดับร้าน เวลา และหน่วยความจำกับการเรียงทั้งชุด](docs/G41-top-k-products.md)

## G42 · JSON Shape

ถ้า JSON ส่ง ID `9007199254740993` มา จะอ่านได้ตรงทุกหลักไหม แล้วจะรู้ได้อย่างไรว่าสินค้าหมดหรือผู้ส่งไม่ได้ระบุสต็อก? [ลองถอดข้อมูลด้วย struct, map และ RawMessage ใน `cmd/jsonshape` แล้วเทียบเวลาและการจองหน่วยความจำ](docs/G42-json-shape.md)

## G43 · Streaming JSON

ถ้าอาร์เรย์สต็อกเสียที่รายการ 65,534 จะมีรายการที่ประมวลผลไปแล้วกี่รายการ? [ลองอ่านทั้งชุดและทีละรายการใน `cmd/stockstream` แล้วเทียบผลรวม ตัวอย่าง heap และผลเมื่อพบข้อผิดพลาด](docs/G43-streaming-json.md)

## G44 · String Assembly

ระเบียน CSV ยาว 32 KiB เท่ากัน แต่มี 8 กับ 128 ฟิลด์ การต่อข้อความจะจองหน่วยความจำต่างกันแค่ไหน? [เทียบการต่อ string, strings.Builder และ fmt ใน `cmd/csvline` โดยตรวจทุกไบต์กับ csv.Writer](docs/G44-string-assembly.md)

## G45 · Sorted Merge

ถ้าสินค้า SKU เดียวกันมีหลายราคาและเวอร์ชันสูงสุดเสมอกัน จะเลือกรายการไหน? [ลองรวม snapshot ที่เรียง SKU แล้วด้วยการเดินสองชุดพร้อมกันและการใช้ map แล้วเรียงใหม่ใน `cmd/sortedmerge`](docs/G45-sorted-merge.md)

## G46 · Nil, Empty and Missing

ทำไมส่ง `{"tags":[]}` แล้วบริการแรกได้รายการว่าง แต่บริการถัดไปยังเก็บค่าเดิม? [ลองถอดคำขอ PATCH อัปเดตข้อมูล และส่งคำขอต่อด้วย `cmd/patchlist`](docs/G46-nil-empty-missing.md)

## G47 · Value vs Pointer Slices

คัดลอก slice แล้วแก้เรคอร์ดในสำเนา ทำไมต้นฉบับถึงเปลี่ยนตามได้? [ลองเทียบการสร้าง อ่าน และแก้ไข `[]T` กับ `[]*T` สองแบบใน `cmd/recordslice`](docs/G47-value-vs-pointer-slices.md)

## G48 · Typed Nil Errors

ทำไมค้นสินค้าสำเร็จและได้พอยน์เตอร์เป็น nil แต่ middleware กลับตอบ HTTP 500? [ลองดูชนิดจริงใน error และผล HTTP ก่อนกับหลังแก้จุดคืนค่าใน `cmd/typednil`](docs/G48-typed-nil-errors.md)

## G49 · Error Classification

ถ้า `errors.Is(err, errBusy)` เป็นจริง แต่มี validation error อยู่ใน `errors.Join` ด้วย ควรลองใหม่ไหม? [ดูผลของ %w, %v และการรวมหลายสาเหตุผ่าน repository, service และ handler ใน `cmd/errorclass`](docs/G49-error-classification.md)

## G50 · HTTP Response Commit

ทำไม handler เรียก `WriteHeader(500)` แล้ว client ยังได้ 200 พร้อม JSON สองก้อน? [ลองส่งคำขอจริงในเครื่องแล้วเทียบการเขียนก่อนรู้ผลกับการเตรียมคำตอบให้เสร็จใน `cmd/httpcommit`](docs/G50-http-response-commit.md)

## G51 · Short Reads

ทำไม `Read` คืน 4 ไบต์โดยไม่มี error ทั้งที่ต้องอ่าน 7 ไบต์ และทำไม EOF จึงมาพร้อมข้อมูลได้? [ลองอ่านเฟรมที่ขาดกลางทางและเฟรมสมบูรณ์ด้วย `io.ReadFull` ใน `cmd/shortreads`](docs/G51-short-reads.md)

## G52 · Defer in a Loop

ถ้า worker ยืม connection ทีละรายการแล้วเขียน `defer conn.Close()` ในลูป ทำไมถึงใช้ช่องใน pool หมดได้ทั้งที่ทำงานทีละชิ้น? [ไล่ลำดับการปิดและวัดจำนวนที่เปิดค้างสูงสุดใน `cmd/deferloop` ทั้งตอนทำครบและพลาดกลางทาง](docs/G52-defer-in-a-loop.md)

## G53 · Graceful HTTP Shutdown

ถ้า `Shutdown` คืน `context deadline exceeded` แล้ว handler ที่กำลังตรวจสต็อกยังตอบ 200 ได้ไหม? [ทดลองปิด listener ขณะคำขอเดิมค้างอยู่ ลองต่อ TCP ใหม่ แล้วเทียบเวลาที่ Shutdown คืนค่ากับเวลาที่ handler ออกจริงใน `cmd/gracefulhttp`](docs/G53-graceful-http-shutdown.md)

## G54 · Bounded Request Body

ถ้า 64 ไบต์แรกเป็น JSON ที่ใช้ได้ แต่ยังมีไบต์ที่ 65 ตามมา จะกันไม่ให้ระบบเพิ่มสต็อกได้อย่างไร? [ทดลองส่งทั้งแบบมี Content-Length และแบบ chunked เทียบจำนวนไบต์ที่อ่านกับจำนวนครั้งที่เรียก business logic ใน `cmd/boundedbody`](docs/G54-bounded-request-body.md)

## G55 · Buffered Output

ถ้า `Write` รับ order ครบทุกแถวแล้ว ทำไมไฟล์ที่ปลายทางถึงมีแค่หนึ่งแถวกับอีกสามไบต์? [ลองส่งออกทีละแถวทั้งแบบเขียนตรงและผ่าน bufio.Writer แล้วไล่ดูว่าเมื่อไรต้องตรวจ error จาก Flush ใน `cmd/bufferedoutput`](docs/G55-buffered-output.md)

## G56 · Compression Threshold

API ตอบ JSON ขนาด 4 KiB เท่ากัน แต่ทำไมบาง response ควรบีบและบาง response อาจช้าลง? [ลองเทียบ plain กับ gzip สามระดับใน `cmd/compressionthreshold`](docs/G56-compression-threshold.md) วัดเวลาและ CPU ในเครื่อง ตรวจข้อมูลหลังคลายทุกไบต์ แล้วคำนวณจุดคุ้มทุนที่ 1, 10 และ 100 Mbps

```sh
GOMAXPROCS=1 go run ./cmd/compressionthreshold
```

## G57 · Time Boundary Lab

ทำไมรายงานยอดขายนิวยอร์กที่เริ่มตอนเที่ยงคืนแล้วบวก 24 ชั่วโมงถึงนับ order ของวันถัดไปได้? [ไล่ดูเวลา UTC และเวลาหน้าร้านทีละรายการใน G57](docs/G57-time-boundary.md) เทียบกรุงเทพฯ กับวันที่นิวยอร์กมี 23 และ 25 ชั่วโมง พร้อมตัวอย่างส่งขอบวันให้ SQL

```sh
go run ./cmd/timeboundary
go test -count=1 ./cmd/timeboundary
```

## G58 · Benchmark Noise

ถ้ารันโค้ดเดียวกันสองฝั่งแล้ว G17 บอกว่าช้าลง 13.89% เราควรตีความผลต่าง 7.23% ของโค้ดใหม่อย่างไร? [ทดลอง A/A ก่อน A/B แล้วสลับลำดับ AB กับ BA](docs/G58-benchmark-noise.md) มีไฟล์จริง 40 ตัวอย่างให้ลองอ่านด้วย [G17](docs/G17-benchmark-comparison.md) ทันที

```sh
d=cmd/benchnoise/testdata
go run ./cmd/benchdiff "$d/control-AB-A.txt" "$d/control-AB-B.txt"
go run ./cmd/benchdiff "$d/compare-AB-A.txt" "$d/compare-AB-B.txt"
```

## G59 · Benchmark Setup Trap

ถ้า benchmark บอกว่า worker เติมสต็อกจองหน่วยความจำ 128 KiB ต่อครั้ง เรากำลังวัดลูปคำนวณหรือรวมการสร้างข้อมูลทดสอบด้วย? [ลองย้ายจุดสร้างข้อมูล 8,192 SKU แล้วอ่านผล ResetTimer ทีละขั้น](docs/G59-benchmark-setup-trap.md) ทั้งสองแบบต้องคำนวณได้ 54,345 ชิ้นเท่ากัน

```sh
go run ./cmd/benchsetup
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkReplenish$' -benchmem -benchtime=200ms -count=6 ./cmd/benchsetup
```

## G60 · Allocation Budget

กรอง SKU ที่ใกล้หมดได้รหัสตรงกันทุกตัว แต่ทำไม CI จึงควรเตือนเมื่อเอา `make` ออก? [ดูวิธีตั้งเพดานและทดสอบว่าเราจับ regression ได้จริง](docs/G60-allocation-budget.md) ตัวอย่างนี้วัดต่อชุด 256 SKU ด้วย `testing.AllocsPerRun` บน Go 1.24.4

```sh
go run ./cmd/allocbudget
go test -count=1 -v ./cmd/allocbudget
```

## G61 · Heap Profile Detective

ทำไมจุดที่จองหน่วยความจำสะสมมากที่สุดถึงหายไปจากรายงานหลัง GC? [เปิด heap profile เดียวกันสองมุม แล้วใช้ top กับ list ไล่ถึงบรรทัดที่จองจริง](docs/G61-heap-profile-detective.md) ลองทายก่อนว่า buffer ชั่วคราวกับ cache จะนำในมุมไหน

```sh
out=$(mktemp -d)
go build -o "$out/lab" ./cmd/heapdetective
GOMAXPROCS=1 GODEBUG=memprofilerate=1 "$out/lab" "$out/heap.pprof"
go tool pprof -sample_index=alloc_space -top "$out/lab" "$out/heap.pprof"
go tool pprof -sample_index=inuse_space -top "$out/lab" "$out/heap.pprof"
```

## G62 · Goroutine Stack Groups

ระบายคิวงานแล้วทำไมยังมี goroutine ค้าง? [จับ stack จริงสี่จังหวะแล้วแยกผู้รอรับงานกับผู้รอส่งผล](docs/G62-goroutine-stack-groups.md) ดูว่ากลุ่มไหนยังรอหลังปล่อยกลุ่มแรก และตรวจว่าทั้งหกตัวจบงานครบ

```sh
go run ./cmd/stackgroups
go test -count=1 -v ./cmd/stackgroups
```
