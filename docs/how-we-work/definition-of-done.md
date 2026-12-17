# Definition of Done และจุดตรวจ

ย้ายมาจาก [Handoff v1](../archive/dev-handoff-v1.md) Section 5, 6 และ 8 เมื่อ ศ. 18 ธ.ค. 2569 ส่วน DoD ของแต่ละ Task ดูที่ข้อ 3 ใน [workflow.md](workflow.md)

## MVP เสร็จเมื่อ

- ผ่าน Acceptance Criteria ทุกข้อใน [PRD](../product/requirements.md) Section 4
- Automated Test ครอบคลุม Business Rule ใน Section 8 และ Edge Case ใน Section 9
- หน้าตาตรงกับ [Mockup Look D](../product/mockups/) และใช้รูปแบบวันที่ตาม Section 7.3 ("พ. 25 พ.ย. 2569", "ทำแล้ว เมื่อ 06:58 น.")
- ทุกหน้าในรายการหน้าจอ (Section 6) มี UI States ตาม Section 6.2

## จุดตรวจท้ายสัปดาห์

ถ้าจุดตรวจของสัปดาห์ไม่ผ่าน ห้ามขึ้นสัปดาห์ถัดไป ดูว่าแต่ละ Feature และ Story เป็นอย่างไรได้ที่ [progress-board.md](../product/progress-board.md)

| ช่วง | งาน | จุดตรวจก่อนไปช่วงถัดไป |
|---|---|---|
| สัปดาห์ 1 | ตั้งโปรเจกต์, Design Token Look D, F1 Auth, F2 Profile, F3 Club, F4 Invite | สมัคร → สร้าง Club → เพื่อนเข้าร่วมผ่านลิงก์ได้จริง |
| สัปดาห์ 2 | F6 Check-in, F7 Progress พร้อม **Automated Test ของ BR-G/BR-S ทุกข้อ** | Test ของรอบ, เป้าตามสัดส่วน, การเปลี่ยนเป้า และย้อนหลังข้ามรอบผ่านครบ (E16–E16.2) |
| สัปดาห์ 3 | F5 Membership, F8 Reaction, F9 SSE | ปิดเน็ตแล้วต่อใหม่ ได้เหตุการณ์ที่พลาดครบและไม่ซ้ำ |
| สัปดาห์ 4 | F10 Chat + Typing, F11 Presence + Last seen | กดส่งซ้ำหลังหลุดไม่เกิดข้อความซ้ำ, หลายแท็บยังออนไลน์ |
| สัปดาห์ 5–6 | F12 Script, Landing, Responsive, UI States, Animation M1–M7, ทดสอบรวม, Deploy | ทดสอบที่ 360 / 390 / 768 / 1280 px และเปิดโหมดลดการเคลื่อนไหวแล้ว Animation หยุด |

## จุดเสี่ยงที่ต้องระวัง

1. **Logic รอบและ Streak (F7):** ซับซ้อนที่สุด ให้เขียน Test จากตัวอย่างใน BR-G, BR-S และ Section 9 ก่อนเขียนโค้ด
2. **Check-in พร้อมรูป (F6):** ต้องสำเร็จทั้งหมดหรือไม่สำเร็จเลย ห้ามมี Check-in ที่รูปค้างครึ่งทาง
3. **ตัดสิทธิ์ Real-time ทันที:** เมื่อ Logout, ออกจาก Club, ถูกลบ หรือ Club ถูกลบ ต้องปิด SSE และ WebSocket ของ Club นั้น
4. **Chat ทนการหลุด (F10):** มี Ack, กันข้อความซ้ำ และ Resume ตามลำดับเดิม
5. **ไม่มี Rate Limit ของ Chat** [C #28] แต่ Rate Limit อื่นใน BR-L ยังต้องมี
