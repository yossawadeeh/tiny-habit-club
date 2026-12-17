---
id: 020
title: SSE Stream ของ Club (ตรวจสิทธิ์, Resume ไม่พลาดไม่ซ้ำ, ตัดสิทธิ์ทันที) และการ์ดวันนี้อัปเดตสด
feature: live-activity
kind: story
covers: []
touches:
  [
    "US-9.1 ส่วน Stream: AC4–AC7 ครบ, AC3 เฉพาะเหตุการณ์ Check-in (Feed UI/AC1/AC2/AC8 อยู่ 021–023)",
    "US-1.2 AC4 ส่วน SSE (ส่วน WebSocket อยู่ F10)",
  ]
status: review
week: 5
estimate: 1d
risk: high # high = รอผู้ใช้โอเคแผนก่อนลงมือ
depends_on: [012, 015, 024, 025, 026]
branch: feat/activity-sse-stream
prd:
  [
    US-9.1,
    US-7.1,
    US-6.1,
    US-1.2,
    US-5.1,
    US-5.2,
    US-5.3,
    RT-S1,
    RT-S2,
    RT-S3,
    RT-S4,
    RT-S5,
    RT-S6,
    RT-S7,
    E5,
    E6,
    E12,
    E17,
    PRD-10,
  ]
---

## เป้าหมาย

เปิดหน้า Club ค้างไว้ แล้วเห็นเพื่อน Check-in / ยกเลิก / แก้ข้อความ ภายใน 2 วินาทีโดยไม่ต้อง Refresh เมื่อเน็ตหลุดแล้วต่อใหม่ได้เหตุการณ์ที่พลาดครบและไม่ซ้ำ และคนที่ออก ถูกลบ หรือ Club ถูกลบ ถูกตัดออกจาก Stream ทันที (Handoff จุดเสี่ยงข้อ 3) เป็นท่อกลางที่ 021–023 ใช้ต่อ

## Scope

- [x] DB / Migration: ตาราง log เหตุการณ์ต่อ Club (เช่น `club_events`: `club_id` FK `ON DELETE CASCADE`, `seq` เรียงต่อ Club, `type`, `payload` JSONB, `created_at`) เขียนใน **transaction เดียวกับการเปลี่ยนแปลง** แล้วค่อยแจ้ง Hub หลัง commit · เพิ่มตารางนี้ใน Integration test การลบ Club ของ 026
- [x] Hub ในโปรเซสเดียว (Server เดียวตาม PRD 7): subscribe ต่อ Club, หลายแท็บของคนเดียวกันได้รับทุกแท็บ (E17)
- [x] API `GET /api/clubs/:clubId/stream` (`text/event-stream`) พร้อม `.Doc(...)`:
  - ผ่าน cookie middleware ของเรา และตรวจว่าเป็นสมาชิก active **ก่อนส่ง byte แรก** คนนอกได้ 404 แบบเดียวกับ Club ไม่มีอยู่ (E12, RT-S5)
  - ทุกเหตุการณ์มี `id:` = ลำดับของ Club (RT-S3) และรับ `Last-Event-ID` (header หรือ query) เพื่อส่งเหตุการณ์ที่พลาด**ก่อน**เหตุการณ์สด โดยไม่ซ้ำและไม่ขาด
  - พลาดเกิน 100 รายการ หรือเก่ากว่า 10 นาที หรือเก่ากว่าที่เก็บไว้ → ส่งเหตุการณ์ `reset` ให้ Client โหลดข้อมูลใหม่ทั้งหมด (US-9.1 AC5, RT-S4)
  - Heartbeat (comment) ทุก ~25 วินาที (RT-S6)
  - Session ถูก revoke (Logout, เปลี่ยนรหัสผ่าน) → ปิด Stream ของ Session นั้นทันทีผ่าน `shared/events.SessionRevocations` ที่มีอยู่ (US-1.2 AC4) · Session หมดอายุ → ปิด Stream (RT-S7)
