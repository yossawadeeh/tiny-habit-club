---
id: 044
title: UI States ครบทุกหน้า (Skeleton, Empty, Toast, Error) ตาม PRD 6.2
feature: ui-polish
kind: story
status: done
week: 5
estimate: 1d
risk: medium
depends_on: [022, 023, 040]
branch: feat/ui-polish-ui-states
prd: [PRD-6.2, PRD-6]
covers: []
touches: []
---

## เป้าหมาย

ทุกหน้าในรายการหน้าจอ (Section 6) มีสถานะครบตาม 6.2: ไม่มีหน้าว่างตอนโหลด, มี Empty state เชิญชวน, Toast หลังทำสำเร็จ และข้อความ Error ภาษาไทย

## Scope

- [x] ไล่ทุกหน้าเทียบตาราง 6.2 และ Mockup ทำเป็นตารางใน Notes (หน้า × State: มี/ขาด)
- [x] เติมส่วนที่ขาด: Skeleton, Empty state พร้อมปุ่มคัดลอก Invite Link (Activity, Chat), Toast ~3 วินาที, ดูรูปเต็มจอปิดด้วย ✕/Esc, Error/ลองใหม่
- [x] ข้อที่ PRD ไม่ระบุ ให้เลือกตามที่แนะนำและจดในลิสต์รอยืนยัน

## Acceptance Criteria

- [x] ทุกแถวในตาราง 6.2 มีในทุกหน้าที่เกี่ยวข้อง (ตารางใน Notes ไม่มีช่องขาด)

## Test ที่ต้องมี

- [x] Web unit: Skeleton ตอนโหลด, Empty state, Toast หายเอง (fake timers) ของหน้าที่เติมใหม่

## นอก Scope

- Responsive (045), Animation (046–047)

## Notes

### Audit: หน้า × State (หลังเติม)

สัญลักษณ์: ✅ มีอยู่แล้ว (ตรวจแล้ว ไม่แตะ) · 🆕 เติมใน Task นี้ · – ไม่เกี่ยวกับหน้านั้น (มีเหตุผล)

| หน้า / ส่วน                                 | Skeleton                                    | Empty                                                                  | Error + ลองใหม่                                                        | Toast หลังสำเร็จ                         |
| ----------------------------------------- | ------------------------------------------- | ---------------------------------------------------------------------- | --------------------------------------------------------------------- | -------------------------------------- |
| Landing                                   | – (หน้าคงที่ ไม่โหลดข้อมูล)                       | –                                                                      | –                                                                     | –                                      |
| สมัคร / Login                              | – (ไม่มีข้อมูลให้โหลด; ฟอร์มแสดงทันที)              | –                                                                      | ✅ ข้อความ Error ใน alert (ฟอร์ม ลองกดซ้ำได้)                             | – (พาไปหน้าถัดไป)                        |
| Guard ทุกหน้าที่ต้อง Login (RequireAuth)       | ✅                                          | –                                                                      | ✅                                                                    | –                                      |
| Home: รายการ Club                         | ✅ CardSkeleton                             | ✅ (ปรับข้อความตาม Mockup 🆕: "เริ่ม Habit แรกของคุณ" + "🚀 สร้าง Club แรก") | ✅                                                                    | ✅ (Check-in)                          |
| Home: เมนูซ้าย "CLUB ของฉัน"                 | 🆕                                          | ✅ "ยังไม่มี Club"                                                        | 🆕                                                                    | –                                      |
| สร้าง Club                                 | –                                           | –                                                                      | ✅                                                                    | ✅ "สร้าง Club แล้ว"                     |
| Club: ส่วนหัว/โหลด Club                     | ✅ ClubLoader                               | –                                                                      | ✅ + ✅ "ไม่พบ Club นี้"                                                 | ✅ คัดลอกลิงก์                            |
| Club: วันนี้ (การ์ด/เป้า/ปฏิทิน/Streak)          | ✅                                          | ✅ (คนเดียวก็แสดงตามปกติ)                                                 | ✅ ทั้งสถานะและปฏิทิน                                                     | ✅                                     |
| Club: Activity                            | ✅                                          | ✅ + ปุ่มคัดลอก Invite Link                                               | ✅ (รวมโหลดหน้าเก่าไม่สำเร็จ)                                             | ✅ คัดลอกลิงก์                            |
| Club: Chat                                | ✅                                          | ✅ + ปุ่มคัดลอก Invite Link                                               | ✅ (รวมส่งไม่สำเร็จ ลองใหม่)                                              | ✅ คัดลอกลิงก์                            |
| ตั้งค่า Club (+ สมาชิก, Invite Link, ลบ Club) | ✅                                          | –                                                                      | ✅                                                                    | ✅ บันทึกแล้ว / รีเซ็ตลิงก์ / ลบออก / ลบ Club |
| เข้าร่วมจาก Invite Link                     | 🆕 ตอนรอ Session (เดิมหน้าว่าง) + ✅ ตอนรอลิงก์  | –                                                                      | 🆕 ลองใหม่เมื่อไม่ใช่ลิงก์เสีย (ลิงก์เสีย = ข้อความเดียว ไม่มีลองใหม่ ตาม US-4.3 AC6) | 🆕 "เข้าร่วม Club แล้ว"                   |
| Profile / เปลี่ยนรหัสผ่าน / เมนูบัญชี            | – (ข้อมูลมาจาก Session ที่ RequireAuth รอให้แล้ว) | –                                                                      | ✅                                                                    | ✅ บันทึกแล้ว / ตั้งรหัสผ่านใหม่แล้ว            |
| URL ที่ไม่มีหน้า                               | –                                           | 🆕 หน้า "ไม่พบหน้านี้" + กลับหน้าแรก (เดิมเป็น PagePlaceholder "จะทำใน Task —") | –                                                                     | –                                      |

