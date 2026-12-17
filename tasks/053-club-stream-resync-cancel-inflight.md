---
id: 053
title: หน้า Club ยกเลิกการโหลดที่ค้างก่อนโหลดใหม่เมื่อ Stream resync (ไม่พลาดการเปลี่ยนแปลงตอนเปิดหน้า)
feature: live-activity
kind: fix
covers: []
touches: []
status: review
week: 5
estimate: 0.5d
risk: medium
depends_on: [020]
branch: fix/club-stream-resync-inflight
prd: [US-6.1, PRD-6.2]
---

## เป้าหมาย

ตอนเปิดหน้า Club ถ้า Stream เชื่อมต่อสำเร็จ (`resync`) ขณะข้อมูลหน้า Club / Check-in / ความคืบหน้ากำลังโหลดครั้งแรกอยู่ การโหลดใหม่ต้องเริ่มหลัง subscribe แล้วเสมอ ไม่ใช่รวมกับการโหลดเดิมที่อาจอ่าน DB ก่อน subscribe ("ข้อมูลหลัง Refresh ต้องตรงกับที่เห็นผ่าน Real-time")

## Scope

- [x] Web: `refresh()` ใน `apps/web/src/pages/club-page.tsx` (บรรทัด ~70–72) เรียก `invalidateQueries` อย่างเดียว ซึ่ง TanStack Query จะไม่ยกเลิก query ที่กำลังโหลดและยังไม่มี data แต่รวมเข้ากับการโหลดเดิม · แก้: `await qc.cancelQueries(...)` ก่อน `invalidateQueries` สำหรับ `clubKeys.all`, `checkInKeys.all`, `progressKeys.all` (แบบเดียวกับ `reload()` ใน `features/activity/api/use-activities.ts` ของ 021)

## Acceptance Criteria

- [x] เมื่อ `resync` มาถึงระหว่างการโหลดครั้งแรก มี request ใหม่เกิดหลัง `resync` เสมอ และข้อมูลที่แสดงมาจาก request นั้น

## Test ที่ต้องมี

- [x] Unit (`club-page.test.tsx`): ให้ request แรกค้าง แล้วส่ง `resync` → ต้องมี request ที่สองและแสดงผลของ request ที่สอง (fail ก่อนแก้)

## นอก Scope

- Activity Feed (แก้แล้วใน 021)

## Notes

- พบระหว่างทำ E2E ของ 021: Feed เจอปัญหานี้จริง (เห็นรายการไม่ครบเมื่อ Check-in เกิดระหว่างเปิดหน้า) จึงแก้ใน 021 เฉพาะ Feed ส่วนหน้า Club เป็นโค้ดของ 020 จึงแยกเป็น Task ใหม่ตามกติกา "เจองานนอก Scope → สร้าง Task ใหม่"
- ผลที่ทำ: `refresh()` เรียก `cancelQueries` ก่อน `invalidateQueries` ทีละ key (`clubKeys.all`, `checkInKeys.all`, `progressKeys.all`) · Test อยู่ใน `club-page.test.tsx` (ให้ request แรกของ `/progress` ค้าง แล้วส่ง `ready` → ต้องมี request ที่สอง) fail ก่อนแก้ ผ่านหลังแก้
- ไม่แตะ E2E และไม่มี UI ใหม่ จึงไม่มีข้อที่รอคุณยืนยัน
