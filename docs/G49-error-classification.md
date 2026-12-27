# G49 · Error Classification

สมมติว่า storage ตอบว่ากำลังยุ่งพร้อมกับที่การตรวจข้อมูลพบว่า SKU ผิด การส่งคำขอเดิมอีกครั้งจะไม่แก้ SKU แล้ว handler จะตัดสินใจอย่างไรเมื่อได้รับ error เพียงค่าเดียว?

## ลองรัน

ใช้ Go 1.22 ขึ้นไปและ standard library จากโฟลเดอร์ที่มี `go.mod`

```sh
go run ./cmd/errorclass
go test -count=1 ./cmd/errorclass
```

โปรแกรมจำลองผลจาก storage โดยส่งค่าเข้า `repository` ซึ่งเพิ่มบริบทด้วย `%w` จากนั้น `service` เลือกว่าจะเก็บสาเหตุด้วย `%w` หรือแปลงเป็นข้อความด้วย `%v` ส่วน `handler` ตรวจ error ที่ได้รับและพิมพ์คำแนะนำ ไม่มีการเชื่อมต่อฐานข้อมูลหรือทำ retry จริง

## เมื่อข้อความเหมือนกัน แต่สาเหตุหายไป

```go
repo := repository(errBusy)
kept := fmt.Errorf("service: %w", repo)
lost := fmt.Errorf("service: %v", repo)

fmt.Println(kept.Error() == lost.Error()) // true
fmt.Println(errors.Is(kept, errBusy))      // true
fmt.Println(errors.Is(lost, errBusy))      // false
```

ทั้งสองค่าแสดงข้อความ `service: repository: storage busy` เหมือนกัน แต่มีเพียง kept ที่ยังไล่กลับไปถึง sentinel ตัวเดิมได้ การใช้ `%w` ครอบ lost อีกชั้นจะเก็บได้เพียง error ที่เหลืออยู่ ณ ตอนนั้น เช่นเดียวกับการสร้าง `errors.New("storage busy")` ใหม่ที่ไม่ได้อ้างถึง sentinel เดิม

`errBusy` เป็น sentinel ที่แล็บกำหนดให้ลองใหม่ได้ ส่วน `*validationError` เป็นชนิดที่เก็บชื่อฟิลด์ผิดไว้ใน Field จึงตรวจด้วยคนละคำถาม

```go
busy := errors.Is(err, errBusy)
var target *validationError
invalid := errors.As(err, &target)
```

`errors.Is` ตรวจว่ามีสาเหตุที่ตรงกับเป้าหมายหรือไม่ ส่วน `errors.As` ให้เป้าหมายแรกที่ตรงชนิด ทั้งคู่ค้นลงไปใน error ที่ห่อหรือรวมไว้ ถ้าพบ validation หลายตัว การสลับลำดับอาจเปลี่ยน Field ที่ได้จาก As ในแล็บนี้ตรวจว่า target ไม่เป็น nil ก่อนใช้ เพราะ typed nil ก็ตรงชนิดได้ตามตัวอย่าง G48

## ตารางผลที่ handler เห็น

IsBusy และ AsInvalid คือผลของสองคำถามข้างต้น ค่า true ในคอลัมน์แรกเพียงอย่างเดียวยังไม่พอสำหรับตัดสินใจ retry

| กรณี | IsBusy | AsInvalid | action |
|---|---|---|---|
| nil | false | false | success |
| busy/wrap | true | false | retry |
| busy/text | false | false | unknown |
| invalid/wrap | false | true | validation |
| invalid/text | false | false | unknown |
| same-text | false | false | unknown |
| join/nil | false | false | success |
| join/busy+nil | true | false | retry |
| join/busy+busy | true | false | retry |
| join/busy+invalid | true | true | validation |
| join/invalid+busy | true | true | validation |
| join/busy+unknown | true | false | unknown |
| join/nested-invalid | true | true | validation |
| join/text | false | false | unknown |

`errors.Join` ข้ามค่า nil และคืน nil ถ้าไม่มีสาเหตุเหลือ ทั้ง repository และ service จึงตรวจ nil ก่อนห่อเสมอ ในแถว join/text มีทั้ง busy และ validation แต่ service แปลงทั้งกลุ่มเป็นข้อความ ทำให้ handler ตรวจไม่พบทั้งสองอย่าง

## ลำดับการตัดสินใจของแล็บ

1. **success** เมื่อ err เป็น nil จบงานได้เลย
2. **validation** เมื่อพบ validation ที่มีข้อมูล ให้แก้คำขอก่อน แม้มี busy ร่วมด้วยก็ไม่ลองใหม่ ถ้า As ตรงกับ typed nil ให้เป็น unknown และหยุด
3. **retry** เมื่อพบ busy และทุกสาเหตุปลายทางเป็น sentinel ตัวเดิมเท่านั้น
4. **unknown** เมื่อไม่รู้จักสาเหตุหรือพบ busy ร่วมกับสาเหตุที่จำแนกไม่ได้ ให้หยุดเพื่อหาข้อมูลเพิ่ม

ตัวอย่างที่ควรเทียบคือ join/busy+busy กับ join/busy+unknown ทั้งสองแถวได้ผล Is และ As เหมือนกัน แต่กรณีหลังมีอีกสาเหตุที่อาจเป็นความผิดพลาดถาวร จึงให้ผลต่างกัน

`onlyBusy` เดินตาม `Unwrap() error` ของตัวห่อเดี่ยว และ `Unwrap() []error` ของตัวห่อหลายสาเหตุ เช่น `errors.Join` โดยตรวจทุกกิ่ง การเรียก `errors.Unwrap` อย่างเดียวไม่ครอบคลุมแบบหลายสาเหตุ ตัวอย่างนี้จำกัดไว้ที่โครงสร้างไม่มีวงจรจากตัวห่อมาตรฐานและชนิด error ในแล็บ ใช้การเทียบ sentinel โดยตรงที่ปลายกิ่ง หากระบบมีชนิดที่กำหนดเมธอด Is เองต้องกำหนดนโยบายรองรับเพิ่มเติม

คำว่า retry เป็นเพียงการจำแนกตามกติกานี้ ก่อนลองใหม่ในระบบจริงยังต้องดูว่าทำซ้ำได้อย่างปลอดภัยหรือไม่ โดยเฉพาะเมื่อบางงานอาจสำเร็จไปแล้ว รวมถึงตรวจเวลาที่เหลือและจำกัดจำนวนครั้ง

## ตรวจซ้ำ

```sh
go test -shuffle=on -count=100 -timeout=90s ./cmd/errorclass
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/errorclass
```

เทสต์ตรวจผลครบทุกแถว ตรวจว่าได้ error และพอยน์เตอร์เดิมผ่านหลายชั้น ทดสอบการรวมสาเหตุซ้อนกันทั้งสองลำดับ และให้ 16 goroutine จำแนก error ชุดเดียวกันแบบอ่านอย่างเดียว โดยสร้างตัวแปร target แยกทุกครั้ง
