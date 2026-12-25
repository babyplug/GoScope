# G10 · HTTP Connection Reuse Lab

**ทายก่อนรัน** ถ้าส่ง 20 requests ตามลำดับไปยัง server เดียวกัน แล้วสร้าง `http.Client` ใหม่ทุกครั้ง จะเปิด TCP กี่ครั้ง? คำตอบเปลี่ยนไหมถ้าสร้าง `http.Transport` ใหม่ด้วย?

## วิธีทดลอง

ใช้ Go 1.22 ขึ้นไปและ standard library รันจากโฟลเดอร์ที่มี `go.mod` โปรแกรมเปิด `httptest.Server` บน loopback ในเครื่อง ไม่ต้องมีบริการภายนอก

```sh
go version
go env GOOS GOARCH
go test -count=1 ./cmd/httpconn
go test -race -count=100 ./cmd/httpconn
go run ./cmd/httpconn
```

CLI จำกัดเวลารวม 15 วินาที รันแยกจาก race detector แต่ละแบบใช้ server และ pool ใหม่ต่อรอบ ทำซ้ำ 5 รอบ รอบละ 20 ครั้ง ทุกครั้งส่ง `GET /item` ผ่าน HTTP/1.1 รอให้อ่านและปิด body ของครั้งก่อนเสร็จจึงส่งครั้งถัดไป

| แบบ | Client | Transport |
|---|---|---|
| shared-client | ตัวเดียวตลอดรอบ | ตัวเดียวตลอดรอบ |
| new-client | สร้างใหม่ทุก request | ใช้ตัวเดิมร่วมกัน |
| new-transport | สร้างใหม่ทุก request | สร้างใหม่ทุก request |

เทียบสองแถวแรกเพื่อดูผลของการเปลี่ยน Client แล้วเทียบสองแถวหลังเพื่อดูผลของการเปลี่ยน Transport โปรแกรมระบุ Transport เองทุกแบบเพื่อให้เห็นชัดว่าใครใช้ pool เดียวกัน

## นับจากสองฝั่ง

- ฝั่ง server นับ `requests` เมื่อเข้า handler และนับ TCP ที่รับใหม่ด้วย `ConnState` เมื่อเป็น `http.StateNew` จึงแยกจำนวนครั้งที่รับคำขอออกจากจำนวน connection
- ฝั่ง client ใช้ `httptrace.ClientTrace.GotConn` นับ `reused` เมื่อ `GotConnInfo.Reused` เป็นจริง หน่วยคือจำนวนครั้งที่หยิบ connection ที่เคยใช้แล้ว ไม่ใช่จำนวน socket ที่ไม่ซ้ำกัน
- ทุกครั้งที่ได้ response โปรแกรมอ่านจน EOF แล้วปิด body ก่อนตรวจ HTTP/1.1, สถานะ 200 และเนื้อหา 25 ไบต์แบบตรงทุกไบต์ ถ้าอ่านล้มเหลวยังปิด body และส่งต่อข้อผิดพลาด
- หลังจบรอบเรียก `CloseIdleConnections()` บนทุก Transport แล้วรอให้จำนวน `StateClosed` เท่ากับ `StateNew` ก่อนปิด server เพื่อให้ตรวจการคืนทรัพยากรได้โดยตรง

ลองรัน `go test -v -run TestConnections ./cmd/httpconn` ดูกรณี 1 และ 6 requests ทั้งสามแบบ เมื่อ server ส่ง `Connection: close` ทุกครั้ง แม้ใช้ Transport เดิมก็ต้องเปิด TCP ใหม่ครบ 6 ครั้งสำหรับ 6 requests การตรวจนี้อาศัยจำนวน connection โดยไม่กำหนดเกณฑ์ความเร็ว

## อ่านเวลา

จับเวลาตั้งแต่ก่อน `client.Do` จนอ่าน ปิด และตรวจ response เสร็จ รวมการขอใช้หรือเปิด TCP และการทำงานของ server ไม่รวมการสร้าง client, transport, request, การเปิด server หรือการปิด idle connections หลังจบรอบ

- `first` คือเวลา request แรกของรอบ ซึ่งเริ่มด้วย pool ว่าง
- `laterMedian` คือมัธยฐานของอีก 19 requests ในรอบนั้น คำขอลำดับหลังอาจยังต้องเปิด TCP ใหม่ จึงควรดู `reused` ประกอบ
- บรรทัดสรุปใช้มัธยฐานและ [ต่ำสุด, สูงสุด] ของค่ารายรอบทั้ง 5 รอบ แยกแต่ละคอลัมน์

## ผลจริงจากเครื่องทดลอง

Go 1.24.4 บน linux/amd64, AMD EPYC 9V74 80-Core Processor, NumCPU 9, GOMAXPROCS 9 ตารางแสดงค่ามัธยฐานจาก 5 รอบ ดู [ช่วงต่ำสุดถึงสูงสุดและผลการตรวจ](../PROGRESS.md#g10)

| แบบ | Requests ต่อรอบ | TCP ใหม่ | ใช้ซ้ำ (ครั้ง) | ครั้งแรก (µs) | ครั้งที่ 2–20 (µs) |
|---|---:|---:|---:|---:|---:|
| shared-client | 20 | 1 | 19 | 154.904 | 40.661 |
| new-client | 20 | 1 | 19 | 166.105 | 36.065 |
| new-transport | 20 | 20 | 0 | 188.420 | 139.591 |

**สร้าง Client ใหม่แล้วยังใช้ TCP เดิมได้** เพราะ Transport เป็นตัวเก็บ connection ที่พร้อมใช้ซ้ำ ในการทดลองนี้ทั้งสองแบบที่แชร์ Transport เปิด TCP เพียงครั้งเดียวต่อรอบ ส่วนการสร้าง Transport ใหม่แยก pool ทุกคำขอ จึงเปิด TCP 20 ครั้ง

หากพบว่าระบบเปิด connection บ่อย ให้ดูว่าใช้ Transport ร่วมกันหรือไม่ อ่านและปิด body ครบหรือไม่ และ server ขอปิด connection หรือเปล่า ช่วงเวลาของสองแบบแรกทับกัน จึงยังสรุปไม่ได้ว่าการสร้าง Client ใหม่ทำให้เร็วขึ้น ผลนี้จำกัดอยู่ที่ HTTP/1.1 บน loopback แบบส่งทีละคำขอ ไม่ครอบคลุม TLS, HTTP/2 หรือการส่งพร้อมกันผ่านเครือข่ายจริง
