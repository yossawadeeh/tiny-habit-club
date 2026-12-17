---
id: 031
title: เข้าร่วมด้วยลิงก์เดิมแทรกได้ระหว่างที่รีเซ็ตลิงก์ (race ของ Join กับ Reset/Remove)
feature: invite-link
kind: fix
touches: [US-4.2, US-5.2, US-4.3]
status: todo
week: 3
estimate: 0.5d
risk: medium
depends_on: [010, 025]
branch: fix/invite-join-reset-race
prd: [US-4.2, US-5.2, US-4.3]
---

## เป้าหมาย

เมื่อ Owner รีเซ็ต Invite Link (US-4.2 AC1) หรือลบสมาชิกพร้อมรีเซ็ตลิงก์ (US-5.2 AC4) ลิงก์เดิมต้องใช้เข้าร่วมไม่ได้ทันที แม้มีคนกด "เข้าร่วม" ด้วยลิงก์เดิมในจังหวะเดียวกัน

## Scope

- [ ] API: `clubUsecase.Join` ตรวจ token ด้วย `FindByInviteToken` **นอก** transaction แล้วค่อยเรียก `clubRepository.Join` ซึ่ง lock แถว `clubs` ด้วย id อย่างเดียว ถ้า Reset/Remove (ที่เปลี่ยน `invite_token`) commit ระหว่างนั้น Join ที่รอ lock อยู่จะเพิ่มสมาชิกด้วยลิงก์ที่ถูกรีเซ็ตไปแล้ว
- [ ] แนวทางที่เสนอ: ส่ง token เข้า `clubRepository.Join` แล้ว lock ด้วย `SELECT id FROM clubs WHERE id = ? AND invite_token = ? FOR UPDATE` · ไม่พบแถว (`ErrNotFound`) → `INVITE_INVALID` "ลิงก์นี้ใช้ไม่ได้ ขอลิงก์ใหม่จากเพื่อน" เหมือนลิงก์ที่ไม่มีอยู่ (US-4.3 AC6)
- [ ] ไม่เปลี่ยนลำดับ lock เดิม (club → user) เพื่อไม่ให้ deadlock กับการสร้าง Club

## Acceptance Criteria

- [ ] US-4.2 AC1: หลัง Reset commit แล้ว ไม่มี Join ใดที่ใช้ token เดิมสำเร็จ แม้เริ่มก่อน Reset
- [ ] US-5.2 AC4: ลบสมาชิกพร้อมรีเซ็ตลิงก์ คนที่ถูกลบกลับเข้าด้วยลิงก์เดิมไม่ได้ แม้กดเข้าร่วมพร้อมกัน
- [ ] Join ด้วยลิงก์ที่ยังใช้ได้ทำงานเหมือนเดิม (เพดาน 30 คน, 20 Club, เข้าร่วมซ้ำได้ Club เดิม)

## Test ที่ต้องมี

- [ ] Integration (Postgres จริง): เปิด transaction A ที่รีเซ็ต token และค้าง lock แถว `clubs` ไว้ → เริ่ม Join ด้วย token เดิมใน goroutine (รอ lock) → commit A → Join ต้องได้ `ErrNotFound`/`INVITE_INVALID` และไม่มีแถว `club_members` ใหม่
- [ ] Repository: `Join` ด้วย token ผิดได้ `ErrNotFound` · token ถูกทำงานเหมือนเดิม (test เดิมของ 010 ยังผ่าน)

## นอก Scope

- การบล็อกคนที่ถูกลบไม่ให้กลับเข้ามา (PRD Q1 ปิดแล้ว ใช้รีเซ็ตลิงก์แทน)

## Notes

- พบระหว่างรีวิว Task 025 (จ. 14 ธ.ค. 2569) ไม่ได้แก้ใน Branch ของ 025
- ช่วงเวลาที่เกิดได้สั้นมาก (ต้องกด "เข้าร่วม" ระหว่างที่ Reset/Remove กำลัง commit) แต่ผิดกติกาที่ผู้ใช้เลือกไว้ ([C #38])
