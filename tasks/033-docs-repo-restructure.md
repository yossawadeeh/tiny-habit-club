---
id: 033
title: จัดโครงสร้างเอกสารใหม่ ตั้งชื่อให้อ่านรู้เรื่อง และเปลี่ยน issues เป็น tasks
feature: infrastructure
kind: chore
status: review
week: 5
estimate: 0.5d
risk: low # low | medium | high (high = รอผู้ใช้โอเคแผนก่อนลงมือ)
depends_on: []
branch: docs/repo-restructure
prd: []
---

## เป้าหมาย

เปิด `docs/` หรือ `tasks/` แล้วรู้ทันทีว่าไฟล์ไหนใช้ทำอะไร และดูได้ว่าแต่ละ Feature ใน PRD มี Task อะไรแล้วและยังขาดอะไร

## Acceptance Criteria

- [x] `docs/` แบ่งเป็น `product/`, `technical-decisions/`, `how-we-work/`, `archive/` และมี `docs/README.md` บอกว่าอ่านอะไรเมื่อไร
- [x] ชื่อไฟล์ไม่ใช้ตัวย่อที่ต้องรู้มาก่อน: PRD → `product/requirements.md`, `adr/` → `technical-decisions/`, `look-d/Daily*.dc.html` → `product/mockups/*.dc.html`
- [x] ตารางการตัดสินใจหลัง v1.0 ย้ายจากหัว PRD ไป `product/decision-history.md` ครบทุกแถว
- [x] เนื้อหาของ Handoff ที่ยังใช้ (จุดตรวจรายสัปดาห์, จุดเสี่ยง, DoD) อยู่ที่ `how-we-work/definition-of-done.md` ตัว Handoff และ p-review ย้ายไป `archive/`
- [x] เปลี่ยน `issues/` เป็น `tasks/` และคำว่า Issue เป็น Task ทั้งระบบ (CLAUDE.md, docs, PRD, Task ทุกไฟล์, comment ในโค้ด และ memory)
- [x] ทุก Task มี `feature:` กับ `kind:` และมีบอร์ดภาพรวม Feature → Story ที่ `docs/product/progress-board.md` (ทำใน Task 036) (ทีมใช้คำว่า Feature ไม่ใช้ Epic ไม่มีไฟล์แยกต่อ Feature)
- [x] ลิงก์และ path เดิมทุกที่ (CLAUDE.md, Task, ADR, โค้ด Web, Mockup ที่ลิงก์หากัน) ชี้ไปที่ใหม่ ไม่มีลิงก์ Markdown เสีย
- [x] โน้ตส่วนตัวอยู่ที่ `notes/` และอยู่ใน `.gitignore`

## Notes

- ไม่เปลี่ยนชื่อไฟล์ Task เก่า เพราะผูกกับ Branch และ Commit ที่ Merge ไปแล้ว Task ใหม่ให้ใช้ชื่อ Feature เป็น module
- เคยลองแยกเป็น 1 ไฟล์ต่อ Feature แล้วตัดออก เพราะต้องดูแล 14 ไฟล์และข้อมูลซ้ำกับ field `feature:`
- `DailyStates` ตั้งชื่อใหม่เป็น `error-and-special-states` ตามหัวข้อของไฟล์ ("สถานะพิเศษและ Error") และ `checkin` เป็น `check-in` ให้ตรงกับชื่อ Feature
- ไม่แตก PRD เป็นหลายไฟล์ เพราะ BR และ Edge Case ใช้ร่วมกันหลาย Feature บอร์ด `docs/product/progress-board.md` ทำหน้าที่เป็นมุมมองราย Feature แทน
- **ที่พบระหว่างทำ (นอก Scope):** F8–F12 ยังไม่มี Task เลย (F9, F10 ห้ามตัด) และเลข 020–023 ที่ PRD อ้างถึงไม่มีไฟล์ ควรแตก Task ของสัปดาห์ 3–4 เป็นงานถัดไป
