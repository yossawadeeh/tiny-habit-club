---
id: NNN
title: <ชื่องานสั้น ๆ>
feature: <ชื่อ Feature เช่น check-in ดูรายการใน scripts/tasks-board.mjs>
kind: story # story | fix | chore | perf
covers: [] # Story ที่ Task นี้ทำเสร็จ เช่น [US-6.1]
touches: [] # Story ที่ทำบางส่วน เช่น ["US-5.1 ขาด AC3"]
status: todo
week: 1
estimate: 1d
risk: low # low | medium | high (high = รอผู้ใช้โอเคแผนก่อนลงมือ)
depends_on: []
branch: <type>/<module>-<short-task>
prd: [US-x.x, BR-x, Ex]
---

## เป้าหมาย

<ทำ Task นี้เสร็จแล้ว ผู้ใช้ทำอะไรได้ หรือระบบได้อะไรเพิ่ม 1–3 บรรทัด>

## Scope

- [ ] API: ...
- [ ] DB / Migration: ...
- [ ] UI: ...

## Acceptance Criteria

อ้างอิง AC ใน PRD และเพิ่มเฉพาะเกณฑ์ทางเทคนิคที่ PRD ไม่ได้เขียนไว้

- [ ] US-x.x AC1: ...
- [ ] ...

## Test ที่ต้องมี

- [ ] ...

## นอก Scope

- ...

## Notes

<การตัดสินใจระหว่างทำ, สิ่งที่ติด, ลิงก์ PR>
