# G11 · Execution Trace Lab

**ทายก่อนรัน** เมื่อ producer ใช้เวลานานกว่าจะส่งงานครบ มันกำลังใช้ CPU หรือกำลังรอให้มีคนรับ? ถ้า collector ช้าลง เวลารอจะปรากฏที่ goroutine ไหนบ้าง?

## วัดเวลาปกติก่อน

ใช้ Go 1.22 ขึ้นไปและ standard library รันจากโฟลเดอร์ที่มี `go.mod`

```sh
go version
go env GOOS GOARCH
go test -count=1 ./cmd/tracepipe
go run ./cmd/tracepipe
```

คำสั่งสุดท้ายรันแบบปิด trace กรณีละ 5 รอบ เลือกเฉพาะกรณีด้วย `-slow worker` หรือ `-slow collector` ได้ แต่ละรอบมี producer 1 ตัว ส่ง ID 0–47 ผ่าน channel ที่ไม่มี buffer ให้ worker 4 ตัวคำนวณ (ID + 1)² แล้วส่งผลผ่านอีก channel ที่ไม่มี buffer ไปยัง collector 1 ตัว

- **slow worker** แต่ละ worker พัก 2 ms ต่องาน งานที่อยู่กับคนละ worker จึงพักซ้อนกันได้
- **slow collector** ย้ายเวลาพัก 2 ms ต่อชิ้นไปที่ collector ตัวเดียว ระหว่างพักมันรับผลชิ้นถัดไปไม่ได้

จับเวลาตั้งแต่เข้าฟังก์ชัน pipeline จนเก็บผลครบและช่องผลลัพธ์ปิด รวมการสร้าง channel และ goroutine ด้วย จากนั้นตรวจว่าได้ครบ 48 ID ไม่ซ้ำ ค่ารายชิ้นถูกต้อง และผลรวม 1² ถึง 48² เท่ากับ 38,024 ลำดับที่ผลกลับมาอาจเปลี่ยนได้

## เก็บ trace ทีละกรณี

ใช้ไดเรกทอรีใหม่สำหรับแต่ละรอบเพื่อเก็บไฟล์นอก repository คำสั่งนี้ใช้กับ Bash บน macOS หรือ Linux

```sh
out=$(mktemp -d)
echo "$out"
for mode in worker collector; do
  mkdir "$out/$mode" || exit 1
  go run ./cmd/tracepipe -slow "$mode" -trace "$out/$mode/trace.out" || exit 1
  (
    cd "$out/$mode" || exit 1
    go tool trace -pprof=sync trace.out > sync.pprof &&
    go tool pprof -top sync.pprof
  ) || exit 1
done
```

เมื่อระบุ `-trace` ต้องเลือกจุดหน่วงเพียงจุดเดียว โปรแกรมรันหนึ่งรอบและปฏิเสธชื่อไฟล์ที่มีอยู่แล้ว โปรแกรมหยุด trace ก่อน flush ข้อมูลและปิดไฟล์ การบันทึกเหตุการณ์มีต้นทุน จึงใช้ `instrumentedWall` เพื่ออ่านบริบทของ trace นั้นเท่านั้น ใช้ผลจากรอบปิด trace เมื่อต้องการเทียบความเร็ว

## อ่าน timeline และรายงาน

เปิดทีละไฟล์ในเทอร์มินัลเดิม กด Ctrl+C เพื่อหยุดตัวแสดงผลก่อนเปิดไฟล์ถัดไป

```sh
go tool trace "$out/worker/trace.out"
go tool trace "$out/collector/trace.out"
```

ในหน้าแสดงผลเลือกดู user-defined tasks หรือ regions แล้วเลือกช่วงเวลาที่ต้องการขยาย ลองตามงานจากต้นทางไปปลายทาง