- [x] เหตุการณ์ Check-in: `checkin.created` (รวมย้อนหลัง), `checkin.deleted`, `checkin.updated` (แก้ข้อความ ไม่สร้าง Activity ใหม่ — US-6.1 AC1.4) จาก usecase ของ 012–014
- **ตัดสิทธิ์ทันที → ย้ายไป Task 049** (ต่อยอด 024–026 ซึ่งทำเสร็จก่อนแล้วและตอนนี้ใช้ 404 ที่ request ถัดไปแทน):
  - event ในโปรเซส เช่น `shared/events.MembershipRevoked{clubID, userID, reason: left|removed}` และ `ClubDeleted{clubID}` ที่ usecase ของ 024 (ออก), 025 (ลบสมาชิก) และ 026 (ลบ Club) publish หลัง commit ออกแบบให้ WebSocket (F10/F11 สัปดาห์ 4) subscribe ต่อได้
  - คนที่ออกหรือถูกลบ: ทุก Stream ของผู้ใช้นั้นใน Club นั้นได้ `access.revoked` แล้วปิดทันที (US-5.1 AC3, US-5.2 AC2, PRD 10)
  - สมาชิกที่เหลือได้ `member.left` / `member.removed` ผ่าน log (refetch การ์ดวันนี้และเป้าของรอบ — US-5.1 AC5)
  - Club ถูกลบ: ส่ง `club.deleted` ตรงไปยังทุก Stream ของ Club ผ่าน Hub (ไม่ผ่าน log เพราะ 026 ลบไปแล้ว) แล้วปิดทั้งหมด (US-5.3 AC3)
- [x] Web: ตัวเชื่อม Stream ระดับหน้า Club (1 Stream ต่อ Club ที่เปิดดู — RT-S1) จำ `lastEventId`, ต่อใหม่อัตโนมัติแบบเว้นระยะเพิ่มขึ้น (NFR Resilience), เมื่อ `reset` ให้ refetch ทุก query ของ Club
- [x] Web: เหตุการณ์ Check-in (สมาชิก → 049) → invalidate การ์ด "วันนี้ของ Club" และกล่อง "🎯 เป้าของรอบนี้" (US-7.1 AC4, US-9.1 AC4) ข้อมูลยังมาจาก API เสมอ (Real-time เป็นแค่ตัวแจ้ง)
- ~~Web: `access.revoked`~~ → 049 · → Dialog "คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว" แล้วพากลับ Home (ทั้งออกเองในแท็บอื่นและถูกลบ) · `club.deleted` → "Club นี้ถูกลบแล้ว" แล้วพากลับ Home และ Club หายจากเมนูซ้ายและหน้า Home (E6)
- [x] Web: แถบ "กำลังเชื่อมต่อใหม่… ข้อมูลอาจไม่ล่าสุด" ตาม `docs/product/mockups/interactions.dc.html` เมื่อหลุด และหายเองเมื่อต่อได้ (US-9.1 AC6)
- [x] **ตั้งค่า Playwright ครั้งแรก** ใน `apps/web` (config, สคริปต์ `pnpm test:e2e:web`, เตรียมผู้ใช้และ Club ผ่าน API) ตามนโยบาย E2E: ใช้เฉพาะ Flow Real-time

## Acceptance Criteria

