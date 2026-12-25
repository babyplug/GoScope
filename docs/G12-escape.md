# G12 · Escape Analysis Lab

**ทายก่อนรัน** ถ้าฟังก์ชันคืน `*Record` แล้วผู้เรียกอ่านทันทีและทิ้งไป จะจอง heap กี่ครั้งเมื่อทำแบบนี้ 64 ครั้ง? ถ้าเปลี่ยนเป็นเก็บ pointer ทุกตัวไว้อ่านหลังจบรอบ คำตอบจะเหมือนเดิมไหม?

## เริ่มจากผลลัพธ์ของโปรแกรม

ใช้ Go 1.22 ขึ้นไปและ standard library รันจากโฟลเดอร์ที่มี `go.mod` ตัวอย่างคำสั่งใช้ Bash บน macOS หรือ Linux

```sh
go version
go env GOOS GOARCH
go test -count=1 ./cmd/escape
go run ./cmd/escape
```

แต่ละรอบสร้าง `Record` 64 ตัวที่มีฟิลด์ `ID`, `Units` และ `Price` ชนิด `uint64` ทั้งหมด ทุกแบบคำนวณ `ID + Units × Price` แล้วรวมเป็น checksum ด้วยสูตรเดียวกัน CLI ใช้ ID 1–64 ได้ผลดังนี้

```text
value=31178 immediate=31178 retained=31178 after=31178
```

เทียบ **value** กับ **immediate** ก่อน ทั้งคู่ต้องการเพียงผลรวม แบบแรกคืนค่าตรง ๆ แบบที่สองคืน pointer แล้วอ่านค่าในรอบนั้นทันที

**retained** มีข้อกำหนดเพิ่ม ผู้เรียกต้องอ่านข้อมูลได้หลังฟังก์ชันจบ จึงเก็บ pointer ลงอาร์เรย์ 64 ช่องของผู้เรียก ค่า `after` มาจากการตรวจทุกช่องแล้วคำนวณอีกครั้ง การทดสอบยังเก็บชุดเก่าไว้ สร้างชุดใหม่ด้วย ID เดิม ตรวจว่า pointer ทั้ง 128 ตัวไม่ซ้ำกัน แล้วเปลี่ยนราคาชุดใหม่เพื่อยืนยันว่าชุดเก่ายังถูกต้อง

## อ่าน compiler ควบคู่กับ benchmark

### 1. ใช้ค่า compiler ปกติ

```sh
go build -o /dev/null -gcflags='-m=2' ./cmd/escape
go test -run '^$' -bench '^BenchmarkEscape$' -benchmem -count=5 ./cmd/escape
```

Escape analysis วิเคราะห์ว่าข้อมูลต้องมีชีวิตอยู่นานแค่ไหน ส่วน inlining คือการที่ compiler นำโค้ดของฟังก์ชันมาไว้ตรงจุดเรียก ทำให้วิเคราะห์การใช้ค่าต่อจากนั้นได้ด้วย ลองเปิด [record.go](../cmd/escape/record.go) เทียบกับข้อความต่อไปนี้จาก Go 1.24.4

| จุดที่ดู | ข้อความสำคัญ | วิธีตีความ |
|---|---|---|
| บรรทัด 16 ใน newPointer | `&Record{...} escapes to heap` | ถ้าดูฟังก์ชันแยกเดี่ยว pointer ที่คืนยังต้องใช้ได้หลังฟังก์ชันจบ |
| บรรทัด 26 ใน valueBatch | `inlining call to newValue` | ผู้เรียกใช้ค่าที่ได้คำนวณทันที |
| บรรทัด 35 ใน immediateBatch | `inlining call to newPointer` และ `&Record{...} does not escape` | หลัง inline แล้ว compiler เห็นว่าไม่ต้องเก็บ pointer ไว้ |
| บรรทัด 45 และ 47 ใน retainedBatch | `&Record{...} escapes to heap` และ `slots[i] = r` | มีการเก็บ pointer ให้ผู้เรียกใช้ภายหลัง แม้ inline แล้ว |

ข้อความ `slots does not escape` ที่บรรทัด 42 พูดถึงตัวชี้ไปยังอาร์เรย์ ส่วนข้อความที่บรรทัด 45 พูดถึง Record ที่ใส่ลงไปในอาร์เรย์ จึงเกิดพร้อมกันได้ ส่วนคำว่า `does not escape` ยังบอกไม่ได้ว่าต้องมีออบเจ็กต์จริงอยู่บน stack เพราะ compiler อาจใช้ register หรือตัดการสร้างออบเจ็กต์ออกได้

