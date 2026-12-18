---
id: 041
title: Typing Indicator ในห้อง Chat ("มายด์กำลังพิมพ์…" / "2 คนกำลังพิมพ์…")
feature: group-chat
kind: story
covers: [US-10.1]
touches: []
status: in-progress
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

- [ ] WS `chat.typing` ไม่บันทึก DB, Server กรองให้ไม่เกิน 1 ครั้งต่อ 3 วินาทีต่อคน และไม่ส่งกลับให้ตัวเอง (RT-W12)
- [ ] UI ใต้ห้อง Chat: 1 คน "X กำลังพิมพ์…", หลายคน "N คนกำลังพิมพ์…" หายเมื่อเงียบเกิน 5 วินาทีหรือคนนั้นส่งข้อความแล้ว (AC10)

## Acceptance Criteria

- [ ] US-10.1 AC10 · RT-W12

## Test ที่ต้องมี

- [ ] Server: ส่ง typing ถี่ ๆ → กระจายไม่เกิน 1 ครั้ง/3 วินาที (clock ปลอม)
- [ ] Web: แสดง/ซ่อนตาม 5 วินาที, หายเมื่อได้ข้อความจากคนนั้น, ข้อความหลายคน (fake timers)

## นอก Scope

- Presence (042)

## Notes
