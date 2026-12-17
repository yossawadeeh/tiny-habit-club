---
id: 023
title: Reaction 5 แบบต่อ Check-in (เปลี่ยน/ยกเลิกได้) และอัปเดตสด
feature: reaction
kind: story
covers: [US-8.1]
touches: []
status: review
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

- [x] DB / Migration: `reactions` (`check_in_id` FK `ON DELETE CASCADE`, `user_id`, `emoji` CHECK 5 ค่า, `created_at`, `updated_at`) พร้อม **unique (check_in_id, user_id)** (BR-R)
- [x] API `PUT /api/clubs/:clubId/check-ins/:checkInId/reaction` (ตั้งหรือเปลี่ยน) และ `DELETE` (ยกเลิก) พร้อม `.Doc(...)`: เฉพาะสมาชิก active, Check-in ต้องอยู่ใน Club นั้น (ไม่เชื่อ ID จาก Client), กดให้ตัวเองได้ (AC4), Check-in เก่าได้ไม่จำกัดเวลา (AC5) รวม Check-in ของคนที่ออกไปแล้ว
- [x] ข้อมูล Reaction ในรายการ Check-in ของ Feed: จำนวนแยกตาม Emoji, รายชื่อคนกดแต่ละแบบ และ Reaction ของฉัน
- [x] Activity "X กด 🔥 ให้ Check-in ของ Y" (US-9.1 AC1): กดครั้งแรก = 1 Activity · เปลี่ยน Emoji = แก้ Activity เดิม ไม่สร้างใหม่ · ยกเลิก = ลบ Activity นั้นโดยไม่แสดงว่ายกเลิก · กดให้ Check-in ของตัวเองไม่สร้าง Activity
- [x] เหตุการณ์ `reaction.set` / `reaction.deleted` ผ่าน Stream (RT-S2, AC7)
- [x] ยกเลิก Check-in → Reaction และ Activity ของ Reaction หายไปด้วย และหน้าจอเพื่อนอัปเดตจาก `checkin.deleted` (US-6.3 AC2, E10)
- [x] UI ตาม Look D (`docs/product/mockups/club.dc.html`, `docs/product/mockups/interactions.dc.html`): ปุ่ม ＋ เปิดตัวเลือก 5 แบบเหนือปุ่ม (PRD 6.2), ชิป "🔥 2" ไฮไลต์อันที่ฉันกด, กดชิปเดิมซ้ำ = ยกเลิก, Hover (Desktop) / แตะค้าง (มือถือ) เห็นว่าใครกดอะไร (AC6) และแสดงในหน้าดูรูปเต็มจอที่เปิดจาก Feed ด้วย (ตัวที่เปิดจาก Today card / popup Check-in ของฉันยังไม่แสดง ดู "รอคุณยืนยัน" ข้อ 7)
- [x] Optimistic update แล้วยึดผลจาก Server เมื่อเหตุการณ์หรือ response กลับมา

## Acceptance Criteria

- [x] US-8.1 AC1–AC7 · BR-R · E10
- [x] US-9.1 AC1 (Reaction ต่อ Check-in)
- [x] กดเร็ว ๆ หลายครั้งหรือจาก 2 แท็บ ไม่เกิดแถวซ้ำ (unique + upsert)
- [x] คนนอก Club หรือ Check-in ที่ไม่อยู่ใน Club นั้น → 404

## Test ที่ต้องมี (เขียนก่อนโค้ด)

- [x] BR-R: 1 คน 1 Reaction ต่อ Check-in · เปลี่ยน Emoji แล้วยังมี 1 แถว · DELETE แล้วไม่มีแถว · Emoji นอก 5 แบบ → 400
- [x] กดให้ตัวเองได้ · กดให้ Check-in เมื่อเดือนที่แล้วได้ · กดให้ Check-in ของคนที่ออกไปแล้วได้
- [x] **Integration:** PUT พร้อมกัน 5 request → 1 แถว
- [x] E10: ยกเลิก Check-in ที่มี Reaction → Reaction และ Activity ของ Reaction ถูกลบ
- [x] Activity: กดครั้งแรก 1 รายการ · เปลี่ยน Emoji ยังมี 1 รายการ (Emoji ใหม่) · ยกเลิกแล้วไม่มีรายการ · กดให้ตัวเองไม่มีรายการ
- [x] Web: ตัวเลือก 5 แบบ, เปลี่ยน, กดซ้ำเพื่อยกเลิก, จำนวนและรายชื่อ, รับ `reaction.set` จากคนอื่นแล้วตัวเลขเปลี่ยน