แถวอื่นของตาราง 6.2: Check-in แล้ววันนี้ ✅ · ยังไม่ได้ Check-in เมื่อวาน (แถบ + ย้อนหลัง) ✅ · ย้อนหลังแล้ว [C #52] ✅ (ย้ายไปปฏิทิน) · เป้าใหม่รอมีผล ✅ · สมาชิกทั่วไป ⋯ ออกจาก Club ✅ · เลือก Reaction ✅ · ดูรูปเต็มจอปิดด้วย ✕/Esc/พื้นหลัง ✅ (เพิ่ม Test `photo-viewer.test.tsx` เพราะเดิมไม่มี) · Toast ~3 วินาที ✅ (เพิ่ม Test: live region, สองอันซ้อนกัน) · Skeleton ลดการเคลื่อนไหว 🆕 (`motion-reduce:animate-none`).

ไม่มีช่องที่ยังขาด

### สิ่งที่เติม

- `JoinPage`: ระหว่างรอ Session แสดง Skeleton แทน `null`; `JoinClub` export `JoinSkeleton`
- `JoinClub`: ปุ่ม "ลองใหม่" เมื่อโหลดลิงก์ไม่สำเร็จด้วยเหตุอื่นที่ไม่ใช่ `INVITE_INVALID`; Toast "เข้าร่วม Club แล้ว"
- `ClubNav`: Skeleton ตอนโหลดและข้อความ Error + ลองใหม่ (เดิมว่างเปล่า)
- `NotFoundPage` แทน `PagePlaceholder` (ลบ `components/page-placeholder.tsx` เพราะไม่มีที่ใช้แล้ว)
- Home empty state ปรับข้อความตาม `error-and-special-states.dc.html`
- ไม่เพิ่ม dependency

### รอคุณยืนยัน (PRD ไม่ระบุ เลือกตามที่แนะนำไปแล้ว)

1. Toast "เข้าร่วม Club แล้ว" หลังกดเข้าร่วม (แนะนำ: มี เพราะ 6.2 ให้แจ้งหลังสำเร็จ)
2. ข้อความหน้า 404: "ไม่พบหน้านี้ · ลิงก์อาจพิมพ์ผิดหรือหน้านี้ถูกย้ายแล้ว" ปุ่ม "กลับหน้าแรก" ไป `/home` (Guest จะถูกพาไป Login ก่อน)
3. หน้า Invite ที่โหลดไม่สำเร็จเพราะเน็ต/Server: แสดงข้อความ Error + ปุ่ม "ลองใหม่" ข้างปุ่ม "ไปหน้าแรก"
4. ข้อความ Home ว่างยึด Mockup ("เริ่ม Habit แรกของคุณ") แทนข้อความเดิม
5. Activity/Chat ว่างใช้ข้อความตาม PRD 6.2 + ปุ่มคัดลอก Invite Link (Mockup interactions มีอีกแบบที่เพิ่มปุ่ม "✓ Check-in" และ "🔗 ชวนเพื่อน" ไม่ได้เปลี่ยน)

### ผลตรวจ (self-review ตาม frontend-review)

- โครงสร้าง: Page ใช้ feature ผ่าน barrel (`JoinSkeleton`), ไม่มี import ข้าม feature, `NotFoundPage` อยู่ `pages/`
- `pnpm test:web` 59 files / 468 tests ผ่าน · `pnpm typecheck:web` ผ่าน · `pnpm lint:web` ผ่าน · ไม่แตะ E2E
- **รีวิว (Sonnet medium, 18 ธ.ค. 2569):** ไม่พบ Blocker · ข้ามโดยตั้งใจ (เรื่องเล็ก): `aria-label` บน wrapper ของ skeleton ที่ไม่มี role (skeleton เป็น `aria-hidden` อยู่แล้ว), ปุ่ม "ลองใหม่" ของ ClubNav ไม่มีตัวบอกว่ากำลังโหลดซ้ำ · หน้า 404 อยู่ใต้ PublicShell ตั้งใจให้ไม่มีเมนูแอป ทางกลับคือปุ่ม "กลับหน้าแรก" (ผู้ที่ยังไม่ Login จะถูกพาไป Login ก่อนผ่าน RequireAuth)
