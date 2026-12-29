# G50 · HTTP Response Commit

สมมติว่า API ต้องตอบ JSON **หนึ่งค่า** ต่อคำขอ แต่ยังมีขั้นตอนสุดท้ายที่อาจล้มเหลวได้ ถ้าเขียนผลสำเร็จลง `http.ResponseWriter` ไปก่อน จะเปลี่ยนใจทีหลังได้แค่ไหน?

## ลองรัน

ใช้ Go 1.22 ขึ้นไปและ standard library จากโฟลเดอร์ที่มี `go.mod`

```sh
go run ./cmd/httpcommit
go test -count=1 ./cmd/httpcommit
```

โปรแกรมใช้ `httptest.NewUnstartedServer` แล้วเรียก `Start` ให้ HTTP client ส่ง GET ผ่าน loopback จริง ไม่มีการเรียกบริการภายนอก ทั้งสองเส้นทางใช้ขั้นตอนจำลองเดียวกัน โดย `?fail=1` ทำให้ขั้นสุดท้ายล้มเหลวทุกครั้ง โปรแกรมอ่าน body จนจบ ปิด body แต่ละคำตอบ และปิดเซิร์ฟเวอร์เมื่อทดลองเสร็จ

## สิ่งที่ client ได้รับ

| คำขอ | HTTP | X-Result | X-Final | body เป็น JSON ค่าเดียว |
|---|---:|---|---|---|
| `/early` | 200 | success | ไม่มี | ใช่ |
| `/early?fail=1` | 200 | success | ไม่มี | ไม่ใช่ |
| `/prepared` | 200 | success | done | ใช่ |
| `/prepared?fail=1` | 500 | failure | done | ใช่ |

ทั้งสี่กรณีได้ `Content-Type: application/json` แต่ค่าเฮดเดอร์นี้ไม่ได้ตรวจความถูกต้องของ body โปรแกรมใช้ `json.Valid` ตรวจไบต์ทั้งหมด และแสดง body ด้วย `%q` เพื่อให้เห็นตำแหน่งขึ้นบรรทัดใหม่ ค่า `X-Final=""` ในผลรันมาจากการเรียก Header.Get เมื่อไม่มีเฮดเดอร์นั้น

```text
/early status=200 Content-Type=application/json X-Result=success X-Final="" validJSON=true body="{\"ok\":true}\n"
/early?fail=1 status=200 Content-Type=application/json X-Result=success X-Final="" validJSON=false body="{\"ok\":true}\n{\"error\":\"final step failed\"}\n"
/prepared status=200 Content-Type=application/json X-Result=success X-Final="done" validJSON=true body="{\"ok\":true}\n"
/prepared?fail=1 status=500 Content-Type=application/json X-Result=failure X-Final="done" validJSON=true body="{\"error\":\"final step failed\"}\n"
```

## กรณีเขียนก่อนรู้ผล

1. `early` ตั้ง Content-Type และ X-Result เป็น success การแก้แผนที่เฮดเดอร์อย่างเดียวยังไม่ยืนยันคำตอบ
2. เมื่อเขียน body ด้วย `io.WriteString` เป็นครั้งแรกโดยยังไม่ได้กำหนดสถานะ Go จะเลือก 200 ให้อัตโนมัติ ตามกติกาของ `ResponseWriter.Write` ที่เรียก `WriteHeader(http.StatusOK)` โดยปริยาย
3. หลังขั้นสุดท้ายจบ โปรแกรมจึงตั้ง X-Final เป็น done แต่สายไปแล้วแม้ในกรณีสำเร็จ ถ้าขั้นสุดท้ายล้มเหลว การเปลี่ยน X-Result เป็น failure และเรียก `WriteHeader(500)` ก็ไม่เปลี่ยนสถานะกับเฮดเดอร์ปกติที่ยืนยันไปแล้ว
4. การเขียน body เพิ่มยังทำได้ เมื่อเขียน JSON แจ้งข้อผิดพลาดต่อจากผลสำเร็จ client จึงได้รับสองค่าติดกัน หาก client เรียก Decode เพียงครั้งเดียวแล้วไม่ตรวจข้อมูลที่เหลือ อาจเห็นเพียงผลสำเร็จแรก

