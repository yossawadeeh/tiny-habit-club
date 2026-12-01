---
id: 007
title: "Profile: Display Name และรูป (ต่อ Storage ครั้งแรก)"
status: todo
week: 1
estimate: 1d
risk: medium
depends_on: [001, 006]
branch: feat/profile-name-avatar
prd: [US-2.1, BR-L, ADR-0001]
---

## เป้าหมาย

ผู้ใช้แก้ชื่อและอัปโหลดรูปโปรไฟล์ได้ และได้ `third-party/storage` ที่ F6 Check-in จะใช้ต่อ

## Scope

- [ ] `third-party/storage` (interface + implem) ด้วย `aws-sdk-go-v2`: Upload, Delete และ Presign GET
- [ ] ตรวจชนิดไฟล์จากเนื้อหาจริง ลบ EXIF และย่อเป็นสี่เหลี่ยมจัตุรัสไม่เกิน 256×256 px
- [ ] API แก้ชื่อ, อัปโหลด, เปลี่ยน และลบรูป (ลบ Object เดิมทิ้ง)
- [ ] Rate Limit อัปโหลดรูป Profile 10 ครั้งต่อชั่วโมงต่อคน (BR-L)
- [ ] หน้าโปรไฟล์ และ Avatar ใช้รูปจริงเมื่อมี
- [ ] สมัคร AWS แล้วตั้งค่าตาม ADR 0001 (Budget Alert, IAM User, Bucket แบบ Private, Lifecycle Rule) และรัน Smoke Test กับ S3 จริง 1 รอบ

## Acceptance Criteria

- [ ] US-2.1 AC1–AC7 (AC8 ได้มาเองเพราะชื่อและรูปอ่านจาก User ตอนแสดงผล)
- [ ] URL ของรูปเป็น Presigned อายุสั้น และเปิดตรงจาก Bucket ไม่ได้

## Test ที่ต้องมี

- [ ] Unit: ไฟล์ `.jpg` ที่เนื้อในไม่ใช่รูปถูกปฏิเสธ, ขนาด 2 MB ผ่าน แต่เกินจากนั้นไม่ผ่าน, ชื่อที่มีช่องว่างหัวท้ายถูกตัด และชื่อที่เป็น Emoji นับความยาวถูก
- [ ] Unit (Mock Storage): เปลี่ยนรูปแล้ว Object เดิมถูกลบ
- [ ] Integration กับ MinIO: Upload, Presign และ Delete ทำงานจริง

## นอก Scope

- รูป Check-in (F6)

## Notes

- เป็น Third-party ตามที่หัวหน้ากำหนด ให้เก็บหลักฐาน Smoke Test กับ S3 จริงไว้ที่นี่
