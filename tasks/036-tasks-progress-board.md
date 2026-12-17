---
id: 036
title: บอร์ดความคืบหน้า Feature → User Story → Task สร้างอัตโนมัติ
feature: infrastructure
kind: chore
status: review
week: 5
estimate: 0.5d
risk: low # low | medium | high (high = รอผู้ใช้โอเคแผนก่อนลงมือ)
depends_on: [033]
branch: docs/repo-restructure
prd: []
---

## เป้าหมาย

เปิดไฟล์เดียวแล้วเห็นว่าแต่ละ Feature และแต่ละ User Story ใน PRD เป็น done / in progress / todo โดยไม่ต้อง grep เอง และไม่ต้องอัปเดตด้วยมือ

## Acceptance Criteria

- [x] `pnpm tasks:board` สร้าง `docs/product/progress-board.md` ที่มีสรุปรวม แล้วแยกตาม Feature → Story (ชื่อ Story เต็มจาก PRD) พร้อมสถานะและลิงก์ Task
- [x] สถานะ Story คำนวณจาก `covers:` / `touches:` ใน frontmatter ของ Task ตามกติกาใน `tasks/README.md` ไม่นับเลข AC (เลือกแบบระดับ Story)
- [x] ข้อมูลที่ผิด (ไม่มี `feature:`, `kind:` ไม่ถูกต้อง, `covers:` ชี้ไป Story ที่ไม่มีใน PRD) ทำให้สคริปต์ error พร้อมบอกว่า Task ไหน
- [x] `pnpm tasks:board:check` ใช้ตรวจว่าไฟล์ตรงกับปัจจุบัน และ pre-commit hook สร้างบอร์ดใหม่ให้เมื่อ commit Task หรือ PRD
- [x] Test ของสคริปต์ (`pnpm test:scripts`) เขียนก่อนและผ่านครบ

## Notes

- เขียนด้วย Node ไม่มี dependency เพราะ root ใช้ pnpm อยู่แล้ว ผลลัพธ์ไม่มีวันที่หรือเวลา จึงไม่ทำให้ git diff เปลี่ยนโดยไม่จำเป็น
- บอร์ดอยู่ที่ `docs/product/` (ไม่ปนกับไฟล์ Task) และ `docs/` อยู่ใน `.prettierignore` อยู่แล้ว Prettier จึงไม่จัดตารางใหม่จนไม่ตรงกับที่สคริปต์สร้าง · Story ที่ done แล้วจะกลับเป็น in progress เมื่อมี Task ใหม่ที่ `covers:` และยังไม่ done (กรณี requirement เพิ่ม)
- กำหนดให้ Task ที่ทำ Story เสร็จเป็นตัวระบุ `covers:` ส่วน Task ที่ทำไปบางส่วนใช้ `touches:` พร้อมหมายเหตุได้ เช่น `"US-5.1 ขาด AC3 ..."` หมายเหตุแสดงบนบอร์ดเฉพาะตอน Story ยังไม่ done
- **ค่า `covers:` / `touches:` ของ Task เดิมผมร่างเองจาก Acceptance Criteria และ Notes ของแต่ละ Task ควรให้ผู้ใช้ตรวจ** โดยเฉพาะที่ตัดสินว่า "ยังไม่ครบ": US-3.2 (Activity ตอนแก้ Club), US-5.1 (AC3 Real-time) และ US-6.1 (ป้ายเกินเป้า)
- **พบระหว่างทำ:** ป้าย "เกินเป้า ✨" (US-6.1 AC3) ถูกยกจาก Task 012 ไป 015 แต่ไม่เคยถูกทำ จึงสร้าง Task 035