แล็บตั้งใจเรียก WriteHeader ซ้ำในเส้นทางนี้เพื่อแสดงข้อผิดพลาด และปิดการแสดง log ของเซิร์ฟเวอร์ทดสอบเฉพาะตัวนี้เพื่อให้เห็นผลจากฝั่ง client ชัดเจน ไม่มีการใช้ข้อความเตือนจาก log เป็นเกณฑ์ผ่านเทสต์

## กรณีเตรียมผลก่อนเขียน

`prepared` เก็บสถานะ เฮดเดอร์ผลลัพธ์ และ body ไว้ในตัวแปรของคำขอ เลือกชุดคำตอบหลังทราบผลขั้นสุดท้าย แล้วจึงตั้งเฮดเดอร์ เรียก WriteHeader ครั้งเดียว และเขียน body ครั้งเดียว ตัวอย่างใช้ JSON สั้น ๆ ที่เข้ารหัสไว้แล้ว หากสร้างคำตอบจากข้อมูลจริง ให้ตรวจ error จาก `json.Marshal` หรือเตรียมข้อมูลใน `bytes.Buffer` ให้เสร็จก่อนยืนยันคำตอบ

การเตรียมทั้งก้อนต้องใช้หน่วยความจำตามขนาดคำตอบ และ client ต้องรอนานขึ้นกว่าจะได้ไบต์แรก หากข้อมูลมีขนาดใหญ่หรือทยอยเกิดขึ้น ให้กำหนดสัญญาแบบ streaming ให้ชัด เช่น NDJSON ที่มีระเบียนปิดท้ายแจ้งผลสำเร็จหรือข้อผิดพลาด และกำหนดให้ผู้รับตรวจกรณีขาดระเบียนปิดท้ายด้วย การตอบ 200 ในสัญญาเช่นนี้อาจหมายถึงเริ่มสตรีมได้ ส่วนผลสุดท้ายต้องอ่านจากสตรีม

**การยืนยันคำตอบใน handler ไม่รับประกันว่า client ได้รับข้อมูลแล้ว** เซิร์ฟเวอร์และตัวกลางอาจยังเก็บข้อมูลไว้ในบัฟเฟอร์ แม้ไม่เรียก Flush ก็ย้อนกลับไปแก้สถานะสุดท้ายไม่ได้ และการเชื่อมต่ออาจขาดระหว่างเขียนได้ แล็บนี้พิจารณาสถานะสุดท้าย 200 กับ 500 และเฮดเดอร์ปกติเท่านั้น สถานะชั่วคราว 1xx และ trailer มีกติกาแยกต่างหาก

## ตรวจซ้ำ

```sh
go test -shuffle=on -count=100 -timeout=90s ./cmd/httpcommit
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/httpcommit
```

- `TestClient` ใช้ HTTP client จริงตรวจทั้งสี่กรณี รวมสถานะ เฮดเดอร์ ไบต์ใน body และความถูกต้องของ JSON
- `TestCommitOrder` ใช้ recorder เสริมเพื่อตรวจว่ามีการเขียนอะไรไปแล้วตอนเรียกขั้นสุดท้าย และเทียบเฮดเดอร์ที่แก้ภายหลังกับเฮดเดอร์ใน `Result()` ของคำตอบ
- `TestConcurrentClients` ส่ง 16 คำขอผสมทั้งสี่กรณีพร้อมกันผ่านเซิร์ฟเวอร์เดียว แล้วตรวจแต่ละคำตอบแยกกันโดยไม่ใช้เวลาหน่วงกำหนดลำดับ