- [x] US-9.1 AC3 (เหตุการณ์ Check-in), AC4, AC5, AC6, AC7 · US-7.1 AC4 · US-6.1 AC4 (เห็น Check-in ของเพื่อนภายใน 2 วินาที) · US-1.2 AC4 (ส่วน SSE)
- ~~US-5.1 AC3 และ US-5.2 AC2 (ส่วน Real-time) · US-5.3 AC3 · E6 · ข้อความกรณีถูกตัดสิทธิ์ตาม E5~~ → 049
- [x] RT-S1, RT-S3–RT-S7 · E12 · E17 (RT-S2 เฉพาะ Check-in: Reaction/สมาชิก/Club อยู่ 022, 023, 049)
- ~~Stream ของคนที่ออก/ถูกลบ หรือของ Club ที่ถูกลบ ปิดภายใน 2 วินาที~~ → 049 (020 ตรวจสมาชิกซ้ำทุก Heartbeat แล้ว จึงปิดภายใน ~25 วินาทีระหว่างนี้)
- [x] คนนอก Club หรือไม่ Login เปิด Stream ไม่ได้ และไม่ได้รับข้อมูลใดเลยแม้แต่ชื่อ Club
- [x] ข้อมูลหลัง Refresh ตรงกับที่เห็นผ่าน Stream เสมอ (เหตุการณ์แค่ invalidate query ข้อมูลมาจาก API)

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] **Integration (Go, Postgres จริง):** ต่อ Stream → สร้าง 5 เหตุการณ์ → ตัด → สร้างอีก 5 → ต่อใหม่ด้วย `Last-Event-ID` → ได้ 5 รายการที่พลาด ตามลำดับ ไม่ซ้ำ แล้วตามด้วยเหตุการณ์สด
- [x] **Integration:** 2 transaction เขียนเหตุการณ์ของ Club เดียวกันพร้อมกัน → ลำดับ `seq` ตรงกับลำดับที่ commit (ไม่มีกรณีที่ Client เห็น 11 ก่อน 10 แล้วพลาด 10)
- [x] พลาด 101 รายการ / `Last-Event-ID` เก่ากว่า 10 นาที → ได้ `reset`
- [x] คนนอก Club → 404 ไม่มี body ของ Club · ไม่ Login → 401 (E12)
- [x] Logout ขณะเปิด Stream → Stream ปิด · 2 แท็บของคนเดียวกันได้เหตุการณ์ทั้งคู่ (E17)
- ~~**Integration:** เปิด Stream 2 แท็บ → ออก (024) → ทั้งสองได้ `access.revoked` แล้วปิด · ต่อใหม่ได้ 404 · สมาชิกอื่นได้ `member.left` · ถูกลบ (025) → แบบเดียวกันและสมาชิกอื่นได้ `member.removed`~~ → 049
- ~~**Integration:** สมาชิก 2 คนเปิด Stream → ลบ Club (026) → ได้ `club.deleted` แล้วปิด · ต่อใหม่ได้ 404~~ → 049
- [x] Heartbeat ถูกส่งเมื่อเงียบ (ใช้ `utils.Clock` / interval ที่ฉีดได้ ไม่ sleep จริง)
- [x] Web: ตัวเชื่อม Stream ต่อใหม่พร้อม `lastEventId` ล่าสุด, เว้นระยะเพิ่มขึ้น, `reset` แล้ว refetch, แถบ "กำลังเชื่อมต่อใหม่…" แสดงและหาย, ~~`access.revoked` / `club.deleted` แล้วไป Home~~ → 049
- [x] ~~E2E E6~~ → ย้ายไป 049 · **E2E (Playwright):** ตั้งค่า Playwright และ smoke 1 เคส (B เห็น Check-in ของ A ภายใน 2 วินาที) · เดิม: B เปิดหน้า Club → Owner ลบ Club → B เห็น "Club นี้ถูกลบแล้ว" และไปหน้า Home ภายใน 2 วินาที (E6)

## นอก Scope

- Activity Feed UI, API รายการย้อนหลัง และ E2E หลุดแล้วต่อใหม่ (021)
- Activity rows ของสมาชิกและการแก้ Club (022), Reaction (023)
- ปิด WebSocket ของ Chat/Presence (F10/F11 สัปดาห์ 4 subscribe event เดียวกัน)
- Animation M2/M3 (สัปดาห์ 5–6) · Presence (F11) · หน้า Home ไม่ Stream (PRD 12.3)

## Notes

