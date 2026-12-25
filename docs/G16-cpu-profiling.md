# G16 · CPU Profiling Lab

**ทายก่อนรัน** ถ้าเห็น `main.main` อยู่บนสุดเมื่อเรียงตาม cumulative CPU time ควรเริ่มแก้ที่ฟังก์ชันนี้เลยไหม? ลองหาว่างานส่วนไหนที่ทำซ้ำโดยไม่จำเป็น แล้ววัดผลหลังย้ายงานนั้นออกจากเส้นทางรับคำขอ

## ตรวจผลลัพธ์ก่อน

ใช้ Go 1.22 ขึ้นไปและ standard library รันจากโฟลเดอร์ที่มี `go.mod` คำสั่งด้านล่างใช้ Bash บน macOS หรือ Linux

```sh
go version
go env GOOS GOARCH
go test -count=1 ./cmd/cpuprof
go run ./cmd/cpuprof
```

โปรแกรมจำลองเฉพาะส่วนจัดรูปแบบรายงานของ endpoint โดยไม่เปิด HTTP server แต่ละ request ใช้ข้อมูล 6 รายการชุดเดิม มีทั้งภาษาไทยและอังกฤษ ส่งออกด้วย `text/template` ใช้ `bytes.Buffer` เดิมตามลำดับและ Reset ก่อนเขียนใหม่

- **each** สร้างและ parse template ใหม่ทุกครั้ง แล้วเรียก Execute
- **once** สร้างและ parse ไว้ครั้งเดียวก่อนเริ่มรับงาน แล้วเรียก Execute ทุกครั้ง

CLI ปกติรันทั้งสองแบบ แบบละ 1,000 requests ตรวจทุกไบต์กับข้อความอ้างอิง 148 ไบต์ รวมบรรทัดสุดท้ายที่ลงท้ายด้วย LF การทดสอบยังครอบคลุมรายการ nil และรายการว่าง ชื่อว่าง จำนวนศูนย์ ข้อความไทย และอักขระพิเศษ

## เก็บ profile แยกสองไฟล์

ใช้ binary เดียวกันและจำนวน request เท่ากัน เลือกโหมดเดียวต่อไฟล์ คำสั่งนี้สร้างไดเรกทอรีใหม่เพื่อให้รันซ้ำได้โดยไม่ทับไฟล์เดิม

```sh
out=$(mktemp -d)
echo "$out"
go build -o "$out/cpuprof" ./cmd/cpuprof
for mode in each once; do
  "$out/cpuprof" -mode "$mode" -n 600000 -cpuprofile "$out/$mode.pprof" || exit 1
done
```

โปรแกรมรับ 1 ถึง 2,000,000 requests ต่อวิธี สร้างไฟล์แบบ exclusive และหยุด profiler ก่อน flush และปิดไฟล์ กรณี once การ parse ครั้งแรกเกิดก่อนเปิด profiler เพื่อดูต้นทุนหลังเตรียมระบบพร้อมแล้ว หากเครื่องที่ทดลองได้ sample น้อย ให้เพิ่มจำนวน request ทั้งคู่เท่ากันในไดเรกทอรีใหม่

## อ่านจากฟังก์ชันถึงบรรทัด

รันต่อในเทอร์มินัลเดิม โดยเก็บ binary และ source ที่ใช้สร้าง profile ไว้ด้วย

```sh
for mode in each once; do
  go tool pprof -top "$out/cpuprof" "$out/$mode.pprof"
  go tool pprof -top -cum "$out/cpuprof" "$out/$mode.pprof"
  go tool pprof -list='main.render$' "$out/cpuprof" "$out/$mode.pprof"
done
```

