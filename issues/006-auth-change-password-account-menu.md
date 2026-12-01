---
id: 006
title: เปลี่ยน Password และเมนูบัญชี
status: todo
week: 1
estimate: 0.5d
risk: low
depends_on: [005]
branch: feat/auth-change-password
prd: [US-1.3, 6.1]
---

## เป้าหมาย

ผู้ใช้เปลี่ยน Password ได้ โดยอุปกรณ์อื่นถูก Logout และมีเมนูบัญชีให้ไปหน้าโปรไฟล์, เปลี่ยนรหัสผ่าน และออกจากระบบ

## Scope

- [ ] API เปลี่ยน Password ที่ Revoke Session อื่นทั้งหมด ยกเว้น Session ปัจจุบัน
- [ ] หน้าเปลี่ยนรหัสผ่าน
- [ ] เมนูบัญชีบน Desktop (เปิดขึ้นด้านบนจากปุ่มบัญชี) และบน Mobile (ปุ่ม 👤)

## Acceptance Criteria

- [ ] US-1.3 AC1–AC2
- [ ] Password ใหม่ใช้กฎเดียวกับตอนสมัคร (US-1.1 AC3)

## Test ที่ต้องมี

- [ ] Password ปัจจุบันผิดแล้วเปลี่ยนไม่ได้
- [ ] หลังเปลี่ยน Session อื่นใช้ไม่ได้ แต่ Session ปัจจุบันยังใช้ได้

## นอก Scope

- ลืมรหัสผ่าน (ไม่มี Email ใน MVP) และ F12 Admin Reset

## Notes
