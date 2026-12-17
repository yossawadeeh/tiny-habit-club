---
id: 023
title: Reaction 5 แบบต่อ Check-in (เปลี่ยน/ยกเลิกได้) และอัปเดตสด
feature: reaction
kind: story
covers: [US-8.1]
touches: []
status: in-progress
week: 5
estimate: 1d
risk: medium
depends_on: [021]
branch: feat/reaction-checkin
prd: [US-8.1, BR-R, US-9.1, US-6.1, US-6.3, E10, RT-S2, PRD-6.2]
---

## เป้าหมาย

สมาชิกกด Reaction 🔥 👏 💪 ❤️ 🎉 ให้ Check-in ของเพื่อน (และของตัวเอง) ได้ เปลี่ยนหรือกดซ้ำเพื่อยกเลิกได้ และทุกคนที่ดู Club อยู่เห็นภายใน 2 วินาที

## Scope

- [ ] DB / Migration: `reactions` (`check_in_id` FK `ON DELETE CASCADE`, `user_id`, `emoji` CHECK 5 ค่า, `created_at`, `updated_at`) พร้อม **unique (check_in_id, user_id)** (BR-R)
- [ ] API `PUT /api/clubs/:clubId/check-ins/:checkInId/reaction` (ตั้งหรือเปลี่ยน) และ `DELETE` (ยกเลิก) พร้อม `.Doc(...)`: เฉพาะสมาชิก active, Check-in ต้องอยู่ใน Club นั้น (ไม่เชื่อ ID จาก Client), กดให้ตัวเองได้ (AC4), Check-in เก่าได้ไม่จำกัดเวลา (AC5) รวม Check-in ของคนที่ออกไปแล้ว
- [ ] ข้อมูล Reaction ในรายการ Check-in ของ Feed: จำนวนแยกตาม Emoji, รายชื่อคนกดแต่ละแบบ และ Reaction ของฉัน
- [ ] Activity "X กด 🔥 ให้ Check-in ของ Y" (US-9.1 AC1): กดครั้งแรก = 1 Activity · เปลี่ยน Emoji = แก้ Activity เดิม ไม่สร้างใหม่ · ยกเลิก = ลบ Activity นั้นโดยไม่แสดงว่ายกเลิก · กดให้ Check-in ของตัวเองไม่สร้าง Activity
- [ ] เหตุการณ์ `reaction.set` / `reaction.deleted` ผ่าน Stream (RT-S2, AC7)
- [ ] ยกเลิก Check-in → Reaction และ Activity ของ Reaction หายไปด้วย และหน้าจอเพื่อนอัปเดตจาก `checkin.deleted` (US-6.3 AC2, E10)
- [ ] UI ตาม Look D (`docs/product/mockups/club.dc.html`, `docs/product/mockups/interactions.dc.html`): ปุ่ม ＋ เปิดตัวเลือก 5 แบบเหนือปุ่ม (PRD 6.2), ชิป "🔥 2" ไฮไลต์อันที่ฉันกด, กดชิปเดิมซ้ำ = ยกเลิก, Hover (Desktop) / แตะค้าง (มือถือ) เห็นว่าใครกดอะไร (AC6) และแสดงในหน้าดูรูปเต็มจอของ 013 ด้วย
- [ ] Optimistic update แล้วยึดผลจาก Server เมื่อเหตุการณ์หรือ response กลับมา

## Acceptance Criteria

- [ ] US-8.1 AC1–AC7 · BR-R · E10
- [ ] US-9.1 AC1 (Reaction ต่อ Check-in)
- [ ] กดเร็ว ๆ หลายครั้งหรือจาก 2 แท็บ ไม่เกิดแถวซ้ำ (unique + upsert)
- [ ] คนนอก Club หรือ Check-in ที่ไม่อยู่ใน Club นั้น → 404

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [ ] BR-R: 1 คน 1 Reaction ต่อ Check-in · เปลี่ยน Emoji แล้วยังมี 1 แถว · DELETE แล้วไม่มีแถว · Emoji นอก 5 แบบ → 400
- [ ] กดให้ตัวเองได้ · กดให้ Check-in เมื่อเดือนที่แล้วได้ · กดให้ Check-in ของคนที่ออกไปแล้วได้
- [ ] **Integration:** PUT พร้อมกัน 5 request → 1 แถว
- [ ] E10: ยกเลิก Check-in ที่มี Reaction → Reaction และ Activity ของ Reaction ถูกลบ
- [ ] Activity: กดครั้งแรก 1 รายการ · เปลี่ยน Emoji ยังมี 1 รายการ (Emoji ใหม่) · ยกเลิกแล้วไม่มีรายการ · กดให้ตัวเองไม่มีรายการ
- [ ] Activity: กดครั้งแรก 1 รายการ · เปลี่ยน Emoji ยังมี 1 รายการ (Emoji ใหม่) · ยกเลิกแล้วไม่มีรายการ · กดให้ตัวเองไม่มีรายการ
- [ ] Web: ตัวเลือก 5 แบบ, เปลี่ยน, กดซ้ำเพื่อยกเลิก, จำนวนและรายชื่อ, รับ `reaction.set` จากคนอื่นแล้วตัวเลขเปลี่ยน

## นอก Scope

- Animation M5 Emoji เด้ง (สัปดาห์ 5–6) · Reaction ต่อข้อความ Chat (ไม่มีใน PRD)

## Notes

- **ตัดสินแล้ว (ผู้ใช้, อา. 13 ธ.ค. 2569):** กดครั้งแรก = 1 Activity · เปลี่ยน Emoji = แก้ Activity เดิม ไม่สร้างใหม่ · ยกเลิก = ลบ Activity นั้นโดยไม่แสดงว่ายกเลิก (เหมือนยกเลิก Check-in ใน US-6.3 AC2) · กดให้ตัวเองไม่สร้าง Activity
- ตาราง `reactions` ต้อง cascade ตาม Check-in → Club เพื่อให้การลบ Club ของ 026 ลบตามได้ และเพิ่มตารางนี้ใน Integration test ของ 026
- **ทางเทคนิค:** Reaction แสดงบนรายการ Check-in ใน `features/activity` ถ้าต้องใช้ในหน้ารูปเต็มจอของ feature อื่นด้วย ให้ส่งผ่าน page หรือย้ายส่วนที่ใช้ร่วมไป `src/components` เพื่อไม่ import ข้าม feature
- กู้คืนเมื่อ พ. 18 ธ.ค. 2569 จากบันทึกของ Agent ที่เขียนร่างไว้ (ร่างเดิมใน worktree ที่ยังไม่ commit หายไปตอนจัดโครงสร้างเอกสาร 033) เนื้อหาเป็นของวันที่ 13 ธ.ค. ให้ตรวจกับ PRD ล่าสุด ([C #37]–[C #52]) ตอนวางแผน
