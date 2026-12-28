# G54 · Bounded Request Body

ลองนึกถึง API เพิ่มสต็อก ถ้าได้รับ `{"sku":"A","units":3}` แล้วเพิ่มยอดทันทีที่อ่านจบ object แรก เราจะรู้ได้อย่างไรว่าข้อมูลที่เหลือไม่เกินเพดาน หรือไม่มี JSON อีกก้อนตามมา? ถ้าเพิ่งพบปัญหาหลังเพิ่มยอด การเปลี่ยน HTTP status เป็น 400 หรือ 413 ก็ไม่ย้อนยอดในฐานข้อมูลให้

แล็บนี้กำหนดให้ **ต้องอ่าน body จนจบภายในเพดานและตรวจข้อมูลผ่านก่อนเรียกงานธุรกิจ** ใช้เพดานเล็กเพียง 64 ไบต์เพื่อให้เห็นจุดตัดชัด ๆ งานธุรกิจจำลองด้วยฟังก์ชัน `apply` ที่นับจำนวนครั้งที่ถูกเรียกแยกต่อคำขอ ไม่มีการเขียนฐานข้อมูลจริง

## ลองรัน

ใช้ Go 1.22 ขึ้นไป เปิดเทอร์มินัลที่โฟลเดอร์เดียวกับ `go.mod` ใช้ standard library และเปิด TCP บน loopback ในเครื่อง ไม่มีบริการภายนอก

```sh
go run ./cmd/boundedbody
go test -count=1 -v ./cmd/boundedbody
```

[ตัวส่งคำขอ](../cmd/boundedbody/main.go) ใช้ HTTP/1.1 POST ไปที่ `/stock` บนเซิร์ฟเวอร์ `httptest` จริง ส่งข้อมูลแต่ละชุดสองครั้ง

- **รู้ความยาว** ใช้ `strings.Reader` ที่ Go รู้ความยาว จึงได้ `Content-Length` รวมถึง 0 สำหรับ POST ว่าง
- **ไม่รู้ความยาวล่วงหน้า** ซ่อนขนาดของ reader ตั้ง `ContentLength = -1` และส่งแบบ `Transfer-Encoding: chunked` ตัวส่งตรวจจากรายงานของฝั่ง server ว่าคำขอไม่มี header บอกความยาวและเป็น chunked จริง ค่า −1 หมายถึงยังไม่รู้ ไม่ได้บอกว่า body ว่าง

เติมช่องว่างท้าย JSON จนครบ 64 ไบต์ แล้วเพิ่มช่องว่างอีกเพียงตัวเดียวในชุด 65 ไบต์ ทั้งสองชุดยังเป็น JSON ที่อ่านได้และมีค่าเท่ากัน จึงแยกได้ว่าการปฏิเสธมาจากขนาด ถ้าตัดทิ้งที่ 64 ไบต์แล้วตรวจ JSON เฉพาะส่วนที่เหลือ วิธีที่ผิดนี้จะผ่านทั้งสองชุด

## ผลที่วัดบน loopback

ผลจาก Go 1.24.4 บน linux/amd64 วันที่ 28 ธ.ค. 2026 ใช้ข้อมูลสังเคราะห์ ตัวเลขเป็นจำนวนไบต์และครั้งที่เรียกจริงในโปรแกรม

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

อ่านแถว `over` สองแถวคู่กัน โดยแยกสิ่งที่นับคนละจุดใน [handler.go](../cmd/boundedbody/handler.go)

| ตัวนับ | วัดจากไหน | มีความยาว 65 | chunked 65 |
|---|---|---:|---:|
| sent | ขนาด payload ที่ client เตรียมส่ง | 65 | 65 |
| read | ผลรวม n จาก Read ที่ตัวจำกัดเรียกบน body ต้นทาง | 0 | 65 |
| delivered | จำนวนไบต์ที่ io.ReadAll ได้จากตัวจำกัด รวมกรณีมี error | 0 | 64 |
| calls | จำนวนครั้งที่เรียก apply | 0 | 0 |