1. **-top** เรียงตาม flat ซึ่งนับ CPU ที่เก็บตัวอย่างได้ตรงฟังก์ชันนั้น ในรอบ each พบ `text/template/parse.(*lexer).nextItem` มี flat 0.26 s ส่วนรอบ once พบ `runtime.duffcopy` มี flat 0.23 s การเห็นชื่อฟังก์ชัน runtime ยังไม่บอกว่าควรแก้โค้ดส่วนใดของเรา
2. **-top -cum** เรียงตามเวลาสะสมที่รวมฟังก์ชันที่เรียกต่อ ในรอบ each ฟังก์ชัน `main.main` มี cum 5.82 s แต่ flat 0 s ให้ไล่ลงไปที่ `main.render` ซึ่งมี cum 5.81 s แล้วดู `main.parseReport` ที่มี cum 3.50 s อย่าบวกทุกแถวเข้าด้วยกันเพราะ sample เดียวกันปรากฏได้หลายระดับใน call stack
3. **-list** แสดงตำแหน่งใน [report.go](../cmd/cpuprof/report.go) ที่เวลามาจากการเรียก parser และการสร้างผลลัพธ์ ลองเทียบสองบรรทัดนี้จาก build ที่วัดจริง

| บรรทัดใน render | each (cum) | once (cum) |
|---|---:|---:|
| 41 เรียก parseReport() | 3.50 s | ไม่มี sample |
| 47 เรียก parsed.Execute(...) | 2.31 s | 2.10 s |

แต่ละวิธีตรวจผ่าน 600,000 รายงาน รวม 88,800,000 ไบต์ต่อวิธี เก็บได้ 650 และ 214 CPU samples ตามลำดับ ที่คาบ 10 ms ในรอบ once ยังต้องทำงานส่วน Execute ส่วนการ parse ย้ายไปเกิดครั้งเดียวตอนเริ่มต้นแล้ว ค่าเหล่านี้เป็นตัวอย่างเวลา CPU ของโปรเซส รวมงานของ runtime ด้วย จึงอาจมากกว่าเวลาจริงเมื่อหลายเธรดทำงานพร้อมกัน ชื่อ ลำดับ และสัดส่วนของฟังก์ชันอาจเปลี่ยนได้ตามเครื่องและ compiler

## ยืนยันผลโดยปิด profiler

```sh
go test -run '^$' -bench '^BenchmarkReport$' -benchmem -benchtime=100000x -count=5 ./cmd/cpuprof
```

กำหนดจำนวนคงที่ 100,000 requests ต่อวิธีต่อรอบ 1 op คือ 1 request รวมการ Reset, parse ในกรณี each, Execute และตรวจผลทุกไบต์ทั้งสองวิธี การเตรียม template ของ once อยู่นอกเวลา การเก็บ profile มีต้นทุนในตัวเอง จึงใช้ benchmark ชุดนี้เปรียบเทียบผลด้านความเร็ว

Go 1.24.4 บน linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9 ผลจาก 5 รอบ ดู [ผล pprof ที่คัดมาและข้อมูล benchmark ใน PROGRESS.md](../PROGRESS.md#g16)

| วิธี | ns/request มัธยฐาน [ต่ำสุด, สูงสุด] | B/op | allocs/op |
|---|---:|---:|---:|
| each | 9,234 [8,927, 9,829] | 4,778 | 83 |
| once | 3,084 [2,934, 3,992] | 320 | 16 |

**ข้อสรุปสำหรับรายงานชุดนี้** การย้าย parse ออกจากเส้นทางรับคำขอทำให้เวลามัธยฐานต่อ request เหลือประมาณหนึ่งในสาม โดยผลลัพธ์เหมือนเดิม ถ้า template คงที่ให้ลองเตรียมไว้ก่อนรับงาน หากเปลี่ยนระหว่างใช้งานต้องกำหนดว่าจะอ่านและ parse ฉบับใหม่เมื่อใด การทดลองนี้วัดเฉพาะงานจัดรูปแบบแบบเรียงลำดับ ไม่มีเวลาเครือข่าย ฐานข้อมูล หรือการรอคิวของระบบจริง
