---
id: 050
title: ตรวจรวมก่อนปิด MVP (Test ครบ BR/Edge Case, AC ทุกข้อ, จุดตรวจท้ายสัปดาห์)
feature: infrastructure
kind: chore
status: todo
week: 6
estimate: 1d
risk: medium
depends_on:
  [
    020,
    021,
    022,
    023,
    029,
    030,
    031,
    032,
    035,
    049,
    039,
    040,
    041,
    042,
    043,
    044,
    045,
    046,
    047,
    052,
    053,
    054,
    055,
    056,
  ]
branch: chore/infra-mvp-final-audit
prd: [PRD-4, PRD-6.2, PRD-7, PRD-8, PRD-9]
---

## เป้าหมาย

ยืนยันว่า MVP เสร็จตาม [definition-of-done.md](../docs/how-we-work/definition-of-done.md) ด้วยหลักฐาน ไม่ใช่ความรู้สึก

## Scope

- [ ] ตาราง Traceability ใน Notes: ทุก BR (Section 8) และ E1–E21 (Section 9) → ชื่อ Test ที่ครอบคลุม ช่องที่ไม่มี Test ให้เขียน Test เพิ่ม (ถ้าเป็นงานใหญ่ สร้าง Task ใหม่)
- [ ] ทุก AC ใน Section 4 → Task ที่ทำ และสถานะบนบอร์ด ([progress-board.md](../docs/product/progress-board.md) ต้องเป็น done ทุก Story)
- [ ] รันจุดตรวจท้ายสัปดาห์ 1–5 ซ้ำทั้งหมดบน `develop` (สมัคร→สร้าง Club→เพื่อนเข้าร่วม · รอบ/เป้า/Streak · ปิดเน็ตแล้วต่อใหม่ · Chat ส่งซ้ำหลังหลุด, หลายแท็บออนไลน์ · 4 ความกว้างจอ + ลดการเคลื่อนไหว)
- [ ] ตรวจข้อบังคับใน CLAUDE.md: ไม่มี `time.Now()` ฝั่ง API, ไม่คำนวณ "วันนี้" จาก Client, ทุก Route มี `.Doc(...)`, ข้อความ UI ภาษาไทย, รูปแบบวันที่ตาม 7.3
- [ ] รัน test, typecheck, lint, integration และ E2E ทั้งหมด แนบผลจริง
- [ ] ปิด Open Questions ที่เหลือใน PRD Section 15 และอัปเดตลิสต์ "รอคุณยืนยัน" ที่ค้าง

## Acceptance Criteria

- [ ] ตาราง Traceability ไม่มีช่องว่าง · บอร์ดทุก Story เป็น done · จุดตรวจทุกสัปดาห์ผ่าน

## นอก Scope

- ฟีเจอร์ใหม่ หรือ Should/Could Have (Section 13) — สร้าง Task ใหม่แทน

## Notes
