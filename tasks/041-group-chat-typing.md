---
id: 041
title: Typing Indicator ในห้อง Chat ("มายด์กำลังพิมพ์…" / "2 คนกำลังพิมพ์…")
feature: group-chat
kind: story
covers: [US-10.1]
touches: []
status: review
week: 4
estimate: 0.5d
risk: medium
depends_on: [040]
branch: feat/group-chat-typing
prd: [US-10.1, RT-W12]
---

## เป้าหมาย

คนที่เปิดห้อง Chat เห็นว่าใครกำลังพิมพ์อยู่

## Scope

- [x] WS `chat.typing` ไม่บันทึก DB, Server กรองให้ไม่เกิน 1 ครั้งต่อ 3 วินาทีต่อคน และไม่ส่งกลับให้ตัวเอง (RT-W12)
- [x] UI ใต้ห้อง Chat: 1 คน "X กำลังพิมพ์…", หลายคน "N คนกำลังพิมพ์…" หายเมื่อเงียบเกิน 5 วินาทีหรือคนนั้นส่งข้อความแล้ว (AC10)

## Acceptance Criteria

- [x] US-10.1 AC10 · RT-W12

## Test ที่ต้องมี

- [x] Server: ส่ง typing ถี่ ๆ → กระจายไม่เกิน 1 ครั้ง/3 วินาที (clock ปลอม)
- [x] Web: แสดง/ซ่อนตาม 5 วินาที, หายเมื่อได้ข้อความจากคนนั้น, ข้อความหลายคน (fake timers)

## นอก Scope

- Presence (042)

## Notes

### ผลการทำ (พ. 18 ธ.ค. 2569, Branch `feat/group-chat-typing`)

- **API:** `shared/events/club_typing.go` (`TypingDue` (ดูเฉย ๆ ไม่นับ) + `PublishTyping` (นับและส่งอย่างอะตอมมิก) จำกัด 1 ครั้ง/3 วินาที/คน/Club รวมทุกแท็บ ใช้ `utils.Clock` ของ Hub, ส่งให้ทุก Connection ของ Club ยกเว้นของคนพิมพ์เอง ไม่รอ, `ClearTyping`) · `internal/usecase/club_socket_typing.go` (ดู `TypingDue` ก่อน แล้วตรวจ `IsActiveMember` ทุกครั้ง นอก lock แล้วจึงนับ · ไม่ใช่สมาชิก/DB ล่ม = ทิ้งเงียบ) · `chat.typing` ทั้งสองทาง ไม่มี migration · ส่งข้อความ Chat สำเร็จแล้วล้างตัวจำกัด · `.Doc` ของ route ws และ `ClubSocketMessage` ใส่ `chat.typing` · ADR 0005 ส่วนเพิ่ม "Typing บน WebSocket"
- **Web (features/chat เท่านั้น):** `hooks/use-chat-typing.ts` (แสดง 5 วินาที, หายเมื่อมีข้อความของคนนั้น / Presence ออฟไลน์ / Socket ไม่เปิด, ล้าง timer ตอน unmount, ส่ง `chat.typing` ไม่เกิน 1 ครั้ง/3.2 วินาที) · `components/typing-indicator.tsx` · `utils/typing.ts` · `ChatComposer` เรียก `onTyping` · `ChatPanel` รับ `members` · `pages/club-page.tsx` ส่งรายชื่อจาก `useClubProgress` (query เดียวกับการ์ดวันนี้ จึงไม่เพิ่ม request)
- **Test:** hub (จำกัดความถี่ด้วย clock ปลอม, ไม่ส่งให้คนพิมพ์/Club อื่น/Connection ที่ปิด, buffer เต็มไม่บล็อก, ตัวนับถูกลบ) · usecase (ส่งให้คนอื่นไม่ส่งกลับตัวเองและแท็บอื่นของตัวเอง, ไม่เก็บ DB และไม่ replay, 1/3 วินาทีรวมหลายแท็บ, แยกรายคน, ส่งข้อความแล้วรีเซ็ต, คนที่ออกไปแล้วถูกทิ้ง, DB ล่มถูกทิ้ง, คนถูกลบไม่ได้อีก, ไม่รบกวนลำดับ seq) · handler integration WebSocket + Postgres จริง · Web (5 วินาที, ต่ออายุ, 2 คน, หายเมื่อข้อความมา, ตัวเอง/ไม่รู้ชื่อ, Presence ออฟไลน์, Socket หลุด, timer, StrictMode, ส่งจำกัดความถี่, ช่องว่างไม่ส่ง, Socket ปิดไม่ส่ง)

