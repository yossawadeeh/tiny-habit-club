---
id: 005
title: อายุ Session, ต่ออายุ และ Logout แบบ Revoke
feature: auth
kind: story
covers: [US-1.2]
status: done
week: 1
estimate: 1d
risk: high
depends_on: [004]
branch: feat/auth-session-logout
prd: [US-1.2]
---

## เป้าหมาย

Session อยู่ได้ 7 วันนับจากการใช้งานล่าสุด และ Logout แล้วใช้ Session เดิมไม่ได้อีกเลย

## Scope

- [x] ต่ออายุ Session แบบ Sliding 7 วัน
- [x] Logout ที่ Revoke Session ฝั่ง Server
- [x] จุดเชื่อม (Hook หรือ Event) "Session ถูก Revoke" ไว้ให้ SSE และ WebSocket ใช้ปิด Connection ในภายหลัง (F9–F11)
- [x] ฝั่ง Web: ต่ออายุ Token อัตโนมัติ ถ้า Session หมดอายุให้กลับไปหน้า Login พร้อมพากลับหน้าเดิม

## Acceptance Criteria

- [x] US-1.2 AC3
- [x] US-1.2 AC4 ในส่วน API (ส่วน Real-time ใช้จุดเชื่อมที่เตรียมไว้)

## Test ที่ต้องมี

- [x] ใช้งานวันที่ 6 แล้ว Session ต่ออายุ ส่วนไม่ใช้งานเกิน 7 วันแล้ว Session หมดอายุ (ใช้ Clock ที่ควบคุมได้)
- [x] หลัง Logout ทั้ง Access Token และ Refresh Token เดิมเรียก API ไม่ได้
- [x] Logout เครื่องหนึ่งไม่กระทบ Session ของอีกเครื่อง

## นอก Scope

- การปิด SSE และ WebSocket จริง (ทำใน F9–F11)

## Notes

**แผน (risk: high — ให้ผู้ใช้รีวิวแผนพร้อมโค้ด เพราะคืนนี้ผู้ใช้อนุญาตให้ลงมือก่อน):**

1. `POST /api/auth/refresh` อ่าน `thc_refresh` → หา session จาก SHA-256 → ต้องไม่ถูก revoke และใช้งานภายใน 7 วัน → ออก access JWT ใหม่ + เลื่อน `last_used_at` (Sliding 7 วัน) ถ้าไม่ผ่าน ตอบ 401 และล้าง cookie
2. **ไม่หมุน (rotate) refresh token:** ถ้าหมุน สองแท็บที่ refresh พร้อมกันจะทำให้กันและกันหลุด (อีกแท็บถือ token ที่เพิ่งถูกแทน) token เป็น httpOnly และส่งเฉพาะ `/api/auth` จึงยอมรับความเสี่ยงได้สำหรับ MVP — **ผู้ใช้ตัดสินใจได้ว่าจะเพิ่มการหมุนพร้อมช่วงผ่อนผันภายหลังหรือไม่**
3. `POST /api/auth/logout` หา session จาก access token ที่ยังใช้ได้ หรือจาก refresh token (cookie ส่งไป `/api/auth/*` เสมอ จึง logout ได้แม้ access token หมดอายุ) → revoke → ล้าง cookie → ตอบ 200 เสมอ (เรียกซ้ำได้)
4. จุดเชื่อมสำหรับ Real-time: `shared/events.SessionRevocations` (publish/subscribe ภายใน process) ส่ง session ที่ถูก revoke ออกไป F9–F11 จะ subscribe เพื่อปิด SSE/WebSocket ทันที
5. Middleware (จาก 004) ตรวจแถว session ทุก request จึงมีผลทันทีหลัง logout
6. Web: `useLogout()` (ล้าง cache ทั้งหมด) ไว้ให้ 006 ใช้ และ interceptor 401 → refresh ครั้งเดียว (single-flight) → retry ครั้งเดียว → ถ้ายัง 401 ไปหน้า Login พร้อม `next`

**ผลตรวจ (พ. 2 ธ.ค. 2569):**

- **TDD:** เขียน Test ก่อน → ใส่ stub → เห็น 8 test fail ด้วยพฤติกรรม ("not implemented") → เขียนโค้ดจริง → ผ่านทั้งหมด
- `pnpm test:api:integration` → handler, repository, usecase, utils ผ่าน · `pnpm lint:api` ผ่าน
- `pnpm test:web` → 8 files, **36 passed** · `typecheck:web`, `lint:web` ผ่าน
- ทดสอบผ่าน HTTP จริงด้วย 2 อุปกรณ์ (A, B): refresh ของ A → 200 + cookie ใหม่ · logout A → 200 + `Max-Age=0` ทั้งสอง cookie · ใช้ cookie เก่าของ A เรียก `/me` และ `/refresh` → 401 ทั้งคู่ · B ยังเข้าใช้งานได้ · logout ซ้ำ → 200

**Test ที่ครอบคลุม:** ใช้งานวันที่ 6 แล้วยังต่อได้ถึงวันที่ 12 · ไม่ใช้งานเกิน 7 วันแล้ว refresh ไม่ได้ · access JWT หมดอายุหลัง 15 นาที · logout แล้วทั้ง access และ refresh ใช้ไม่ได้ · logout ด้วย refresh token อย่างเดียว · logout เครื่องหนึ่งไม่กระทบอีกเครื่อง · logout ส่ง event พร้อม session ID · interceptor: refresh แล้ว retry, 401 พร้อมกันหลายตัวใช้ refresh ครั้งเดียว, session ตายแล้วไปหน้า Login พร้อม `next`, 401 จาก login ไม่เรียก refresh

**จุดที่ควรรีวิว:** ข้อ 2 (ไม่หมุน refresh token), `apps/api/internal/usecase/auth.implem.go` (`Refresh`, `Logout`, `sessionFromTokens`), `apps/api/shared/events/session.go`
