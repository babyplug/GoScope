# G48 · Typed Nil Errors

สมมติว่า `GET /product?sku=ready` ค้นข้อมูลสำเร็จ ฟังก์ชันค้นหาคืนพอยน์เตอร์ที่เป็น nil แต่ middleware เห็นว่า `err != nil` จึงตอบ 500 จุดที่ความหมายเปลี่ยนอยู่ตรงไหน?

## ลองรัน

ใช้ Go 1.22 ขึ้นไป จากโฟลเดอร์ที่มี `go.mod` แล็บใช้เฉพาะ standard library สร้างคำขอด้วย `httptest.NewRequest` แล้วเรียก `ServeHTTP` กับ `httptest.NewRecorder` ในหน่วยความจำ ไม่เปิดพอร์ตหรือเรียกบริการภายนอก

```sh
go run ./cmd/typednil
go test -count=1 ./cmd/typednil
```

ผลจากการรันจริง โปรแกรมเก็บค่า error จากการเรียกเดียวกับที่ middleware ใช้ตัดสินสถานะ และพิมพ์ body ด้วย `%q` เพื่อให้เห็นตัวขึ้นบรรทัดใหม่

```text
broken sku=ready type=*main.lookupError err==nil=false As=true target=nil status=500 body="internal error\n"
fixed sku=ready type=<nil> err==nil=true As=false target=n/a status=200 body="ok\n"
broken sku=offline type=*main.lookupError err==nil=false As=true target=non-nil status=500 body="internal error\n"
fixed sku=offline type=*main.lookupError err==nil=false As=true target=non-nil status=500 body="internal error\n"
```

## จากพอยน์เตอร์ไปเป็น interface

`lookup` คืน `*lookupError` เมื่อ SKU เป็น `offline` จะจำลองข้อผิดพลาดจริงโดยคืนพอยน์เตอร์ไปยังข้อมูลที่มีข้อความภายใน ส่วนกรณีสำเร็จคืนพอยน์เตอร์ชนิดเดียวกันที่มีค่า nil

```go
var p *lookupError
var err error = p
fmt.Println(p == nil, err == nil) // true false
```

ลองมองค่า interface เป็นคู่ของชนิดจริงกับค่าในชนิดนั้น การเปรียบเทียบ interface กับ nil จะได้ true เมื่อไม่มีทั้งชนิดจริงและค่า การกำหนด `p` ให้ `err` ทำให้ interface มีชนิด `*lookupError` ติดมาด้วย แม้ตัวพอยน์เตอร์จะเป็น nil ก็ตาม ดูชนิดจริงด้วย `%T` ได้โดยไม่ต้องเรียก `Error()`

| ค่าที่คืนเป็น error | ชนิดจริง | ค่าพอยน์เตอร์ | err == nil | HTTP | body |
|---|---|---|---|---|---|
| สำเร็จผ่าน broken | `*main.lookupError` | nil | false | 500 | `internal error\n` |
| สำเร็จผ่าน fixed | ไม่มี | ไม่มี | true | 200 | `ok\n` |
| ผิดพลาดจริงทั้งสองแบบ | `*main.lookupError` | มีค่า | false | 500 | `internal error\n` |

สถานะเหล่านี้มาจากกติกาของ middleware ในแล็บ ซึ่งตอบ 500 เมื่อได้รับ error ที่ไม่เป็น nil และตอบ 200 เมื่อได้รับ nil ทุกคำตอบตั้ง `Content-Type` เป็น `text/plain; charset=utf-8` และ `Cache-Control` เป็น `no-store` ข้อความภายในจากการค้นหาไม่ถูกส่งให้ผู้เรียก

## แก้ที่จุดคืน error

```go
func broken(r *http.Request) error {
    return lookup(r)
}

func fixed(r *http.Request) error {
    if problem := lookup(r); problem != nil {
        return problem
    }
    return nil
}
```

ใน broken การแปลงเกิดขึ้นตอน return เพราะชนิดผลลัพธ์ของฟังก์ชันคือ `error` ส่วน fixed ตรวจตอนที่ `problem` ยังเป็นพอยน์เตอร์ ถ้าไม่มีปัญหาจึงคืน `nil` โดยตรง ผู้เรียกทุกคนใช้ `if err != nil` ได้ตามเดิม ถ้าออกแบบฟังก์ชันค้นหาเองได้ ก็สามารถกำหนดให้คืน `error` และคืน nil ในเส้นทางสำเร็จตั้งแต่ต้น

## ทำไม errors.As สำเร็จแต่ยังต้องตรวจพอยน์เตอร์

```go
var target *lookupError
if errors.As(err, &target) && target != nil {
    // ใช้ target.detail ภายในบริการได้
}
```

`errors.As` ตรวจว่าพบ error ที่ตรงกับชนิดเป้าหมายหรือไม่ รวมถึงเมื่ออยู่ข้างใน error ที่ห่อด้วย `%w` สำหรับ typed nil ในตัวอย่างนี้ผลเป็น true และค่าที่กำหนดให้ target เป็น nil จึงต้องตรวจก่อนอ่านฟิลด์ ส่วน `n/a` หมายถึงไม่พบชนิดเป้าหมายเลย

เมธอด `Error()` ในแล็บตรวจ receiver ก่อนอ่านฟิลด์ เพื่อให้เรียกได้อย่างปลอดภัยแม้พอยน์เตอร์เป็น nil แต่ข้อความที่คืนไม่เปลี่ยนผลการเทียบ interface กับ nil

การเพิ่ม reflection ให้ middleware คอยเดาว่าพอยน์เตอร์ nil ทั้งหมดหมายถึงสำเร็จจะทำให้ชั้น HTTP ต้องรู้รายละเอียดของชนิด error ทุกตัว ต้องแยกชนิดที่เรียก `IsNil` ได้ และอาจมองเห็นเพียงตัวห่อที่มีค่าเมื่อใช้ `%w` นอกจากนี้ตัวเรียกอื่น เช่น worker ยังเห็น error เดิมอยู่ การแก้ที่ผู้ผลิตจึงทำให้ความหมายสอดคล้องกันทุกจุด

## ตรวจซ้ำ

```sh
go test -shuffle=on -count=100 -timeout=90s ./cmd/typednil
go test -race -shuffle=on -count=20 -cpu=1,4,9 -timeout=90s ./cmd/typednil
```

เทสต์ตรวจชนิดจริง การเทียบ nil การเรียก Error และผลของ errors.As ทั้งแบบตรงและแบบห่อ จากนั้นตรวจสถานะ เฮดเดอร์ และ body รวมถึงจำนวนครั้งที่เรียก endpoint ส่วนการทดสอบพร้อมกันใช้ 32 คำขอ แชร์เฉพาะ handler ที่ไม่มีสถานะร่วม แต่ละคำขอมี request และ recorder ของตัวเอง
