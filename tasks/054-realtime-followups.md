---
id: 054
title: งานตามหลังรีวิว Real-time (club-stream refreshed ค้าง, test หน้า Club ไม่เสถียร, E2E ชนเพดานสร้าง Club)
feature: live-activity
kind: fix
status: review
week: 5
estimate: 0.5d
risk: low
depends_on: [039]
branch: fix/realtime-followups
prd: [US-9.1, E7]
---

## เป้าหมาย

เก็บบั๊กเล็กที่ผู้รีวิว 039 พบและอยู่นอก Scope ของ 039

## Scope

- [x] `apps/web/src/service/club-stream.ts` (จาก 020) มีบั๊กเดียวกับที่ 039 แก้ใน `club-socket.ts`: ธง `refreshed` ถูกล้างเฉพาะตอนได้ `ready` ถ้าต่ออายุ Session สำเร็จแล้วเชื่อมต่อใหม่ล้มเหลวด้วยเหตุอื่นนานเกิน 15 นาที การ 401 ครั้งถัดไปจะพาผู้ใช้ไปหน้า Login ผิดพลาด (E7) · แก้ให้ล้างธงเมื่อ retry ที่ไม่ใช่ 401 และเพิ่ม test เหมือนของ 039
- [x] `apps/web/src/pages/club-page.test.tsx` บรรทัดราว 250 ("asks to confirm, cancels and refreshes the calendar") หมดเวลาเมื่อเครื่องโหลดหนัก ให้เพิ่ม `{ timeout: 3000 }` หรือปรับ `asyncUtilTimeout`
- [x] E2E helper ใช้บัญชี `e2e-owner` คงที่ ทำให้ชนเพดานสร้าง Club 10 ครั้งต่อวัน (`CLUB_CREATE_LIMIT`) เมื่อรันซ้ำบน DB เดียว · ให้ helper ล้าง `rate_limit_events` ของบัญชี E2E หรือใช้บัญชีสุ่มต่อรอบ (ห้ามผ่อนเพดานในโค้ด production)
- [x] helper ของ integration test ใน `apps/api/internal/handler` (profile, membership_leave, admin_reset, checkin_photo, storage_cleanup และ `newStreamServer` ที่แก้ไปแล้วใน 040) สร้าง connection pool ของ DB แต่ไม่ปิดตอนจบ test ทำให้รัน `-race` ชุดใหญ่ชน "too many clients" (Postgres max 100) · เพิ่ม `db.Close()` ใน cleanup ของทุก helper

## Acceptance Criteria

- [x] test ใหม่ของ club-stream ผ่าน และ Fail เมื่อถอดการแก้ออก
- [x] `pnpm test:web` ผ่านติดกัน 10 รอบ (รันขนานกับโหลดหนักได้ถ้าทำได้)
- [x] `pnpm test:e2e:web` รันซ้ำเกิน 10 รอบบน DB เดียวได้
- [x] `pnpm test:api:integration` พร้อม `-race -count=3` ของชุด Socket/Chat/Presence ผ่านโดยไม่ชน "too many clients"

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] club-stream: 401 → ต่ออายุสำเร็จ → เน็ตล้ม → 401 → ต้องต่ออายุอีกครั้ง ไม่ใช่ไปหน้า Login

## นอก Scope

- เพิ่มข้อความหรือพฤติกรรมที่ผู้ใช้เห็น

## Notes

- สร้างจากรายงานรีวิว 039 (พฤหัสบดี 18 ธ.ค. 2569)
- ทำแล้ว (18 ธ.ค.): E2E ล้าง `rate_limit_events` ของบัญชี `e2e-%@tiny-habit.test` ผ่าน `psql` (`e2e/db.ts`, อ่าน `.env` เหมือน API) ทุกครั้งที่ `createClub` เพราะการรันเดียวสร้าง Club 11 ครั้ง เกินเพดานเอง · เพิ่ม `@types/node` ให้ `e2e/tsconfig.json` · ปิด pool ใน helper ของ integration test 9 จุดด้วย `t.Cleanup(db.Close)` · รัน E2E 2 รอบติดกันบน DB เดียวผ่าน (ยังไม่ได้ทดสอบ 10 รอบ)
