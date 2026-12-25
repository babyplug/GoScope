# G09 · SQL Connection Pool Lab

**ทายก่อนรัน** ถ้าเห็น `context deadline exceeded` แปลว่า driver เริ่มทำ query แล้วเสมอไหม? ถ้ามี connection เดียวและผู้เรียก 16 ราย เวลารอรวมจะมากกว่าเวลาจบทั้งชุดได้อย่างไร?

## วิธีทดลอง

ใช้ Go 1.22 ขึ้นไป รันจากโฟลเดอร์ที่มี `go.mod` โปรแกรมใช้ pool ของ `database/sql` ผ่าน `sql.OpenDB` กับ `driver.Connector` จำลองในโปรเซสเดียวกัน ใช้เฉพาะ standard library ไม่ต้องติดตั้งฐานข้อมูลหรือตั้งค่า DSN

```sh
go version
go env GOOS GOARCH
go test -count=1 ./cmd/sqlpool
go test -race -count=100 ./cmd/sqlpool
go run ./cmd/sqlpool
```

คำสั่งสุดท้ายแยกจากการตรวจ race มี context จำกัดเวลารวม 10 วินาที เริ่มด้วยการตรวจการยกเลิก แล้ววัด 3 ขนาด pool ขนาดละ 5 รอบ

## คำขอหยุดที่ไหน

โปรแกรมใช้ pool แยกที่มี `MaxOpenConns=1` และนับการเข้า `ExecContext` ของ driver โดยตรง

1. จอง connection ไว้ แล้วเรียก `db.Conn(ctx)` อีกครั้งด้วยกำหนดเวลา 20 ms ถือ connection แรกจนคำขอที่สองคืน `context.DeadlineExceeded` จำนวนครั้งที่เข้า driver เพื่อรันคำสั่งยังเป็น 0 จากนั้นจึงคืน connection แรก
2. ส่งคำขอใหม่ รอสัญญาณจากใน `ExecContext` แล้วจึงเรียก cancel ขณะ driver ยังรออยู่ ได้ `context.Canceled` และจำนวนครั้งที่เข้ารันคำสั่งเป็น 1
3. เปิดทางให้ driver ทำงานเสร็จ แล้วส่งคำขอถัดไปผ่าน pool เดิม ตรวจผลจำลองว่ากระทบ 1 แถว รวมเข้า driver 2 ครั้ง และ `InUse` กลับเป็น 0

ทุกครั้งที่ขอ connection สำเร็จต้องเรียก `conn.Close()` เพื่อคืนให้ pool รวมถึงเมื่อคำสั่งล้มเหลว การมี connection ว่างค้างใน pool ยังเกิดขึ้นได้แม้ `InUse=0` เมื่อปิด `db.Close()` จึงตรวจอีกครั้งว่า driver ไม่เหลือ connection เปิดอยู่

## วิธีอ่านผล

แต่ละรอบใช้ pool ใหม่ ตั้ง MaxIdleConns เท่ากับ MaxOpenConns รอให้ goroutine ทั้ง 16 ตัวพร้อมแล้วเปิด gate เดียวกัน แต่ละตัวขอ connection หนึ่งครั้ง รันคำสั่งจำลองด้วย timer 3 ms แล้วคืน connection จังหวะที่แต่ละตัวได้เริ่มจริงขึ้นกับ scheduler

| คอลัมน์ | สิ่งที่วัด |
|---|---|
| meanConn | เวลาเฉลี่ยของ `db.Conn(ctx)` ทั้ง 16 ราย รวมการขอใช้ การเปิด connection จำลองเมื่อจำเป็น และการรอช่องว่าง |
| meanExec | เวลาเฉลี่ยเฉพาะ `conn.ExecContext` หลังได้ connection แล้ว รวมการรอ timer และเวลาจน goroutine กลับมารัน |
| wall | เวลาจากเปิด gate จนทุกคนตรวจผลและคืน connection เสร็จ ไม่รวมการเตรียม pool หรือปิด DB |
| deltaWaitCount | ผลต่าง `DBStats.WaitCount` หลังจบรอบกับก่อนเปิด gate นับครั้งที่ต้องรอ connection |
| deltaWaitDuration | ผลต่าง `DBStats.WaitDuration` รวมเวลารอของทุกคนในรอบ |
| InUse | จำนวน connection ที่ยังมีผู้ใช้อยู่หลังจบรอบ ก่อนปิด pool |

## ผลจริงจากเครื่องทดลอง

Go 1.24.4 บน linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9 ตัวเลขเป็นมัธยฐานของค่ารายรอบ 5 รอบ เวลาเป็น ms ดู [ช่วงต่ำสุด–สูงสุดและผลตรวจใน PROGRESS.md](../PROGRESS.md#g09)

| MaxOpenConns | meanConn | meanExec | wall | ΔWaitCount | ΔWaitDuration |
|---:|---:|---:|---:|---:|---:|
| 1 | 24.024 | 3.196 | 51.247 | 15 | 384.230 |
| 4 | 4.788 | 3.193 | 12.801 | 12 | 76.558 |
| 16 | 0.012 | 3.206 | 3.252 | 0 | 0.000 |

**ทำไม 384 ms จึงมากกว่า 51 ms ได้** เมื่อมีช่องเดียว ขณะที่คนแรกทำงานประมาณ 3 ms อีก 15 คนอาจรอพร้อมกัน ช่วงเดียวนี้จึงเพิ่มเวลารอสะสมได้ราว 45 ms แต่เวลาจริงผ่านไปเพียง 3 ms หากต้องการเวลาเฉลี่ยต่อครั้งที่รอ ให้หาร ΔWaitDuration ด้วย ΔWaitCount เมื่อค่านับมากกว่าศูนย์ ส่วน meanConn เฉลี่ยทุกคนรวมคนที่ไม่ต้องรอด้วย

ในชุดนี้เวลา ExecContext ใกล้ 3.2 ms ทุกขนาด ส่วนเวลาขอ connection ลดลงมาก เมื่อพบ timeout จึงควรดูทั้งสองช่วงก่อนตัดสินใจปรับ pool ตัวเลขนี้ใช้ระบุขนาด pool ที่เหมาะกับฐานข้อมูลจริงไม่ได้ เพราะ timer ไม่มีต้นทุนเครือข่าย การวางแผน query การแย่ง lock หรือข้อจำกัดกำลังประมวลผลของเซิร์ฟเวอร์