## นอก Scope

- Animation M5 Emoji เด้ง (สัปดาห์ 5–6) · Reaction ต่อข้อความ Chat (ไม่มีใน PRD)

## Notes

- **ตัดสินแล้ว (ผู้ใช้, อา. 13 ธ.ค. 2569):** กดครั้งแรก = 1 Activity · เปลี่ยน Emoji = แก้ Activity เดิม ไม่สร้างใหม่ · ยกเลิก = ลบ Activity นั้นโดยไม่แสดงว่ายกเลิก (เหมือนยกเลิก Check-in ใน US-6.3 AC2) · กดให้ตัวเองไม่สร้าง Activity
- ตาราง `reactions` ต้อง cascade ตาม Check-in → Club เพื่อให้การลบ Club ของ 026 ลบตามได้ และเพิ่มตารางนี้ใน Integration test ของ 026
- **ทางเทคนิค:** Reaction แสดงบนรายการ Check-in ใน `features/activity` ถ้าต้องใช้ในหน้ารูปเต็มจอของ feature อื่นด้วย ให้ส่งผ่าน page หรือย้ายส่วนที่ใช้ร่วมไป `src/components` เพื่อไม่ import ข้าม feature
- กู้คืนเมื่อ พ. 18 ธ.ค. 2569 จากบันทึกของ Agent ที่เขียนร่างไว้ (ร่างเดิมใน worktree ที่ยังไม่ commit หายไปตอนจัดโครงสร้างเอกสาร 033) เนื้อหาเป็นของวันที่ 13 ธ.ค. ให้ตรวจกับ PRD ล่าสุด ([C #37]–[C #52]) ตอนวางแผน

- **ผลการตรวจ (รันจริงใน worktree `thc-wt-023`, DB `thc_lane_023`):** `pnpm test:api` ok ทุกแพ็กเกจ · `pnpm test:api:integration` ok ทุกแพ็กเกจ (handler/repository/usecase) · `pnpm lint:api` exit 0 · `go vet -tags integration ./...` exit 0 · `pnpm test:web` 37 ไฟล์ 340 test ผ่าน · `pnpm typecheck:web` exit 0 · `pnpm lint:web` exit 0 · `pnpm test:e2e:web` 7 passed (รวม `reactions.spec.ts` 2 test, รันซ้ำ `--repeat-each=3` ผ่าน 6/6)
- **การตัดสินทางเทคนิค:** เขียน Reaction ภายใน `ClubEventLog.Record` (ล็อกแถว `clubs` ก่อน, Transaction เดียว, publish หลัง commit) และตรวจสมาชิก + Check-in ซ้ำภายใน Lock (ไม่มีช่องว่างแบบ task 052) · Upsert ด้วย `INSERT … ON CONFLICT (check_in_id, user_id) DO UPDATE` · Event ใน Stream พก id เท่านั้น (`checkInId`, `activityId`, `checkInActivityId`) Web ดึงข้อมูลจาก API แล้ว upsert ตาม id · E10 ใช้ FK cascade (`reactions` และ `activities` cascade จาก `check_ins`) และ Web ลบ Item ของ Reaction ตาม `checkInId` เมื่อได้ `checkin.deleted` · Web ใช้คิวต่อ Club (`feed-sync.ts`) ร่วมกับ listener เดิม ทำ optimistic update แล้ว refetch Item ของ Check-in ผ่านคิวเดียวกัน · Migration `20261218060000_create_reactions` (+ `activities.reaction_id` FK cascade) ทดสอบ down/up แล้ว · ไม่แก้ `internal/engine` และ `internal/repo`
- **แก้ตามรีวิว:** Tooltip แตะค้างมี Timer ซ่อนแยกจาก Timer แตะค้าง (ปล่อยนิ้วแล้วยังซ่อนใน 4 วินาที) · Event `reaction.set` ที่ตามหลัง PUT ของฉันจะไม่ทำให้ดึง Item ของ Check-in ใหม่ขณะที่ยังมี Request ของฉันค้างอยู่ (`pendingReactions` ใน `feed-sync.ts`) การดึงครั้งสุดท้ายหลัง Request สุดท้ายครอบคลุมให้ · Response ของ PUT/DELETE สร้าง summary ภายใน Lock และ Transaction เดียวกับการเขียน · เมนูโฟกัส Emoji ที่เลือกไว้ก่อน
- **Integration test ของ 026 (ลบ Club):** เพิ่มตาราง `reactions` และ Activity ของ Reaction ใน `internal/repository/club_delete.integration_test.go` แล้ว
- **frontend-review:** ไม่พบ 🔴 · 🟡 เพิ่มการเลื่อนด้วยลูกศรในเมนู Reaction พร้อม test แล้ว · 🟢 ค้างไว้: ยังไม่มี unit test ของการคำนวณตำแหน่งเมนู/tooltip · Reaction ยังไม่แสดงใน PhotoViewer ที่เปิดจาก Today card / popup Check-in (feature อื่น)
- **ลองอย่างไร:** `docker compose up -d --wait`, `pnpm migrate:api up`, `pnpm dev:api`, `pnpm dev:web` เปิด 2 บัญชีใน Club เดียวกัน, ให้คนหนึ่ง Check-in แล้วอีกคนกด ＋ เลือก Emoji (Hover ที่ชิปดูว่าใครกด) · เปลี่ยน Emoji / กดชิปเดิมซ้ำเพื่อยกเลิก · ยกเลิก Check-in แล้วดูว่า Reaction และ Item หายจากหน้าอีกคน · Refresh แล้วต้องเห็นเหมือนเดิม
- **โค้ดที่ควรอ่าน:** `apps/api/internal/usecase/reaction.implem.go`, `internal/repository/activity.implem.go` (query ของ Feed), `apps/api/migrations/20261218060000_create_reactions.up.sql`, `apps/web/src/features/activity/{api/feed-sync.ts,hooks/use-activities.ts,hooks/use-reactions.ts,components/reaction-bar.tsx}`
- **รอคุณยืนยัน (เลือกตัวเลือกที่แนะนำไปแล้ว):**
  1. ลำดับชิปคงที่ 🔥 👏 💪 ❤️ 🎉 (ไม่เรียงตามจำนวน) รายชื่อเรียงตามลำดับที่กด
  2. เลือก Emoji ที่ตัวเองกดอยู่แล้วในเมนู = ยกเลิก (เหมือนกดชิปของฉันซ้ำ)
  3. PUT Emoji เดิมซ้ำเป็น no-op เงียบ ๆ · DELETE ตอนไม่มี Reaction ตอบ 200 และเงียบ
  4. ข้อความ Item "X กด 🔥 ให้ Check-in ของ Y" (ตัวเองต่อท้าย "(คุณ)") ใช้ Emoji เป็นไอคอน · เปลี่ยน Emoji = แก้ Item เดิมที่ตำแหน่งเดิม · กดใหม่หลังยกเลิก = Item ใหม่ด้านบน
  5. ดูว่าใครกด: Hover / Focus ด้วยคีย์บอร์ดบน Desktop, แตะค้าง 450 ms บนมือถือ (แสดง 4 วินาที) ใช้คำว่า "คุณ" สำหรับตัวเอง
  6. Reaction ของสมาชิกที่ออกไปแล้วยังอยู่และนับรวม (BR-M6) แต่คนที่ออกแล้วกดเพิ่มไม่ได้ (404)
  7. แสดง Reaction เฉพาะใน Feed และหน้ารูปเต็มจอที่เปิดจาก Feed · PhotoViewer ที่เปิดจาก Today card / popup Check-in ไม่แสดง (ไม่ import ข้าม feature) ถ้าต้องการให้แสดงต้องสร้าง Task แยก
  8. PhotoViewer แสดงชื่อเจ้าของรูปเพิ่ม (prop `author`)
  9. เมื่อกดไม่สำเร็จ แสดง Toast "ทำรายการไม่สำเร็จ · ลองใหม่" และสถานะย้อนกลับตามที่ Server มี
