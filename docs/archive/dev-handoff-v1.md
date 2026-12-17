# Tiny Habit Club: Handoff สำหรับทีม Dev

> พ. 2 ธ.ค. 2569 · PRD v1.0
>
> **เก็บถาวร (ศ. 18 ธ.ค. 2569):** ไม่อัปเดตแล้ว เนื้อหาที่ยังใช้อยู่ย้ายไป [docs/README.md](../README.md), [CLAUDE.md](../../CLAUDE.md) และ [definition-of-done.md](../how-we-work/definition-of-done.md)

## 1. เอกสารที่ต้องใช้

| เอกสาร | ใช้ทำอะไร |
|---|---|
| [requirements.md](../product/requirements.md) | **แหล่งความจริงหลัก** ถ้า Mockup กับ PRD ไม่ตรงกัน ให้ยึด PRD |
| Canvas "Tiny Habit Club — MVP Mockups" → Tab **Look D — Daily (หลัก)** | หน้าตา, สี, Layout และ Motion Prototype · Tab Look A/B/C เป็น Deprecated ห้ามใช้อ้างอิง |
| [prd-assumption-review.md](prd-assumption-review.md) | บันทึกการ Review ข้อ [P] (ประวัติเท่านั้น ผลรวมอยู่ใน PRD แล้ว) |

ป้ายใน PRD: **[C #n]** คือข้อที่ Product Owner ตัดสินใจเอง ส่วน **[P]** คือข้อที่ PM เสนอและผ่านการ Review แล้ว ทั้งสองแบบเป็นข้อกำหนดที่ต้องทำตาม

## 2. Product ในย่อหน้าเดียว

Web App ให้แฟนหรือเพื่อน (ไม่เกิน 30 คน) รวมกลุ่มเป็น Private Club เพื่อทำ Habit เดียวกัน (1 Club = 1 Habit) เข้าร่วมด้วย Invite Link แล้ว Check-in ทุกวันพร้อมรูปและข้อความได้ เป้ามี 3 แบบ คือทุกวัน, X ครั้งต่อสัปดาห์ (อาทิตย์–เสาร์) และ X ครั้งต่อเดือน Streak นับเป็นจำนวนรอบที่ถึงเป้าติดกัน Core Value คือ Accountability: เห็นว่าเพื่อนทำแล้วหรือยัง และคุยกันได้แบบ Real-time

## 3. ข้อบังคับทางเทคนิค

- **Auth:** Email + Password + JWT ไม่ส่ง Email ใน MVP (Section 4 F1)
- **SSE:** Activity Feed และสถานะวันนี้ ต้อง Resume เหตุการณ์ที่พลาดได้ (Section 12.1)
- **WebSocket:** Chat, Typing Indicator, Presence และ Last seen (Section 12.2)
- **เวลา:** ใช้ Timezone ของ Server คือ Asia/Bangkok ทั้งระบบ (BR-T)
- **ห้ามตัด** F1, F9 (SSE) และ F10 (WebSocket) ไม่ว่ากรณีใด

## 4. Scope และเวลา

ทำ Scope ทั้งหมดใน Section 13 รวมประมาณ **28 วันทำงาน (≈ 5.6 สัปดาห์)** [C #23] ถ้าช้ากว่าแผน ให้ใช้ "แผนลด Scope" ใน Section 13 ตามลำดับ และแจ้ง Product Owner ก่อนตัด

## 5. ลำดับการทำที่แนะนำ

| ช่วง | งาน | จุดตรวจก่อนไปช่วงถัดไป |
|---|---|---|
| สัปดาห์ 1 | ตั้งโปรเจกต์, Design Token Look D, F1 Auth, F2 Profile, F3 Club, F4 Invite | สมัคร → สร้าง Club → เพื่อนเข้าร่วมผ่านลิงก์ได้จริง |
| สัปดาห์ 2 | F6 Check-in, F7 Progress พร้อม **Automated Test ของ BR-G/BR-S ทุกข้อ** | Test ของรอบ, เป้าตามสัดส่วน, การเปลี่ยนเป้า และย้อนหลังข้ามรอบผ่านครบ (E16–E16.2) |
| สัปดาห์ 3 | F5 Membership, F8 Reaction, F9 SSE | ปิดเน็ตแล้วต่อใหม่ ได้เหตุการณ์ที่พลาดครบและไม่ซ้ำ |
| สัปดาห์ 4 | F10 Chat + Typing, F11 Presence + Last seen | กดส่งซ้ำหลังหลุดไม่เกิดข้อความซ้ำ, หลายแท็บยังออนไลน์ |
| สัปดาห์ 5–6 | F12 Script, Landing, Responsive, UI States, Animation M1–M7, ทดสอบรวม, Deploy | ทดสอบที่ 360 / 390 / 768 / 1280 px และเปิดโหมดลดการเคลื่อนไหวแล้ว Animation หยุด |

## 6. จุดเสี่ยงที่ต้องระวัง

1. **Logic รอบและ Streak (F7):** ซับซ้อนที่สุด ให้เขียน Test จากตัวอย่างใน BR-G, BR-S และ Section 9 ก่อนเขียนโค้ด
2. **Check-in พร้อมรูป (F6):** ต้องสำเร็จทั้งหมดหรือไม่สำเร็จเลย ห้ามมี Check-in ที่รูปค้างครึ่งทาง
3. **ตัดสิทธิ์ Real-time ทันที:** เมื่อ Logout, ออกจาก Club, ถูกลบ หรือ Club ถูกลบ ต้องปิด SSE และ WebSocket ของ Club นั้น
4. **Chat ทนการหลุด (F10):** มี Ack, กันข้อความซ้ำ และ Resume ตามลำดับเดิม
5. **ไม่มี Rate Limit ของ Chat** [C #28] แต่ Rate Limit อื่นใน BR-L ยังต้องมี

## 7. เรื่องที่ทีม Dev ต้องเสนอเอง

- **Q4:** ที่ Deploy, Domain และ HTTPS (มีผลต่อการตั้งค่า Proxy ให้ SSE และ WebSocket)
- Tech Stack, Database และที่เก็บรูป (PRD ไม่ได้กำหนด) ต้องรองรับให้รูปเห็นได้เฉพาะสมาชิก (US-6.1 AC1.6)

## 8. Definition of Done

- ผ่าน Acceptance Criteria ทุกข้อใน Section 4
- Automated Test ครอบคลุม Business Rule ใน Section 8 และ Edge Case ใน Section 9
- หน้าตาตรงกับ Tab Look D และใช้รูปแบบวันที่ตาม Section 7.3 ("พ. 25 พ.ย. 2569", "ทำแล้ว เมื่อ 06:58 น.")
- ทุกหน้าในรายการหน้าจอ (Section 6) มี UI States ตาม Section 6.2
