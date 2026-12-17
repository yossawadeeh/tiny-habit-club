---
id: 008
title: สร้าง Club และหน้า Home รายการ Club
feature: club
kind: story
covers: [US-3.1]
touches: [US-3.3]
status: done
week: 1
estimate: 1d
risk: medium
depends_on: [004, 003]
branch: feat/club-create-home
prd: [US-3.1, US-3.3, BR-M, BR-L]
---

## เป้าหมาย

ผู้ใช้สร้าง Club พร้อมเป้า 3 แบบและ Emoji ได้ แล้วเห็นรายการ Club ของตัวเองที่หน้า Home

## Scope

- [x] Table `clubs`, `club_memberships` (role owner/member) และ `club_goals` ที่เก็บเป้าแบบมีวันที่เริ่มมีผล (เตรียมไว้สำหรับ 009 และ F7)
- [x] ชุด Emoji 20 ตัวพร้อมชื่อกิจกรรม (ค่าเริ่มต้น 🌱)
- [x] API สร้าง Club และรายการ Club ของฉัน
- [x] หน้าสร้าง Club, หน้า Home และรายการ "CLUB ของฉัน" ในเมนูซ้าย

## Acceptance Criteria

- [x] US-3.1 AC1–AC6
- [x] US-3.3 ในส่วนแสดง Emoji, ชื่อ และเป้าหมาย พร้อมข้อความเป้าตามตัวอย่างใน AC3 ของ US-3.1
- [x] BR-M3 ห้ามเกิน 20 Club ต่อคน และ BR-L สร้างได้ไม่เกิน 10 Club ต่อวันต่อคน

## Test ที่ต้องมี

- [x] ค่าขอบของชื่อ (1, 50, 51 ตัวอักษร), คำอธิบาย (300, 301), X ต่อสัปดาห์ (0, 1, 7, 8) และ X ต่อเดือน (0, 1, 28, 29)
- [x] Club ที่ 21 ถูกปฏิเสธ และ Club ที่ 11 ในวันเดียวกันถูกปฏิเสธ
- [x] ผู้สร้างเป็น Owner และเป็นสมาชิกคนแรก

## นอก Scope

- สถานะ Check-in, ความคืบหน้า, Streak และการเรียงตามความเสี่ยงในหน้า Home (US-3.3 AC1–AC3 ส่วนนี้ทำหลัง F6/F7 ในสัปดาห์ 2)

## Notes

**แผน:** ตาราง `clubs`, `club_members` (1 แถวต่อการเข้าร่วม 1 ครั้ง), `club_goals` (ประวัติเป้า + `effective_from`) → usecase พร้อม Test ก่อน → repository ที่ล็อกแถว user ใน transaction → `POST/GET /api/clubs`, `GET /api/clubs/:clubId` → หน้า Home, หน้าสร้าง Club และรายการ Club ในเมนูซ้าย

**ผลตรวจ (พ. 2 ธ.ค. 2569):**

- **TDD:** club usecase 9 test เขียนก่อน → stub → fail ทั้ง 9 → เขียนโค้ด → ผ่าน
- `pnpm test:api:integration` ผ่านทั้งหมด รวม Test กับ Postgres จริง: เลือกเป้าที่มีผลวันนี้กับเป้าที่รอมีผลได้ถูก · คนนอกเปิด Club ไม่ได้ · **สร้างพร้อมกัน 8 request ขณะที่เพดานคือ 3 → สำเร็จพอดี 3** (ล็อกแถว user ใช้ได้จริง)
- `pnpm lint:api` ผ่าน · `pnpm test:web` → 12 files, **63 passed** · `typecheck:web`, `lint:web`, `build` ผ่าน
- ทดสอบผ่าน HTTP จริง: สร้าง Club (ชื่อมีช่องว่างหัวท้ายถูกตัด) → `201` และ `startDate`/`effectiveFrom` เป็นวันนี้ตามเวลาไทย · เป้าเดือน 29 → `400 GOAL_INVALID` · คนอื่นเปิด Club → `404 CLUB_NOT_FOUND` · ไม่ Login → `401`

**การตัดสินใจระหว่างทำ:**

- `club_members` เก็บ 1 แถวต่อการเข้าร่วม 1 ครั้ง (ออกแล้วตั้ง `left_at` และเข้าใหม่จะได้แถวใหม่) เพื่อให้ Streak เริ่มนับใหม่ตาม A6 และมี unique index ให้ active ได้ทีละแถว
- `club_goals` เก็บประวัติพร้อม `effective_from` เป้าปัจจุบันคือแถวล่าสุดที่ `effective_from <= วันนี้` และแถวในอนาคตคือเป้าที่รอมีผล (ใช้ต่อใน 009 และ F7) DB บังคับช่วง X ด้วย CHECK
- เป้า "ทุกวัน" เก็บ target = 1 เสมอ แม้ client ส่งค่าอื่นมา
- เพดาน 20 Club: ล็อกแถว user (`SELECT ... FOR UPDATE`) ใน transaction ก่อนนับ
- เพดานสร้าง 10 Club ต่อวัน นับตั้งแต่ 00:00 เวลาไทย (ไม่ใช่ 24 ชั่วโมงย้อนหลัง) และนับเฉพาะครั้งที่สร้างสำเร็จ
- ชุด Emoji 20 ตัวใช้ตาม Mockup และมีทั้งฝั่ง Go (`shared/constants/club.go`) และ Web (`club-emojis.ts`) ซึ่งต้องแก้ให้ตรงกันทั้งสองที่
- คนที่ไม่ได้เป็นสมาชิกได้ 404 เหมือน Club ที่ไม่มีอยู่จริง (ไม่บอกว่ามี Club นี้)
- หลังสร้างเสร็จไปที่ `/clubs/:id` (ตอนนี้ยังเป็น placeholder จนถึงสัปดาห์ 2)

**ยังไม่ได้ทำ (ตามที่ระบุใน "นอก Scope" ของ task):** ตัวเลขในการ์ดหน้า Home (Check-in วันนี้, ความคืบหน้ารอบนี้, จำนวนคนที่ทำแล้ว, Streak, ปุ่ม Check-in, การเรียงตามความเสี่ยง) รอ F6/F7 ในสัปดาห์ 2 ตอนนี้การ์ดแสดง Emoji, ชื่อ, เป้า, จำนวนสมาชิก และปุ่ม "ดู Club"

**จุดที่ควรรีวิว:** `apps/api/migrations/20261202030000_create_clubs.up.sql` (โครงสร้างที่ F7 จะใช้ต่อ), `apps/api/internal/repository/club.implem.go`, `apps/web/src/features/clubs/components/create-club-form.tsx`