| Region | สิ่งที่ครอบคลุม | คำถามที่ใช้ดู timeline |
|---|---|---|
| send | producer ส่ง ID | มี worker พร้อมรับทันทีไหม |
| work | worker คำนวณและพักในกรณี slow worker | ช่วงพักของหลาย worker ซ้อนกันไหม |
| deliver | worker ส่งผล | ผลเสร็จแล้วแต่ยังส่งให้ collector ไม่ได้หรือเปล่า |
| collect | collector ประมวลผลหลังรับ | ระหว่างที่ collector พัก มี worker รอส่งกี่ตัว |

ช่วงที่ collector รอรับอยู่ก่อนเข้า region collect ให้ดูสถานะ goroutine และ stack ของ `main.collect` ด้วย ในรายงาน sync คอลัมน์ flat คือเวลารอที่บันทึกตรงฟังก์ชันนั้น ส่วน cum รวมเวลารอในฟังก์ชันที่เรียกต่อไป ห้ามบวกค่า cum ของทุกแถวเพราะ stack เดียวปรากฏได้หลายแถว รายงานนี้เน้นการรอ synchronization จึงควรใช้ timeline ดูช่วง `time.Sleep` แยกจากการรอ channel

## ผลจากเครื่องทดลอง

Go 1.24.4 บน linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9 ดู [คำสั่งและผลตรวจใน PROGRESS.md](../PROGRESS.md#g11)

### เวลาเมื่อปิด trace

| จุดที่หน่วง | มัธยฐาน 5 รอบ (ms) | ต่ำสุด–สูงสุด (ms) |
|---|---:|---:|
| worker | 26.105 | 26.043–26.354 |
| collector | 104.077 | 103.995–104.271 |

งานเท่ากัน แต่เมื่อย้ายช่วงพักไปไว้ที่ collector ตัวเดียว ชุดงานใช้เวลาประมาณ 4 เท่าในเครื่องนี้ สอดคล้องกับการที่ worker 4 ตัวพักซ้อนกันได้ ส่วน collector ต้องรับทีละชิ้น

### หลักฐานจาก sync profile ของรอบเปิด trace

| จุดที่หน่วง | producer รอส่ง ID (ms) | workers รอส่งผลรวม (ms) | เวลารอ sync ทั้งหมด (ms) | wall ของ trace นั้น (ms) |
|---|---:|---:|---:|---:|
| worker | 24.01 | 0.16 | 76.59 | 26.31 |
| collector | 94.05 | 398.21 | 595.34 | 105.20 |

เมื่อ worker ช้า `main.collect` รอรับผลสะสม 26.14 ms ในขณะที่ worker ส่งผลได้เกือบทันที เมื่อ collector ช้า `runtime.chansend1` มีเวลารอรวม 492.26 ms แยกเป็น 398.21 ms ที่ worker ส่งผล และ 94.05 ms ที่ producer ส่ง ID เพราะ worker ยังส่งผลเก่าไม่เสร็จ จึงกลับไปรับงานใหม่ไม่ได้ นี่คือการรอที่ส่งผลย้อนกลับไปถึงต้นทาง

หากแถวที่มีเวลาน้อยหายไป ให้แสดงทุกแถวและกรอง stack ที่ส่งผลดังนี้ ชื่อ `main.worker.func2` ตรงกับฟังก์ชันใน region deliver ของ build นี้ ชื่อที่คอมไพเลอร์สร้างอาจเปลี่ยนได้

```sh
for mode in worker collector; do
  go tool pprof -top -nodefraction=0 -focus='main.worker.func2' "$out/$mode/sync.pprof"
done
```

**ทำไมรอรวมได้ 595.34 ms ในเวลา 105.20 ms?** ถ้า worker 4 ตัวรอพร้อมกัน 2 ms จะสะสมเวลารอได้ 8 ms ภายในเวลา 2 ms เดียวกัน ยังมี producer และ goroutine ที่รอ `WaitGroup` เพื่อปิด channel อีกด้วย ค่า sync รวมจึงใช้บอกจุดที่ goroutine ติดรอ ส่วนเวลา CPU ต้องอาศัยหลักฐานอีกประเภทหนึ่ง
