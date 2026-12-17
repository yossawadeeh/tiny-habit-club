# เอกสาร Tiny Habit Club

Web App ให้แฟนหรือเพื่อน (ไม่เกิน 30 คน) รวมกลุ่มเป็น Private Club เพื่อทำ Habit เดียวกัน (1 Club = 1 Habit) เข้าร่วมด้วย Invite Link แล้ว Check-in ทุกวันพร้อมรูปและข้อความได้ เป้ามี 3 แบบ คือทุกวัน, X ครั้งต่อสัปดาห์ และ X ครั้งต่อเดือน Streak นับเป็นจำนวนรอบที่ถึงเป้าติดกัน Core Value คือ Accountability: เห็นว่าเพื่อนทำแล้วหรือยัง และคุยกันได้แบบ Real-time

## อ่านอะไร เมื่อไร

| อยากรู้ | อ่าน |
|---|---|
| ระบบต้องทำอะไร (แหล่งความจริงหลัก) | [product/requirements.md](product/requirements.md) ค้นด้วย ID เช่น `US-6.1`, `BR-S`, `E16` |
| ข้อ `[C #n]` ตัดสินเมื่อไร จาก Task ไหน | [product/decision-history.md](product/decision-history.md) |
| หน้าตาแต่ละหน้า | [product/mockups/](product/mockups/) (เปิดใน Browser) ถ้าไม่ตรงกับ PRD ให้ยึด PRD |
| ทำไมเลือก Stack หรือวิธีนี้ | [technical-decisions/](technical-decisions/) (ADR) |
| ทำงาน 1 Task ตั้งแต่ต้นจนจบอย่างไร | [how-we-work/workflow.md](how-we-work/workflow.md) |
| เมื่อไรถือว่าเสร็จ จุดตรวจรายสัปดาห์ และจุดเสี่ยง | [how-we-work/definition-of-done.md](how-we-work/definition-of-done.md) |
| มีงานอะไรบ้าง แต่ละ Feature เหลืออะไร | [product/progress-board.md](product/progress-board.md) (บอร์ด Feature → Story → Task) และกติกาที่ [../tasks/README.md](../tasks/README.md) |
| ข้อบังคับที่ห้ามพลาด และคำสั่งที่ใช้บ่อย | [../CLAUDE.md](../CLAUDE.md) |

## โครงสร้าง

```
docs/
├── product/               ระบบต้องทำอะไร: PRD, ประวัติการตัดสินใจ, บอร์ดความคืบหน้า, Mockup
├── technical-decisions/   ADR เลขเรียงตามเวลา ห้ามแก้ฉบับเก่า ให้เขียนฉบับใหม่แทน
├── how-we-work/           วิธีทำงานและ Definition of Done
└── archive/               เอกสารที่ใช้เสร็จแล้ว เก็บไว้ดูประวัติ ไม่อัปเดตอีก
```

- เรื่องที่ยังเปิดอยู่ (เช่น ที่ Deploy) ดู PRD Section 15
- โน้ตส่วนตัวเก็บที่ `notes/` ที่ root ของโปรเจกต์ (อยู่ใน `.gitignore` ไม่ขึ้น git)
