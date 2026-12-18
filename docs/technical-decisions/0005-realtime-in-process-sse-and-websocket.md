# ADR 0005: Real-time ในโปรเซสเดียว: SSE + WebSocket ของ Club

- **สถานะ:** Accepted
- **วันที่:** พ. 18 ธ.ค. 2569
- **เกี่ยวข้องกับ:** [ADR 0001](0001-tech-stack.md) ข้อ Real-time, [ADR 0003](0003-adopt-go-banana.md), Task 020, 049, 039 (ต่อด้วย 040–042), PRD Section 12, RT-S1–RT-S7, RT-W1–RT-W13, E5, E7, E12, E17

## บริบท

PRD Section 12 แยก Real-time เป็น 2 ช่อง: **SSE** สำหรับกระจายการเปลี่ยนแปลงของ Club (F9, Task 020) และ **WebSocket** สำหรับ Chat และ Presence (F10, F11) ทั้งสองต้องตรวจสิทธิ์เหมือนกัน และถูกตัดทันทีเมื่อสิทธิ์หาย Task 020 และ 049 ทำฝั่ง SSE ไปแล้ว Task 039 ต้องวางท่อ WebSocket ให้ 040–042 ใช้ต่อ

MVP รันบน Server เดียว (PRD Section 7 Scale) จึงยังไม่ต้องมี Broker ภายนอก

`banana list` (พ. 18 ธ.ค. 2569) ไม่มี template สำหรับ WebSocket หรือ event bus

## การตัดสินใจ

1. **ทุกอย่างอยู่ในโปรเซส API เดียว** มี Hub 2 ตัวใน [`apps/api/shared/events`](../../apps/api/shared/events):
   - `ClubStreamHub` (SSE, Task 020) กระจายเหตุการณ์ที่บันทึกใน `club_stream_events` และรองรับ Resume
   - `ClubSocketHub` (WebSocket, Task 039) เก็บ Connection ต่อ Club ต่อแท็บ (E17) Chat (040) และ Presence (042) ต่อยอดจาก Hub นี้

   ทั้งสองฟัง **event ชุดเดียวกัน** ที่ usecase publish หลัง commit:
   - `SessionRevocations` / `SessionsRevoked`: Logout, เปลี่ยนรหัส
   - `ClubAccess` / `MembershipRevoked` (`left` | `removed`): ออก, ถูกลบ (Task 049)
   - `ClubAccess` / `ClubDeleted`: Club ถูกลบ

   usecase จึงไม่ต้องรู้ว่ามีกี่ช่องทาง และเพิ่มช่องทางใหม่ได้โดยไม่แก้ usecase เดิม Subscription ของ Hub บอกเหตุผลที่ถูกปิดผ่าน `Cause()` ตาม type ของ event ข้างบน และ `CloseAll` ตอน Shutdown (WebSocket ใช้ `ServerStopping`)

2. **Library:** `github.com/coder/websocket` เพราะใช้ `context` ตรง ๆ, เขียนจากหลาย goroutine ได้ปลอดภัย และมี `Ping(ctx)` ที่รอ pong ให้

3. **เปิด Connection:** `GET /api/clubs/:clubId/ws` ตรวจทุกอย่าง **ก่อน Upgrade** และตอบเป็น JSON error ปกติ:

   | ตรวจ | ไม่ผ่าน |
   |---|---|
   | Session จาก cookie (middleware เดียวกับทุก route) | 401 · ต้องตั้งรหัสใหม่ 403 `PASSWORD_CHANGE_REQUIRED` |
   | `Origin` ต้องเป็น Host เดียวกัน หรืออยู่ใน `CORS_ORIGINS` (กัน Cross-Site WebSocket Hijacking เพราะ cookie ติดไปเอง) | 403 `ORIGIN_NOT_ALLOWED` |
   | สมาชิก active (E12, RT-W1) | 404 `CLUB_NOT_FOUND` แบบเดียวกับ Club ที่ไม่มีอยู่ |

   หลัง Subscribe เข้า Hub จะตรวจสมาชิกซ้ำอีกครั้ง (แบบเดียวกับ 049) เพราะการเสียสิทธิ์ที่เกิดระหว่างตรวจครั้งแรกกับ Subscribe จะไม่มีใครแจ้ง

   Browser อ่านไม่ได้ว่า Upgrade ถูกปฏิเสธเพราะอะไร ถ้าปิดก่อน `open` ตัวเชื่อมฝั่ง Web จึงส่ง **GET ธรรมดาไปที่ URL เดิม** ซึ่งผ่านการตรวจชุดเดียวกัน แล้วได้ 401 / 403 / 404 หรือ 426 (ผ่านทุกข้อ แต่ไม่ใช่ WebSocket)

4. **รูปแบบข้อความ:** JSON text frame `{ "type", "id", "payload" }` ทั้งสองทาง
   - `type` บอกว่าเป็นข้อความอะไร
   - `id` คือ ID ที่ Client สร้างเองบนข้อความของตัวเอง (RT-W3) แล้ว Server ส่งกลับในคำตอบ หรือเป็น ID ของสิ่งที่บันทึกไว้ (040)
   - `payload` เป็นข้อมูลตาม `type`

   Task 039 มี `ping` → `pong` (id เดิม), `error` (`payload.code`), `access.revoked` (`payload.reason`) และ `club.deleted` ชื่อสองตัวหลังตรงกับ SSE ส่วน 040–042 เพิ่ม `type` ของตัวเอง