- **งบเวลา:** สัปดาห์ 3 รวม 020–026 ≈ 5.5d เทียบกับ 3.5d ใน PRD Section 13 (F5 1d + F8 0.5d + F9 2d) ผู้ใช้ยอมรับที่เกินแล้ว (อา. 13 ธ.ค. 2569)
- **ลำดับทำ:** 024–026 ทำก่อน Issue นี้ ต่อจาก 016 (ผู้ใช้ตัดสิน อา. 13 ธ.ค. 2569) Issue นี้จึงเพิ่มการตัดสิทธิ์แบบ Real-time ให้ usecase ที่มีอยู่แล้ว
- **ตัดสินแล้ว (ผู้ใช้, อา. 13 ธ.ค. 2569):** แท็บอื่นของคนที่ออกเองหรือถูกลบ ใช้ข้อความเดียวกับ E5 "คุณไม่ได้เป็นสมาชิกของ Club นี้แล้ว" ใน Dialog แล้วพากลับ Home
- Issue นี้ประเมิน 1.5d เกินกติกา "ไม่เกิน 1 วัน" ของ workflow ถ้าตอนวางแผนเห็นว่าใหญ่ไป ให้แตกส่วน "ตัดสิทธิ์ทันที + E2E E6" เป็น Issue ใหม่
- `banana list` (อา. 13 ธ.ค. 2569) ไม่มี template สำหรับ SSE จึงเขียนเอง ไม่แก้ `internal/engine` (`WriteTimeout: -1` ตั้งไว้แล้วตาม ADR 0003)
- **ต้องตัดสินใจในแผน (ทางเทคนิค):**
  - ลำดับเหตุการณ์: `BIGSERIAL` อาจ commit ไม่เรียง ทำให้ Client ข้ามเลขที่ commit ทีหลังได้ แนะนำนับ `seq` ต่อ Club ใต้ row lock (เช่น `clubs.event_seq` + `SELECT ... FOR UPDATE`) ใน transaction เดียวกับการเปลี่ยนแปลง
  - `EventSource` ของ Browser เลิกต่อใหม่เมื่อได้ 401/404 และส่ง cookie ได้แต่ส่ง header เองไม่ได้ จึงอาจต้องสร้าง `EventSource` ใหม่เองพร้อม `?lastEventId=` (หรือใช้ fetch-based reader) เพื่อรองรับ RT-S7: ต่ออายุ Session แล้วเปิด Stream ใหม่โดยไม่พลาดเหตุการณ์ และแยก 404 หลังถูกตัดสิทธิ์ออกจากเน็ตหลุด
  - ตำแหน่งโค้ดฝั่ง Web: ตัวเชื่อม Stream ต้องให้หลาย feature (clubs, progress, activity) รับเหตุการณ์โดยไม่ import ข้าม feature แนะนำวางที่ `src/service/` หรือ `src/hooks/` แล้วให้แต่ละ feature subscribe เอง
  - ตรวจว่า Vite dev proxy ไม่ buffer SSE (ส่ง `X-Accel-Buffering: no`, ไม่บีบอัด) ส่วน Proxy ตอน Deploy รอ PRD Q4
  - อายุการเก็บ `club_events`: อย่างน้อย 10 นาที หรือ 100 รายการล่าสุดต่อ Club (ลบเก่าเป็นระยะ หรือปล่อยไว้ก่อนใน MVP)