**ทำไม read เป็น 0 ได้** เมื่อ `r.ContentLength > limit` ขนาดที่แจ้งก็เกินแล้ว จึงตอบ 413 โดยไม่เรียก Read ในขั้นรับข้อมูล นี่เป็นการนับที่ระดับแอปเท่านั้น เครือข่ายหรือบัฟเฟอร์ของ server อาจรับบางไบต์ไว้แล้ว และการปิด body อาจอ่านทิ้งเพื่อเก็บงาน ตัวนับนี้ไม่รวม header, เครื่องหมายแบ่ง chunk, TCP หรือไบต์ที่อ่านระหว่างปิด

**ทำไม read เป็น 65 แต่ delivered เป็น 64** ถ้าอ่านครบ 64 ไบต์พอดี ยังแยกไม่ได้ว่าเจอท้ายข้อมูลหรือยังมีต่อ ใน Go รุ่นที่ทดลอง `http.MaxBytesReader` ตรวจได้อีกหนึ่งไบต์ ถ้ามีไบต์ที่ 65 จะคืนข้อมูลให้ผู้เรียกไม่เกิน 64 ไบต์พร้อม `*http.MaxBytesError` ข้อมูลที่ได้พร้อม error ต้องทิ้งทั้งหมด แม้เนื้อหาจะเป็น JSON ที่สมบูรณ์

## ลำดับตรวจที่ป้องกันการเขียนผิด

1. ตั้งตัวจำกัดตั้งแต่ก่อนอ่าน ไม่จองพื้นที่ตามค่าจาก header ถ้ารู้ว่าเกินให้คืน `413 length-over` ทันที ถ้าเท่ากับเพดานให้ไปต่อ
2. อ่านด้วย `io.ReadAll` ผ่าน `http.MaxBytesReader` ทั้งกรณีรู้และไม่รู้ความยาว ใช้ `errors.As` แยกข้อผิดพลาดขนาดเกินเป็น `413 read-over` จึงตัดสินเรื่องขนาดก่อน syntax แม้ข้อมูลจะผิดทั้งคู่
3. ถ้าอ่านขาด เกิด error อื่น หรือจำนวนที่อ่านไม่ตรงกับความยาวที่ทราบ แล็บตอบ `400 read-error` โดยไม่ใช้ข้อมูลบางส่วน ในระบบจริงถ้า client ตัดการเชื่อมต่ออาจส่งคำตอบกลับไปไม่ถึง
4. ตรวจ UTF-8 และใช้ `json.Unmarshal` กับข้อมูลทั้งชุด จึงปฏิเสธ JSON ก้อนที่สอง ตรวจว่า `sku` เป็นสตริงไม่ว่างและ `units` เป็นจำนวนเต็มบวกที่เก็บใน int64 ได้ ข้อมูลว่าง, null, ชนิดผิด หรือ JSON เสีย ได้ `400 invalid-payload` กติกานี้ยังใช้พฤติกรรมปกติของ encoding/json สำหรับฟิลด์ส่วนเกินและคีย์ซ้ำ
5. ถ้าผ่านทั้งหมดจึงเรียก `apply` หนึ่งครั้งและตอบ `200 accepted` พิจารณาทั้ง `status` และ `calls` เพราะการเห็น status ปฏิเสธอย่างเดียวไม่ยืนยันว่าไม่มีการเรียกงานธุรกิจไปก่อนแล้ว

จุดตัดสำคัญในโค้ดคือการตรวจ error ก่อนส่งไบต์ให้ตัวแปลง JSON

```go
data, err := io.ReadAll(body)
out.Read, out.Delivered = source.n, len(data)
var over *http.MaxBytesError
if errors.As(err, &over) {
	return http.StatusRequestEntityTooLarge, "read-over"
}
if err != nil || (r.ContentLength >= 0 && int64(len(data)) != r.ContentLength) {
	return http.StatusBadRequest, "read-error"
}
```