5. **Heartbeat สองทาง (RT-W7):**
   - **Server → Client:** WebSocket ping ทุก 20 วินาที ถ้าไม่ได้ pong ภายใน 10 วินาที (รวมไม่เกิน 30 วินาทีหลังสัญญาณสุดท้าย) จะตัดทิ้งโดยไม่ทำ close handshake ตั้งได้ด้วย `WS_HEARTBEAT` (Test ใช้ค่าสั้น และ unit test ใช้ ticker/timer ปลอม)
   - **Client → Server:** Browser มองไม่เห็น ping ของ Server ตัวเชื่อมจึงส่ง `{"type":"ping"}` ทุก 20 วินาที ถ้าไม่ได้รับอะไรจาก Server ภายใน 10 วินาทีหลังส่ง ping (รวมไม่เกิน 30 วินาทีหลังสัญญาณสุดท้าย) จะตัดแล้วต่อใหม่ ตัวจับเวลาเริ่มตอนส่ง ping ไม่ใช่นับจากข้อความล่าสุด เพราะแท็บที่ถูกซ่อนจะถูก Browser หน่วง timer จนอาจตัด Connection ที่ยังดีอยู่
   - **ทุก Heartbeat ตรวจ Session และสมาชิกซ้ำ** เพราะ CLI รีเซ็ตรหัสของ 043 รันคนละโปรเซส จึง publish `SessionsRevoked` ไม่ได้ และ access token หมดอายุใน 15 นาที

6. **Close code:** 44xx เลียนแบบ HTTP status ของการปฏิเสธแบบเดียวกันก่อน Upgrade

   | Code | ความหมาย | Client ทำอะไร |
   |---|---|---|
   | 4401 | Session ใช้ไม่ได้แล้ว (Logout, เปลี่ยนรหัส, รีเซ็ตโดยผู้ดูแล, token หมดอายุ) | ต่ออายุ Session แล้วต่อใหม่ทันที ถ้าต่ออายุไม่ได้ไปหน้า Login (RT-W10, E7) |
   | 4403 | ต้องตั้งรหัสใหม่ | หยุด |
   | 4404 | ไม่ได้เป็นสมาชิกแล้ว หรือ Club ถูกลบ (ถ้า Server รู้เหตุผล จะส่ง `access.revoked` / `club.deleted` มาก่อน) | หยุด และไม่ต่อใหม่ (RT-W9) |
   | 1001 | Server กำลังปิด | ต่อใหม่ตาม Backoff |
   | 1011 | ตรวจไม่สำเร็จ (DB) | ต่อใหม่ตาม Backoff |

7. **ความปลอดภัยของ Goroutine:**
   - เขียนผ่านจุดเดียว ซึ่งตรวจ `Closed()` ก่อนทุกครั้ง คนที่ถูกตัดสิทธิ์จึงได้แค่ข้อความสุดท้าย
   - **ข้อยกเว้นที่ตั้งใจ:** ข้อความสุดท้าย `access.revoked` / `club.deleted` ไม่ตรวจ `Closed()` เพราะส่งหลัง subscription ปิดเสมอ (เป็นเหตุผลของการปิด) เหมือน `ended()` ของ SSE
   - การตรวจ Session และสมาชิกในแต่ละ Heartbeat มี timeout 5 วินาที ถ้า DB ช้าจะปิดด้วย 1011 จึงไม่ค้าง loop ที่ต้องรับการตัดสิทธิ์ด้วย
   - ทุกการเขียนมี deadline 10 วินาที
   - goroutine อ่านและ Heartbeat ถูกรอให้จบก่อน `Run` คืนค่า
   - `Subscribe` หลัง `CloseAll` ได้ subscription ที่ปิดแล้วทันที
   - ตอน Shutdown worker ปิดทุก WebSocket (1001) และรอจนปิดเสร็จ **ก่อน** HTTP server หยุด เพราะ Connection ที่ถูก Hijack ไม่อยู่ใน graceful shutdown ของ `net/http`

## ข้อกำหนดต่อ Proxy ตอน Deploy (Task 048)

- ส่งต่อ `Upgrade` / `Connection: upgrade` ของ `/api/clubs/*/ws` (เช่น Nginx `proxy_http_version 1.1` และ `proxy_set_header Upgrade $http_upgrade` และ `Connection "upgrade"`)
- คง `Host` เดิมไว้ หรือใส่ Origin ของเว็บใน `CORS_ORIGINS` ไม่อย่างนั้นการตรวจ Origin จะปฏิเสธ
- Idle / read timeout ต้องมากกว่า 30 วินาที (Heartbeat ทุก 20 วินาที) และ SSE ต้องไม่ถูก buffer (`X-Accel-Buffering: no` ของ 020)
- ใช้ Server เดียว ถ้าในอนาคตมีหลาย instance ต้องเปลี่ยน bus ใน `shared/events` เป็น Broker กลาง (เช่น Postgres `LISTEN/NOTIFY` หรือ Redis) และเขียน ADR ใหม่
- Dev: Vite proxy เปิด `ws: true` และ `changeOrigin: false`

## ผลที่ตามมา

- Logout หรือถูกตัดสิทธิ์ปิดได้ทันที ส่วนการเปลี่ยนแปลงจากนอกโปรเซส (CLI ของ 043) จะมีผลภายใน 1 Heartbeat (20 วินาที)
- เมื่อ access token หมดอายุ (15 นาที) Connection จะปิดด้วย 4401 แล้ว Client ต่อใหม่หลัง Refresh เป็นเรื่องปกติ ไม่ใช่ Error Chat (040) ต้องรับข้อความที่พลาดช่วงนี้ตาม RT-W6
- หน้า Club เปิด 2 Connection (SSE + WebSocket) ต่อแท็บ
