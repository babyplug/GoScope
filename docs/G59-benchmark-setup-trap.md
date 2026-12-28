# G59 · Benchmark Setup Trap

ทีมคลังสินค้าถามว่า “ถ้า worker มีสต็อกอยู่ในหน่วยความจำแล้ว การคำนวณจำนวนที่ต้องเติมใช้เวลาเท่าไร?” เราจึงเขียน benchmark ที่สร้างรายการสินค้าแล้วเรียกฟังก์ชันคำนวณในลูปเดียวกัน ผลออกมาว่าจองหน่วยความจำ 128 KiB ต่อครั้ง ทั้งที่ฟังก์ชันแค่อ่านตัวเลขแล้วบวกยอด ลองหาว่าหน่วยความจำนี้มาจากไหน

## 1. ตรวจคำตอบก่อนจับเวลา

ใช้ Go 1.22 ขึ้นไป รันจากโฟลเดอร์ที่มี `go.mod`

```sh
go test -count=1 -v ./cmd/benchsetup
go run ./cmd/benchsetup
```

[fixture](../cmd/benchsetup/main.go) คือข้อมูลที่เตรียมไว้ให้ฟังก์ชันทำงาน ที่นี่ดัชนี i แทน SKU ตั้งแต่ 0 ถึง 8,191 มีของอยู่ `(17*i+3)%101` ชิ้นและต้องการ `20+i%31` ชิ้น ทุกครั้งที่สร้างจะได้ค่าและลำดับเหมือนเดิม ใช้ slice คนละชุด

ฟังก์ชัน `replenish` รวมเฉพาะส่วนที่ขาดของแต่ละ SKU ตัวอย่าง SKU แรกมี 3 ต้องการ 20 จึงเติม 17 ส่วนสินค้าที่มีเกินเป้าเอามาหักยอดขาดของอีกชนิดไม่ได้ ผลรวมทั้งชุดคือ checksum ที่ใช้ตรวจคำตอบ เดโมแสดงผลจริงดังนี้

```text
round=1 skus=8192 fresh=54345 reused=54345
round=2 skus=8192 fresh=54345 reused=54345
round=3 skus=8192 fresh=54345 reused=54345
```

[เทสต์](../cmd/benchsetup/main_test.go) ตรวจทั้ง nil, slice ว่าง, สต็อกพอดี, ของเกิน และหลายรายการที่มีทั้งขาดและเกิน ตรวจค่าทุกแถวก่อนและหลังอ่าน รวมถึงลองแก้ชุดใหม่เพื่อยืนยันว่าไม่กระทบชุดเดิม จึงใช้ข้อมูลซ้ำได้โดยไม่ทำให้รอบหลังเหลืองานน้อยลง

## 2. ขีดเส้นว่าอะไรอยู่ในหนึ่ง op

ทั้งสองวิธีเรียกฟังก์ชันเดียวกัน หนึ่ง op ประมวลผลครบ 8,192 SKU ตารางนี้แยกตำแหน่งสร้างข้อมูลใน [BenchmarkReplenish](../cmd/benchsetup/main_test.go)

| ขั้นตอน | BuildAndScan | ScanOnly |
|---|---|---|
| ก่อนจับเวลา | ยังไม่สร้างข้อมูล | สร้าง `rows := fixture()` หนึ่งครั้ง |
| `b.ResetTimer()` | ล้างเวลารวมและตัวนับ allocation | ล้างเวลาและ allocation ที่รวมการเตรียม rows ไว้ |
| ในลูป b.N รอบ | `sink = replenish(fixture())` | `sink = replenish(rows)` |
| หลัง `b.StopTimer()` | ตรวจยอดสุดท้าย | ตรวจยอดสุดท้าย |

Go ปรับ b.N ให้เหมาะกับเวลาเป้าหมายและอาจเรียกฟังก์ชัน benchmark หลายครั้งระหว่างปรับค่า คำว่า “หนึ่งครั้ง” ของ ScanOnly หมายถึงต่อการเข้าฟังก์ชันย่อยแต่ละครั้ง ไม่ได้สร้างใหม่ทุก op และไม่ได้รับประกันว่ามีการสร้างเพียงครั้งเดียวตลอดโปรเซส ตัวแปรระดับแพ็กเกจ `sink` เก็บผลจากการคำนวณเพื่อให้มีการใช้ผลลัพธ์

ถ้าสร้างข้อมูลเพียงครั้งเดียวก่อนลูปแต่ลืม ResetTimer ต้นทุนนั้นจะถูกหารด้วย b.N ยิ่ง b.N สูงยิ่งเห็นต้นทุนต่อ op น้อยลง ต่างจาก BuildAndScan ที่จ่ายเต็มทุกครั้ง ส่วน ResetTimer ก่อนลูปไม่สามารถตัดงานที่ยังอยู่ในลูปออกได้

## 3. เก็บผลหกรอบต่อวิธี

คำสั่งแบบสั้นอยู่ใน [README](../README.md) สำหรับผลด้านล่างใช้ shell บน Linux สร้าง binary ครั้งเดียวแล้วเปิดโปรเซสใหม่ทีละตัว สลับ AB และ BA อย่างละสามคู่ตามแนวคิด [G58](G58-benchmark-noise.md) ให้ A เป็น BuildAndScan และ B เป็น ScanOnly