### การตัดสินใจทางเทคนิค

- `chat.typing` ขาลงใช้ชื่อเดียวกับขาขึ้น payload `{memberId}` (Server ใส่เอง ไม่เชื่อ Client) · ไม่มีข้อความ "หยุดพิมพ์" ให้ Receiver นับ 5 วินาทีเอง
- ดูตัวจำกัดความถี่ก่อนตรวจสมาชิก ส่งถี่จึงไม่ทำให้อ่าน DB ถี่ตาม ตัวที่เกินถูกทิ้งไม่มี error · แต่ **นับโควตาหลังตรวจสมาชิกผ่านเท่านั้น** คนที่ออกไปแล้วหรือ DB ล่มจึงไม่เผาโควตา
- Client ส่งทุก 3.2 วินาที (Server จำกัด 3) เพื่อไม่ให้ครั้งที่สองถูกทิ้งเพราะเวลาเหลื่อม ผู้รับยังเห็นต่อเนื่องเพราะแสดง 5 วินาที
- **Typing ไม่เรียงลำดับกับข้อความ Chat โดยตั้งใจ** (คนละช่อง เป็นแค่สัญญาณ) ถ้า `chat.typing` ที่ส่งก่อนข้อความไปถึงหลังข้อความ Web จะเกิด "ตัวพิมพ์ผี" จึงมี guard ฝั่ง Client: ไม่รับ `chat.typing` จากคนนั้นภายใน 1.5 วินาทีหลัง `chat.message` ของเขา (`TYPING_AFTER_MESSAGE_MS`) ครอบคลุมการสลับลำดับที่พบน้อย
- **แท็บอื่นของคนพิมพ์เองไม่ได้รับ typing** (ADR 0005 ข้อ 2: ส่งให้ทุก Connection ของ Club ยกเว้นของคนที่พิมพ์เอง รวมแท็บอื่นของเขา)
- ไม่แก้: Client รีเซ็ตตัวจำกัดตอนกดส่งแต่ Server รีเซ็ตเมื่อบันทึกสำเร็จ ถ้าส่งไม่สำเร็จ typing ถัดไปอาจถูก Server ทิ้งหนึ่งครั้ง (ไม่เสียหาย เพราะ Client ส่งซ้ำใน 3.2 วินาที)
- ชื่อผู้พิมพ์มาจาก progress query ของหน้า Club ไม่ใส่ชื่อใน payload จาก Server
- `banana list`: ไม่มี template ที่เกี่ยวข้อง · ไม่ได้แก้ `internal/engine` / `internal/repo` · ไม่แตะ E2E (Task ไม่ได้ขอ)

### รอคุณยืนยัน

- ไม่รู้ชื่อผู้พิมพ์ (รายชื่อสมาชิกยังโหลดไม่เสร็จ) แสดง "✍️ มีคนกำลังพิมพ์…" · PRD ไม่ได้กำหนด
- 1 คน: "✍️ ต้นกำลังพิมพ์…" (ไม่มีเว้นวรรคตาม Mockup) · หลายคน: "✍️ 2 คนกำลังพิมพ์…" ตาม PRD ไม่ระบุชื่อ
- ไม่มีแอนิเมชันจุดสามจุด (Mockup ไม่มี) ข้อความคงที่