ถ้าเปลี่ยนไปใช้ `io.LimitReader(r.Body, 64)` อย่างเดียว จะเห็น EOF เมื่อถึงเพดานแม้ยังมีข้อมูลต่อ ส่วนการเรียก `Decode` ครั้งเดียวอาจได้ object ก่อนถึงท้าย body ทั้งสองแบบจึงยังไม่พิสูจน์ว่าคำขอทั้งก้อนอยู่ในเงื่อนไข

## ถ้าผู้ส่งยังไม่เริ่มอัปโหลด

ผู้ส่ง HTTP/1.1 อาจส่งเฉพาะ header พร้อม `Expect: 100-continue` แล้วรอคำตอบก่อนส่งข้อมูล ใน [TestRejectBeforeUpload](../cmd/boundedbody/handler_test.go) เปิด TCP โดยตรง แจ้งขนาด 65 แล้วไม่ส่ง body เลย ต้องอ่านคำตอบสุดท้าย 413 พร้อมรายงาน JSON ครบโดยไม่ต้องได้รับ 100 ก่อน

แล็บส่ง `Connection: close` เมื่อปฏิเสธขนาด ตั้ง `Content-Length` **ของคำตอบ** ตามจำนวนไบต์ของรายงาน และ flush คำตอบ 413 ก่อนปิด body คำขอ วิธีนี้ทำให้ client รู้ว่าคำตอบครบเมื่อไร แม้ฝั่ง server จะยังต้องจัดการข้อมูลค้างอยู่ ตัวอย่างนี้เจาะจง HTTP/1.1 และมี timeout ฝั่งอ่าน เขียน และ client เป็นขอบเขตป้องกันการค้าง

## ทดสอบซ้ำและข้อจำกัด

```sh
go test -shuffle=on -count=20 -timeout=90s ./cmd/boundedbody
go test -race -shuffle=on -count=10 -cpu=1,4,9 -timeout=90s ./cmd/boundedbody
go test -race -shuffle=on -count=100 -run 'TestBodyLifecycle|TestBusinessInput' ./cmd/boundedbody
```

- `TestLoopback` เทียบการส่งทั้งสองแบบที่ฝั่ง server เห็นจริง ส่วน `TestBusinessInput` ตรวจค่าที่ส่งให้ฟังก์ชันธุรกิจด้วย SKU ภาษาไทย ขนาดคิดจากไบต์ UTF-8
- `TestBodyLifecycle` ใช้ reader จำลองและ recorder เพื่อตรวจจำนวนไบต์ การปิด body และกรณีอ่านทีละไบต์ ส่งข้อมูลพร้อม EOF หรือส่ง JSON ครบพร้อม error อื่น กรณีหลังต้องหยุดแม้ JSON ดูถูกต้อง ดูหลักการอ่านคู่ `n, err` ใน [G51](G51-short-reads.md)
- เทสต์ยังป้อนความยาวสูงสุดของ int64 และ reader ที่มีข้อมูลมากกว่าความยาวที่ระบุโดยตรง เพื่อแยกทดสอบการป้องกันใน handler กรณีหลังไม่ได้จำลองว่า HTTP parser บนเครือข่ายจะยอมส่งไบต์นอกกรอบ Content-Length ให้ handler
- เพดานนี้จำกัดขนาดข้อมูลที่อ่านเข้าแอปต่อคำขอ ไม่ใช่เพดานหน่วยความจำรวมของโปรเซส งานจริงควรกำหนดตามสัญญา API จำนวนคำขอพร้อมกัน และงบเวลา ถ้ารองรับข้อมูลบีบอัดให้จำกัดขนาดหลังคลายด้วย แล็บนี้ไม่มีการคลายข้อมูล

**ลองทาย** ถ้าตัวส่งแบบ chunked ส่ง JSON เสียยาว 64 ไบต์ แล้วเพิ่มอีกหนึ่งไบต์ ผลเปลี่ยนอย่างไร?

ที่ 64 ไบต์อ่านครบในเพดาน จึงไปพบปัญหา JSON และได้ 400 ที่ 65 ไบต์พบขนาดเกินก่อนตรวจ JSON จึงได้ 413 ทั้งสองกรณีต้องมี `calls=0`
