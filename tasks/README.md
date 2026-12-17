# Tasks

เก็บงานทั้งหมดเป็นไฟล์ Markdown ไฟล์ละ 1 Task ทุกไฟล์อยู่ระดับเดียวกัน ไม่ย้ายโฟลเดอร์ตาม Feature หรือสถานะ

- **Task** คืองาน 1 ชิ้นที่ทำจบใน Branch เดียว ใน frontmatter ต้องมี `feature:` (ชื่อ Feature ตามรายการใน `scripts/tasks-board.mjs`) และ `kind:`
- **Feature** คือกลุ่มงานตาม F1–F12 ใน PRD (ทีมเรียก Feature ไม่ใช้คำว่า Epic) ไม่มีไฟล์และไม่มีสถานะของตัวเอง ดู Task ของ Feature ไหนให้ใช้ `grep -l "feature: check-in" tasks/*.md`

| `kind`  | ใช้เมื่อ                        |
| ------- | ---------------------------- |
| `story` | ทำ User Story หรือ AC ใน PRD  |
| `fix`   | แก้ Bug หรือสิ่งที่ Review พบ      |
| `chore` | งานโครงสร้าง ไม่เปลี่ยนสิ่งที่ผู้ใช้เห็น |
| `perf`  | ทำให้เร็วขึ้นโดยพฤติกรรมเหมือนเดิม  |

## ภาพรวมความคืบหน้า

ดูที่ [progress-board.md](../docs/product/progress-board.md) (สร้างอัตโนมัติ ห้ามแก้ด้วยมือ) แสดง Feature → User Story → Task พร้อมสถานะ done / in progress / todo

```bash
pnpm tasks:board          # สร้าง docs/product/progress-board.md ใหม่ (pre-commit hook ทำให้เองเมื่อ commit Task หรือ PRD)
pnpm tasks:board:check    # ตรวจว่าไฟล์ตรงกับปัจจุบัน
```

### กำหนดว่า Task ทำ Story ไหน (`covers:` และ `touches:`)

- `covers: [US-1.1]` Task นี้ทำ Story นี้ **เสร็จ** (ทำให้ Story เป็น done เมื่อ Task เป็น `done`) ถ้า Story ต้องใช้หลาย Task ให้ Task สุดท้ายเป็นตัวระบุ
- `touches: [US-3.2]` Task นี้ทำบางส่วนของ Story แต่ยังไม่ครบ ใส่หมายเหตุว่าขาดอะไรได้ เช่น `touches: ["US-5.1 ขาด AC3 (รอ Real-time)"]` หมายเหตุจะขึ้นบนบอร์ดจนกว่า Story จะ done
- Task ที่ไม่ได้ทำ Story ใน PRD (infra, fix, perf) ไม่ต้องใส่ทั้งสองอย่าง แต่ถ้าเกี่ยวข้องกับ Story ใส่ `touches:` ไว้ได้ จะขึ้นในรายการของ Story นั้น
- สคริปต์จะ error ถ้า `covers:` / `touches:` ชี้ไป Story ที่ไม่มีใน PRD หรือ `feature:` / `kind:` ไม่ถูกต้อง

### งานที่ยังไม่มี Task และไม่อยู่ใน User Story ใด

เขียนไว้ที่นี่เพราะบอร์ดมองไม่เห็น (ไม่มีใน PRD Section 4) เมื่อสร้าง Task ครอบคลุมแล้วให้ลบออก

- UI States ครบทุกหน้า (PRD 6.2) · Responsive ที่ 360 / 390 / 768 / 1280 px (7.2) · Animation M1–M7 และโหมดลดการเคลื่อนไหว (7.1)
- Deploy, Domain และ HTTPS (PRD Q4 ต้องตั้ง Proxy ให้ SSE และ WebSocket)

## การตั้งชื่อไฟล์

`NNN-<module>-<short-task>.md` เช่น `001-infra-scaffold-api.md` หรือ `005-auth-signup-login.md`

- `NNN` เป็นเลขเรียงต่อกันไปเรื่อย ๆ ห้ามใช้ซ้ำ แม้ Task เดิมจะถูกยกเลิกไปแล้ว
- `<module>` ใช้ชื่อเดียวกับที่ใช้ใน Branch และ Commit
- Task ใหม่ให้ใช้ชื่อ Feature เป็น `<module>` (เช่น `037-live-activity-sse-stream.md`) ส่วน Task เก่าที่ใช้ `infra` / `client` / `checkin` ไม่เปลี่ยนชื่อ เพราะผูกกับ Branch และ Commit ที่ Merge ไปแล้ว
- เลข 020–023 ไม่มีไฟล์ แต่ PRD อ้างถึงใน [C #36], [C #37], [C #40] (งาน F5 ส่วน Real-time, F8 และ F9) ตอนแตก Task ของ F8/F9 ให้ใช้เลขใหม่ และแก้ที่อ้างใน PRD ให้ตรง

## สถานะ

ระบุไว้ใน frontmatter ของแต่ละไฟล์

| สถานะ         | ความหมาย                               |
| ------------- | -------------------------------------- |
| `todo`        | ยังไม่เริ่ม                                |
| `in-progress` | กำลังทำ (ควรมีไม่เกิน 1 Task ในเวลาเดียวกัน) |
| `review`      | ทำเสร็จแล้ว รอคนรีวิวหรือทดสอบ              |
| `done`        | ผ่านแล้ว                                 |
| `blocked`     | ติดอยู่ ให้เขียนเหตุผลไว้ใน Notes             |

ไม่ต้องย้ายไฟล์ตามสถานะ ให้แก้ใน frontmatter อย่างเดียว

## วิธีหางานถัดไป

```bash
grep -l "status: todo" tasks/*.md            # ทุกงานที่ยังไม่เริ่ม
grep -l "feature: live-activity" tasks/*.md  # งานของ Feature เดียว
```

เลือก Task ที่เลขน้อยที่สุดและไม่มี `depends_on` ที่ยังไม่ `done`

## สร้าง Task ใหม่

คัดลอก [_template.md](_template.md) แล้วกรอกข้อมูล Task ที่ดีต้องเป็น **Vertical Slice** คือทำครบตั้งแต่ DB ถึง UI ทดสอบได้ด้วยตัวเอง และอ้างอิง ID ใน PRD (`US-x.x`, `ACx`, `BR-x`, `Ex`) แทนการคัดลอกข้อความมาซ้ำ
