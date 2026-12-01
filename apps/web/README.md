# deeploy-lab Frontend Starter (Vite SPA)

React + Vite + TypeScript starter ที่ตั้งค่าตามมาตรฐานทีมครบแล้ว:
โครง feature-folder, pnpm (enforced), husky + commitlint (format ทีม) +
lint-staged, ESLint floor (type-aware strict, jsx-a11y strict, no default
exports, service-layer import seam), Tailwind v4 + cn + cva, TanStack Query (+ axios fetcher), react-hook-form + zod, vitest

## เริ่มใช้งาน

```bash
# ปกติมาจาก: task templates:frontend-vite -- <ชื่อโปรเจ็ค>
cd <ชื่อโปรเจ็ค>
git init -b main
pnpm install          # ตัว preinstall guard บังคับ pnpm — npm/yarn จะ fail
git add -A && git commit -m "chore : client :: scaffold from frontend-starter"
pnpm test             # ต้องผ่านทั้งหมดตั้งแต่แกะกล่อง
pnpm outdated         # เช็ค drift จากวันที่ template ถูก refresh — อัปเดตเป็น commit แยก
pnpm dev
```

ข้อควรรู้: commit แรกนี้เป็นชุด bootstrap ที่อนุญาตให้ลง `main` ตรงได้ครั้งเดียว
(ตาม git-conventions) หลังจากนั้นทุกงานแตก branch `<type>/<module>-<task>` + MR

## แก้ให้เป็นของโปรเจ็คคุณ

1. `package.json` → เปลี่ยน `name`
2. `index.html` → เปลี่ยน `<title>`
3. `src/features/products/` และ `src/features/cart/` เป็น **feature ตัวอย่าง**
   สำหรับดู pattern (isolation, page-level wiring, zod form, feature store) —
   ลบทิ้งแล้วสร้าง feature จริงของคุณตาม skill `frontend-module`
4. `src/style/main.css` → ปรับ design tokens ตามแบรนด์

## โครงสร้าง (ตาม skill `frontend-module`)

```
src/
├── pages/          # route-level composition — ที่เดียวที่สอง feature เจอกัน
├── features/{x}/   # api/ components/ hooks/ types/ utils/ store/ + index.ts (barrel)
│                   # ห้าม import ข้าม feature; ภายนอกเข้าผ่าน barrel เท่านั้น (lint บังคับ)
├── service/        # axios singleton (`api`) + interceptors — ทางเดียวที่ออก network
│                   #   auth = httpOnly cookie จาก backend (withCredentials) + single-flight
│                   #   refresh/retry มีให้แล้ว — เติมจุด SEAM: ใน service/api.ts
├── components/     # shared UI (cva)
├── lib/            # shared plain utilities (cn, formatter)
├── types/          # shared types
└── style/main.css  # Tailwind entry เดียว
```

ติดตั้ง skills ชุด FE ในโปรเจ็คนี้ด้วย (`task skills:frontend-module ...` ตาม
README ของ agent-skills) เพื่อให้ Claude/agent ทำงานต่อจากโครงนี้ตามมาตรฐานเดียวกัน
