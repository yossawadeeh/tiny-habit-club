---
id: 005
title: อายุ Session, ต่ออายุ และ Logout แบบ Revoke
status: todo
week: 1
estimate: 1d
risk: high
depends_on: [004]
branch: feat/auth-session-logout
prd: [US-1.2]
---

## เป้าหมาย

Session อยู่ได้ 7 วันนับจากการใช้งานล่าสุด และ Logout แล้วใช้ Session เดิมไม่ได้อีกเลย

## Scope

- [ ] ต่ออายุ Session แบบ Sliding 7 วัน
- [ ] Logout ที่ Revoke Session ฝั่ง Server
- [ ] จุดเชื่อม (Hook หรือ Event) "Session ถูก Revoke" ไว้ให้ SSE และ WebSocket ใช้ปิด Connection ในภายหลัง (F9–F11)
- [ ] ฝั่ง Web: ต่ออายุ Token อัตโนมัติ ถ้า Session หมดอายุให้กลับไปหน้า Login พร้อมพากลับหน้าเดิม

## Acceptance Criteria

- [ ] US-1.2 AC3
- [ ] US-1.2 AC4 ในส่วน API (ส่วน Real-time ใช้จุดเชื่อมที่เตรียมไว้)

## Test ที่ต้องมี

- [ ] ใช้งานวันที่ 6 แล้ว Session ต่ออายุ ส่วนไม่ใช้งานเกิน 7 วันแล้ว Session หมดอายุ (ใช้ Clock ที่ควบคุมได้)
- [ ] หลัง Logout ทั้ง Access Token และ Refresh Token เดิมเรียก API ไม่ได้
- [ ] Logout เครื่องหนึ่งไม่กระทบ Session ของอีกเครื่อง

## นอก Scope

- การปิด SSE และ WebSocket จริง (ทำใน F9–F11)

## Notes
