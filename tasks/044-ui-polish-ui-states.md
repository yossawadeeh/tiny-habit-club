---
id: 044
title: UI States ครบทุกหน้า (Skeleton, Empty, Toast, Error) ตาม PRD 6.2
feature: ui-polish
kind: story
status: todo
week: 5
estimate: 1d
risk: medium
depends_on: [022, 023, 040]
branch: feat/ui-polish-ui-states
prd: [PRD-6.2, PRD-6]
---

## เป้าหมาย

ทุกหน้าในรายการหน้าจอ (Section 6) มีสถานะครบตาม 6.2: ไม่มีหน้าว่างตอนโหลด, มี Empty state เชิญชวน, Toast หลังทำสำเร็จ และข้อความ Error ภาษาไทย

## Scope

- [ ] ไล่ทุกหน้าเทียบตาราง 6.2 และ Mockup ทำเป็นตารางใน Notes (หน้า × State: มี/ขาด)
- [ ] เติมส่วนที่ขาด: Skeleton, Empty state พร้อมปุ่มคัดลอก Invite Link (Activity, Chat), Toast ~3 วินาที, ดูรูปเต็มจอปิดด้วย ✕/Esc, Error/ลองใหม่
- [ ] ข้อที่ PRD ไม่ระบุ ให้เลือกตามที่แนะนำและจดในลิสต์รอยืนยัน

## Acceptance Criteria

- [ ] ทุกแถวในตาราง 6.2 มีในทุกหน้าที่เกี่ยวข้อง (ตารางใน Notes ไม่มีช่องขาด)

## Test ที่ต้องมี

- [ ] Web unit: Skeleton ตอนโหลด, Empty state, Toast หายเอง (fake timers) ของหน้าที่เติมใหม่

## นอก Scope

- Responsive (045), Animation (046–047)

## Notes
