---
id: 051
title: สอน tailwind-merge ให้รู้จัก token อื่นที่เราเพิ่มเอง (radius, shadow)
feature: ui-polish
kind: fix
status: done
week: 5
estimate: 0.25d
risk: low
depends_on: [030]
branch: fix/client-tailwind-merge-theme-tokens
prd: ["7.2 Responsive"]
---

## เป้าหมาย

`cn("rounded-full", "rounded-card")` ตอนนี้เก็บไว้ทั้งสอง class (tailwind-merge ไม่รู้จัก `--radius-panel/card/frame` ใน `main.css`) ทำให้ class ที่ส่งมาทีหลังอาจไม่ชนะ แบบเดียวกับ `min-h-touch` ใน Task 030

## Scope

- [x] เพิ่ม `radius: ["panel", "card", "frame"]` (และ token อื่นที่ตรวจพบ) ใน `extendTailwindMerge` ที่ `src/lib/utils.ts`
- [x] Unit test ใน `src/lib/utils.test.ts`

## Acceptance Criteria

- [x] `cn("rounded-full", "rounded-card")` เหลือ `rounded-card`
- [x] `pnpm test:web`, `pnpm typecheck:web`, `pnpm lint:web` ผ่าน

## Notes

- พบระหว่างทำ 030 (พฤ. 18 ธ.ค. 2569) ตอนนี้ยังไม่พบจุดที่ใช้ `cn` ทับ radius ด้วย token เหล่านี้ จึงยังไม่กระทบหน้าจอ · `shadow-*` ของเรา merge ถูกอยู่แล้ว
- ทำ 051: เพิ่ม `radius: ["input","panel","card","frame"]` (รวม `--radius-input` ที่พบเพิ่ม) ใน `extendTailwindMerge` · token สี merge ถูกอยู่แล้ว · ไม่มี Story (`covers`/`touches` ไม่มี) · ไม่เปลี่ยนหน้าจอ