### 2. ปิด inlining เฉพาะ package ที่ทดลอง

```sh
go build -o /dev/null -gcflags='-m=2 -l' ./cmd/escape
go test -gcflags='-l' -count=1 ./cmd/escape
go run -gcflags='-l' ./cmd/escape
go test -run '^$' -bench '^BenchmarkEscape$' -benchmem -count=5 -gcflags='-l' ./cmd/escape
```

ใช้ `-l` เพื่อแยกผลของการ inline โดยยังคงการวิเคราะห์ escape ไว้ ไม่ใช้ `-N` และไม่เปลี่ยนค่าของทุก dependency

## ผลที่วัดได้

Go 1.24.4 บน linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9 และ GOMAXPROCS 9 ตารางแสดงมัธยฐานจาก 5 รอบ ดู [ค่าต่ำสุดและสูงสุดใน PROGRESS.md](../PROGRESS.md#g12)

**1 op คือ 64 records** แต่ละ iteration ใช้ ID เริ่มต้นที่ 64 × เลขรอบ เพื่อเปลี่ยนข้อมูลที่ใช้คำนวณ Benchmark สะสม checksum และใช้ `runtime.KeepAlive` กับตัวเลขที่ได้ ไม่มี global pointer ที่บังคับให้ข้อมูลทุกกรณีมีอายุยาวขึ้น แบบ retained ใช้อาร์เรย์เดิมซ้ำ เก็บข้อมูลชุดล่าสุดไว้ 64 ตัว และตรวจชุดสุดท้ายหลังหยุดเวลา

| Compiler | กรณี | ns/op | B/op | allocs/op |
|---|---|---:|---:|---:|
| ปกติ | value | 153.8 | 0 | 0 |
| ปกติ | immediate | 147.6 | 0 | 0 |
| ปกติ | retained | 1,370 | 1,536 | 64 |
| ปิด inlining | value | 213.8 | 0 | 0 |
| ปิด inlining | immediate | 1,541 | 1,536 | 64 |
| ปิด inlining | retained | 1,459 | 1,536 | 64 |

**กรณีที่เปลี่ยนชัดที่สุดคือ immediate** เมื่อปิด inlining จะเหลือคำอธิบายการคืน pointer ที่บรรทัด 16 โดยไม่มีการ inline ที่บรรทัด 35 การอ่านแล้วทิ้งจึงวัดได้ 1 allocation ต่อ record ใน build นี้ ส่วน retained มีการเก็บ pointer อยู่แล้ว ทั้งสอง build วัดได้ 64 × 24 = 1,536 ไบต์ต่อรอบ ตัวเลข B/op คือจำนวนไบต์ที่จองบน heap ต่อรอบ ไม่ได้บอกว่าหลัง GC ยังเหลือข้อมูลกี่ไบต์

หากต้องการตรวจว่า compiler ทำแบบเดียวกันตรงจุดเรียกใน [benchmark](../cmd/escape/record_test.go) ให้ใช้คำสั่งต่อไปนี้ เพราะ `go build` ไม่รวมไฟล์ทดสอบ

```sh
go test -run '^$' -gcflags='-m=2' ./cmd/escape
go test -run '^$' -gcflags='-m=2 -l' ./cmd/escape
```

ใน build ปกติ บรรทัด 53 inline ฟังก์ชันคืนค่า บรรทัด 60 รายงานว่า Record ที่อ่านทันทีไม่ escape และบรรทัด 69 รายงานว่า Record ที่เก็บไว้ escape ข้อความเกี่ยวกับการส่งค่าไปพิมพ์ใน `main.go` อยู่นอกส่วนที่ benchmark วัด

ก่อนเปลี่ยน API ให้ดูอายุของข้อมูลที่ผู้เรียกต้องการ แล้ววัดที่จุดเรียกจริง ช่วงเวลาของ value และ immediate ใน build ปกติทับกัน การปิด inlining ยังเปลี่ยนต้นทุนการเรียกฟังก์ชันอื่นด้วย จึงแยกจากตัวเลขเวลาเพียงอย่างเดียวไม่ได้ว่าส่วนต่างเท่าไรเกิดจาก allocation ผลอาจเปลี่ยนตามเวอร์ชัน Go สถาปัตยกรรม และโค้ดรอบข้าง