- E2E ต้องมี `docker compose up`, API และ Web รันอยู่ ให้ระบุวิธีรันไว้ใน `CLAUDE.md` ส่วนคำสั่ง
- กู้คืนเมื่อ พ. 18 ธ.ค. 2569 จากบันทึกของ Agent ที่เขียนร่างไว้ (ร่างเดิมใน worktree ที่ยังไม่ commit หายไปตอนจัดโครงสร้างเอกสาร 033) เนื้อหาเป็นของวันที่ 13 ธ.ค. ให้ตรวจกับ PRD ล่าสุด ([C #37]–[C #52]) ตอนวางแผน
- **แผนอนุมัติแล้ว (ผู้ใช้, พ. 18 ธ.ค. 2569):**
  - **แยก Task:** ส่วน "ตัดสิทธิ์ทันที" (MembershipRevoked/ClubDeleted, `access.revoked`, `club.deleted`, `member.left/removed`, Dialog และ E2E E6) ย้ายไป **049** · 020 เหลือ Stream, Resume, เหตุการณ์ Check-in, Session revoke, ตัวเชื่อม Web, แถบเชื่อมต่อใหม่ และตั้งค่า Playwright
  - **ตาราง:** ชื่อ `club_stream_events` (ไม่ใช่ `club_events`) เป็นข้อมูล replay ชั่วคราว แยกจาก `activities` ถาวรของ 021
  - **`seq`:** นับต่อ Club จาก `clubs.event_seq` ใต้ row lock ใน transaction เดียวกับการเปลี่ยนแปลง
  - **เก็บ 24 ชม.:** ticker ใน API (ไม่ใช่ cron) ลบแถวเก่าทุก 1 ชม. ใช้ `utils.Clock` ใช้รูปแบบ background job ของ 032 ถ้าเข้ากันได้
  - **Web:** fetch-based reader (ไม่ใช้ `EventSource`) เพื่อแยก 401/404 · วางที่ `src/service/` · เหตุการณ์แค่ invalidate query
  - **สิ่งที่ผู้ใช้เห็น:** แถบ "กำลังเชื่อมต่อใหม่…" แสดงเมื่อหลุดเกิน 2 วินาที · `reset` refetch เงียบ ๆ · รายการใหม่ใน Feed ขึ้นบนสุดทันที
  - **Session ตรวจซ้ำทุก Heartbeat:** CLI รีเซ็ตรหัสของ 043 รันคนละโปรเซส publish `SessionsRevoked` เข้า bus ไม่ได้ Stream จึงต้องตรวจว่า Session ยังใช้ได้ทุก Heartbeat (และปฏิเสธ Session ที่ต้องเปลี่ยนรหัส)

### ผลการทำ (พ. 18 ธ.ค. 2569, Branch `feat/activity-sse-stream`)

- **API:** migration `20261218030000_create_club_stream_events` (`clubs.event_seq` + `club_stream_events`, FK `ON DELETE CASCADE`) · `shared/events.ClubStreamHub` (subscribe ต่อ Club ต่อแท็บ, ปิดทุก Stream ของ Session เมื่อได้ `SessionsRevoked`) · `usecase.ClubEventLog.Record` = ล็อกแถว Club (`FOR NO KEY UPDATE`) → เปลี่ยนข้อมูล → `Append` (seq = `event_seq + 1`) ใน transaction เดียว แล้ว publish หลัง commit · `ClubStreamUsecase` + `GET /api/clubs/:clubId/stream` (`.Doc` ครบ) · ticker ลบแถวเก่ากว่า 24 ชม. ทุก 1 ชม. (`worker.StartClubStream` ซึ่งตอน stop ปิดทุก Stream ก่อน server shutdown)
- **เหตุการณ์:** `checkin.created` / `checkin.updated` / `checkin.deleted` data = `{checkInId, memberId, date}` (ไม่มีข้อความหรือรูป) · `ready` (id = ตำแหน่งล่าสุด ส่งทุกครั้งที่ต่อ) · `reset` · Heartbeat เป็น comment `: heartbeat`
- **Web:** `src/service/sse.ts` (parser), `src/service/club-stream.ts` (fetch reader, `Last-Event-ID`, backoff 0.5→1→2…30 วิ, 401 → refresh แล้วต่อทันที, 404/403 หยุด, ไม่มี byte 60 วิ = ต่อใหม่, `online` = ต่อทันที), `src/hooks/use-club-stream.ts` (`useClubStream` เปิด 1 Stream ต่อหน้า + `useClubStreamEvents` ให้ feature อื่นฟังโดยไม่ import ข้าม feature), `src/components/reconnect-banner.tsx`, ต่อใน `pages/club-page.tsx`
- **E2E:** `apps/web/playwright.config.ts` เปิด API (:18080, migrate ให้) และ Vite (:15173, `API_PROXY_TARGET`) เอง · `e2e/helpers.ts` (`ACCOUNTS` คงที่, สมัครครั้งแรกแล้ว Login, ลบ Club ที่ E2E สร้างทิ้งก่อนและหลัง) · `e2e/live-check-in.spec.ts` · `pnpm test:e2e:web` ใน `CLAUDE.md`

### ตัดสินใจทางเทคนิค (จดไว้ตาม workflow)

- **ล็อก Club ก่อนเปลี่ยนข้อมูล** (ไม่ใช่แค่ตอน Append): ยกเลิก Check-in ลบแถว `check_ins` ก่อน ถ้าค่อยล็อก Club ทีหลังจะ deadlock กับ `DeleteClub` (026) ที่ล็อก Club ก่อนแล้วลบ `check_ins` ทีหลัง จึงให้ทุก writer ล็อก Club ก่อนเสมอ
- **Hub ส่งเหตุการณ์เอง + ตรวจลำดับฝั่ง Stream:** publish หลัง commit อาจสลับลำดับกันได้ Stream จึงส่งเฉพาะ seq = ล่าสุด + 1 ถ้าข้ามไปจะอ่านที่ขาดจาก log (commit แล้วแน่นอนเพราะลำดับตาม lock) และทิ้งตัวซ้ำ · ถ้า buffer (64) เต็ม Hub ส่งสัญญาณ Lagged แทนการ block แล้ว Stream อ่านต่อจาก log
- **Subscribe ก่อนอ่าน log** ตอนเปิด Stream จึงไม่มีช่องว่างระหว่าง replay กับเหตุการณ์สด
- **กติกา reset:** พลาด > 100, หรือเหตุการณ์**แรกที่พลาด**เก่ากว่า 10 นาที (ใช้แทน "หลุดเกิน 10 นาที" เพราะ Server ไม่รู้เวลาที่หลุดจริง และ Club ที่เงียบนานไม่ควร reset โดยไม่จำเป็น), หรือ log ถูกลบไปแล้ว (มีช่องว่าง), หรือ `Last-Event-ID` ไม่ใช่ตัวเลข/ติดลบ/มากกว่าล่าสุด
- **Heartbeat ทุก 25 วิ ตรวจซ้ำ 3 อย่าง:** Session ยังใช้ได้ (เรียก `Authenticate` ด้วย access token เดิม จึงจับทั้ง revoke ใน DB จาก CLI ของ 043 และ access token หมดอายุ 15 นาที → Client refresh แล้ว resume = RT-S7), ไม่ต้องเปลี่ยนรหัส, และยังเป็นสมาชิก (ข้อหลังเป็นตัวกันระหว่างรอ 049) · ตั้งได้ด้วย `SSE_HEARTBEAT` (เพิ่มใน `.env.example`) ใช้สั้นลงใน Integration test
- `RequireAuth` ปฏิเสธ Session ที่ต้องเปลี่ยนรหัสด้วย 403 `PASSWORD_CHANGE_REQUIRED` ตั้งแต่เปิด Stream (มี test)
- **ReadTimeout ของ Server:** net/http ล้าง read deadline เองตอนเริ่ม background read จึงไม่ต้องทำอะไร มี Integration test ที่ตั้ง ReadTimeout 300ms แล้ว Stream ยังอยู่
- **ต่อครั้งแรก (ไม่มี `Last-Event-ID`) = refetch ทุก query ของ Club ตอนได้ `ready`** เพื่อปิดช่องว่างระหว่างโหลด REST กับ subscribe ผลคือตอนเปิดหน้า query ของ Club ถูกโหลด 2 รอบ (เล็กน้อย)
- เหตุการณ์ Check-in ของคนอื่น invalidate เฉพาะ `progressKeys` · ของฉันเอง (อีกแท็บ, E17) invalidate `clubKeys` และ `checkInKeys` เพิ่ม · `reset` invalidate ทั้งสามกลุ่ม
- Stream ได้ 404 → invalidate `clubKeys` หน้าจะแสดง "ไม่พบ Club นี้" จาก ClubLoader เดิม (Dialog ของ E5/E6 อยู่ 049) · 403 → invalidate session ให้ RequireAuth พาไปตั้งรหัสใหม่ · 401 ที่ refresh ไม่ได้ → `onSessionExpired()` ไปหน้า Login
- `NewCheckInUsecase` รับ `*ClubEventLog` เพิ่ม (แก้ทุกที่ที่เรียก) · ไม่ได้แก้ `internal/engine` หรือ `internal/repo` · `banana list` ไม่มี template SSE
- Vite dev proxy ส่ง SSE ผ่านได้ไม่ buffer (E2E ยืนยัน: Check-in 50.289 → refetch progress 50.303)
- `today-checked-in-count` (data-testid) เพิ่มบนการ์ดวันนี้สำหรับ E2E
- frontend-review (self): ไม่พบ 🔴 · 🟢 follow-up: ยังไม่มี test ของ `online` event และของหน้า Club เมื่อ Stream ได้ 404 (ทดสอบที่ระดับ service แล้ว)

### เบี่ยงจากแผนที่อนุมัติ

- ไม่มี — นอกจากเพิ่มการตรวจ "ยังเป็นสมาชิก" ทุก Heartbeat (กันไว้ก่อน 049) และ `SSE_HEARTBEAT` config

### รอคุณยืนยัน

1. **แถบ "📡 กำลังเชื่อมต่อใหม่… ข้อมูลอาจไม่ล่าสุด" แสดงตอนเปิดหน้าครั้งแรกด้วย** ถ้าการต่อครั้งแรกนานเกิน 2 วินาที (ใช้ข้อความเดียวกัน) — แนะนำแบบนี้เพราะข้อมูลอาจไม่สดเหมือนกัน
2. **"✅ เชื่อมต่อแล้ว" แสดงเฉพาะเมื่อแถบหลุดเคยขึ้นมาแล้ว** (หลุดสั้นกว่า 2 วินาทีจะไม่เห็นอะไรเลย)
3. **ถูกตัดสิทธิ์/Club ถูกลบระหว่างรอ 049:** ภายใน ~25 วินาที Stream ปิด แล้วหน้าเปลี่ยนเป็น "ไม่พบ Club นี้" (ไม่มี Dialog) จนกว่า 049 จะทำ Dialog ตาม E5/E6

4. **หลุดเกิน 10 นาทีแล้วต่อกลับได้ = โหลดข้อมูลของ Club ใหม่ทั้งหมดแบบเงียบ ๆ** (ไม่มีข้อความแจ้ง) ฝั่ง Client จับเวลาจาก byte สุดท้ายที่ได้รับ ตาม US-9.1 AC5 "หลุดเกิน 10 นาที" ส่วนกฎฝั่ง Server (เหตุการณ์แรกที่พลาดเก่ากว่า 10 นาที) ยังอยู่เป็นตัวกันอีกชั้น

### แก้ตามรีวิว (พ. 18 ธ.ค. 2569)

- **กฎ 10 นาทีฝั่ง Client:** `club-stream.ts` จำเวลา byte สุดท้าย ได้ `ready` หลัง resume ที่หลุดเกิน 10 นาที → `onResync()` (test ด้วย fake timers)
- **Refresh ล้มเพราะอย่างอื่น ≠ Session ตาย:** เพิ่ม `refreshSessionResult()` ใน `service/api.ts` (`ok` / `unauthenticated` / `failed`) Stream จบด้วย `unauthenticated` เฉพาะเมื่อ `/auth/refresh` ตอบ 401 ถ้า network error/5xx จะต่อใหม่ตาม backoff · ถ้าปิด Stream ระหว่างรอ refresh จะไม่ทำอะไรต่อ (ไม่เรียก `onSessionExpired`)
- **Shutdown:** หลัง `CloseAll` Hub คืน subscription ที่ปิดแล้วทันที Client ที่ต่อกลับเร็วจึงไม่ค้าง graceful shutdown (มี test)
- **Write deadline:** ทุกครั้งที่เขียน ตั้ง `SetWriteDeadline(clock.Now()+10 วิ)` ผ่าน `http.ResponseController` (gin writer รองรับ ตรวจแล้ว) Client ที่ไม่อ่านจึงค้าง Stream และการปิดเมื่อ Logout ไม่ได้ · ล้าง deadline เมื่อจบ Stream เพราะ Server ไม่มี WriteTimeout และ connection keep-alive ถูกใช้ต่อ · ไม่มี test อัตโนมัติ (ต้องเขียนจนเต็ม buffer TCP และรอ 10 วิ)
- **Integration:** `club_delete_race.integration_test.go` ยกเลิก Check-in + Check-in ใหม่ + ลบ Club พร้อมกัน 8 รอบ จบใน 5 วิ ไม่มี 500 (ลองถอด `LockClub` ออกแล้ว test fail จึงจับ deadlock ได้จริง)
- **E2E:** ใช้ 3 บัญชี Check-in ครั้งที่สองหลังหน้าเสถียรแล้ว จึงพิสูจน์ว่ามาทาง SSE จริง (ครั้งแรกอาจมาจาก refetch ตอน Stream เปิด)
- **ข้ามไว้ (ตามรีวิว):** กรณี race ที่ส่ง `checkin.deleted` ซ้ำ หรือ `checkin.updated` ของแถวที่ถูกลบไปแล้ว ไม่แก้ เพราะ Client แค่ refetch จาก API ผลจึงถูกเสมอ ไม่มีผลเสีย

### ผลตรวจ (รันจริง พ. 18 ธ.ค. 2569 ใน worktree, DB `thc_lane_020`)

- `pnpm test:api` ผ่านทุก package · `pnpm test:api:integration` ผ่านทุก package · `pnpm lint:api` ผ่าน · `go vet -tags integration ./...` ผ่าน
- `pnpm test:web` 34 files / 249 tests ผ่าน (หลังแก้ตามรีวิว) · `pnpm typecheck:web` ผ่าน (รวม `e2e/`) · `pnpm lint:web` ผ่าน
- `pnpm test:e2e:web` 1 passed (3 บัญชี, 2 Check-in)