```sh
set -e
out=$(mktemp -d)
go version
go test -c -o "$out/setup.test" ./cmd/benchsetup
for pair in AB BA AB BA AB BA; do
  case "$pair" in
    AB) names="BuildAndScan ScanOnly" ;;
    BA) names="ScanOnly BuildAndScan" ;;
  esac
  for name in $names; do
    GOMAXPROCS=1 "$out/setup.test" -test.run='^$' \
      -test.bench="^BenchmarkReplenish$/^$name$" -test.benchmem \
      -test.benchtime=200ms -test.count=1 >> "$out/raw.txt"
  done
done
grep '^Benchmark' "$out/raw.txt"
```

ผลจริง 28 ธ.ค. 2026 บน Go 1.24.4 linux/amd64, AMD EPYC 9V74 80-Core Processor ตามที่ระบบรายงาน, GOMAXPROCS=1 ใช้เป้าหมาย 200 ms ต่อ benchmark ไม่เปิด race detector ขณะวัด

| วิธี | ns/op มัธยฐาน [ต่ำสุด–สูงสุด] | B/op | allocs/op |
|---|---:|---:|---:|
| BuildAndScan | 28,146.5 [26,172–35,902] | 131,072 | 1 |
| ScanOnly | 5,115.5 [4,716–5,574] | 0 | 0 |

ค่า B/op และ allocs/op ที่รายงานเท่ากันทั้งหกรอบของแต่ละวิธี ตัวเลขหลังชื่อ benchmark คือ b.N ของรอบนั้น ค่ามัธยฐานคำนวณจากค่าต่อ op ทั้งหกรอบโดยเฉลี่ยตัวที่สามกับสี่หลังเรียงลำดับ ไม่ถ่วงน้ำหนักด้วย b.N

```text
BenchmarkReplenish/BuildAndScan         	    8277	     26172 ns/op	  131072 B/op	       1 allocs/op
BenchmarkReplenish/ScanOnly         	   47929	      5432 ns/op	       0 B/op	       0 allocs/op
BenchmarkReplenish/ScanOnly         	   51698	      4783 ns/op	       0 B/op	       0 allocs/op
BenchmarkReplenish/BuildAndScan         	    8607	     28702 ns/op	  131072 B/op	       1 allocs/op
BenchmarkReplenish/BuildAndScan         	    8976	     28257 ns/op	  131072 B/op	       1 allocs/op
BenchmarkReplenish/ScanOnly         	   47516	      5074 ns/op	       0 B/op	       0 allocs/op
BenchmarkReplenish/ScanOnly         	   44985	      4716 ns/op	       0 B/op	       0 allocs/op
BenchmarkReplenish/BuildAndScan         	    7948	     26777 ns/op	  131072 B/op	       1 allocs/op
BenchmarkReplenish/BuildAndScan         	    7579	     28036 ns/op	  131072 B/op	       1 allocs/op
BenchmarkReplenish/ScanOnly         	   43102	      5157 ns/op	       0 B/op	       0 allocs/op
BenchmarkReplenish/ScanOnly         	   42121	      5574 ns/op	       0 B/op	       0 allocs/op
BenchmarkReplenish/BuildAndScan         	    8715	     35902 ns/op	  131072 B/op	       1 allocs/op
```

## 4. ใช้ผลให้ตรงคำถาม

- **ทำไมเห็น 131,072 B/op?** แต่ละแถวมี int64 สองค่า รวม 16 ไบต์ คูณ 8,192 เท่ากับ 131,072 ไบต์ สอดคล้องกับการจอง backing array หนึ่งครั้งต่อ op บนเครื่องนี้ B/op วัดปริมาณที่จองบน heap เฉลี่ย ไม่ได้วัดหน่วยความจำสูงสุดที่ยังใช้อยู่
- **ทำไม ScanOnly เป็นศูนย์?** ชุดข้อมูลยังอยู่และถูกอ่านทุกรอบ แต่การจองเกิดก่อน ResetTimer ถ้า worker รับข้อมูลพร้อมใช้แล้ว ให้ดู ScanOnly หากต้องสร้างใหม่ทุกครั้ง ให้รวมขั้นตอนนั้นด้วย และถ้าต้องอ่านจาก SQL หรือถอด JSON ให้แยกวัดขั้นตอนจริงเพิ่ม เพราะ fixture สังเคราะห์ไม่ได้จำลอง I/O เหล่านั้น
- **ลบเวลาสองแถวได้ต้นทุนสร้างข้อมูลพอดีไหม?** การสร้างใหม่กระทบ cache และ GC ด้วย การอ่านข้อมูลเดิมซ้ำอาจได้ประโยชน์จาก cache ผลต่างจึงเป็นของสองขอบเขตงานในเครื่องนี้ ยังใช้ยืนยันความเร็วของฟังก์ชันบนเครื่องอื่นไม่ได้
- **ถ้าฟังก์ชันแก้ slice ในที่เดิมล่ะ?** ต้องคืนสภาพข้อมูลก่อนแต่ละรอบ หากต้องการจับเฉพาะการคำนวณ ให้หยุดด้วย StopTimer เตรียมข้อมูลแล้ว StartTimer ก่อนเรียกฟังก์ชัน ระวังค่าใช้จ่ายจากการสลับตัวจับเวลาถี่ ๆ และตรวจว่าทุกรอบเริ่มจากสถานะเดิม

ตรวจความถูกต้องซ้ำแยกจากการจับเวลา ไม่มีเกณฑ์ความเร็วในเทสต์

```sh
go test -shuffle=on -count=100 ./cmd/benchsetup
go test -race -shuffle=on -count=20 -cpu=1,4 ./cmd/benchsetup
```
