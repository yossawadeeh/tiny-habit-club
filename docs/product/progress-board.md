# บอร์ดความคืบหน้า

> สร้างอัตโนมัติจาก PRD และ frontmatter ของ Task ด้วย `pnpm tasks:board` **ห้ามแก้ด้วยมือ** ให้แก้ `covers:` / `touches:` ใน Task แล้วสร้างใหม่

| | done | in progress | todo |
|---|---|---|---|
| Feature | 12 | 2 | 0 |
| User Story | 24 | 0 | 0 |
| Task | 70 | 1 | 1 |

วิธีนับ: Story เป็น **done** เมื่อมี Task ที่ done ระบุไว้ใน `covers:` และไม่มี Task อื่นที่ระบุ `covers:` ค้างอยู่ (requirement ใหม่ → สร้าง Task ที่ `covers:` Story นั้น Story จะกลับเป็น in progress) · เป็น **in progress** เมื่อมี Task ที่ทำไปบางส่วน (`touches:`) หรือ Task ที่อยู่ในสถานะ review / in-progress · นอกนั้นเป็น **todo**

## F1 · Authentication — ✅ done

- ✅ **US-1.1** ในฐานะผู้ใช้ใหม่ ฉันต้องการสมัครด้วย Email และ Password เพื่อเริ่มใช้งาน — done · [004](../../tasks/004-auth-signup-login.md), [019](../../tasks/019-client-password-visibility-toggle.md)
- ✅ **US-1.2** ในฐานะผู้ใช้ ฉันต้องการ Login และ Logout — done · [004](../../tasks/004-auth-signup-login.md), [005](../../tasks/005-auth-session-logout.md), [019](../../tasks/019-client-password-visibility-toggle.md), [020](../../tasks/020-activity-sse-stream.md)
- ✅ **US-1.3** ในฐานะผู้ใช้ ฉันต้องการเปลี่ยน Password ขณะที่ Login อยู่ — done · [006](../../tasks/006-auth-change-password-account-menu.md), [019](../../tasks/019-client-password-visibility-toggle.md)

## F2 · Profile — ✅ done

- ✅ **US-2.1** ในฐานะผู้ใช้ ฉันต้องการตั้ง Display Name และรูป Profile ให้เพื่อนจำฉันได้ — done · [007](../../tasks/007-profile-name-avatar.md), [071](../../tasks/071-upload-limit-10mb.md)

## F3 · Club (= Habit) — ✅ done

- ✅ **US-3.1** ในฐานะผู้ใช้ ฉันต้องการสร้าง Club สำหรับ Habit ที่อยากทำ — done · [008](../../tasks/008-club-create-home.md), [073](../../tasks/073-create-club-preview-real-card.md) review
- ✅ **US-3.2** ในฐานะ Owner ฉันต้องการแก้ไขข้อมูล Club — done · [009](../../tasks/009-club-edit-pending-goal.md), [022](../../tasks/022-activity-club-events.md)
- ✅ **US-3.3** ในฐานะผู้ใช้ ฉันต้องการเห็นรายการ Club ทั้งหมดของฉันพร้อมสถานะวันนี้ (หน้า Home) — done · [008](../../tasks/008-club-create-home.md), [015](../../tasks/015-club-today-and-home-progress.md), [029](../../tasks/029-perf-batch-home-club-summaries.md)

## F4 · Invite Link — ✅ done

- ✅ **US-4.1** ในฐานะสมาชิก ฉันต้องการคัดลอก Invite Link ไปส่งให้เพื่อน — done · [010](../../tasks/010-invite-link-join.md)
- ✅ **US-4.2** ในฐานะ Owner ฉันต้องการรีเซ็ตลิงก์เมื่อลิงก์หลุดไปที่อื่น — done · [010](../../tasks/010-invite-link-join.md), [031](../../tasks/031-invite-join-reset-race.md)
- ✅ **US-4.3** ในฐานะคนที่ได้รับลิงก์ ฉันต้องการกดลิงก์แล้วเข้า Club ได้ทันที — done · [010](../../tasks/010-invite-link-join.md), [031](../../tasks/031-invite-join-reset-race.md), [062](../../tasks/062-join-by-link-menu.md)

## F5 · Membership Management — ✅ done

- ✅ **US-5.1** ในฐานะสมาชิก ฉันต้องการออกจาก Club — done · [021](../../tasks/021-activity-feed.md), [024](../../tasks/024-membership-leave.md), [039](../../tasks/039-group-chat-ws-connection.md), [049](../../tasks/049-activity-revoke-access.md)
- ✅ **US-5.2** ในฐานะ Owner ฉันต้องการลบสมาชิกออกจาก Club — done · [025](../../tasks/025-membership-remove-member.md), [031](../../tasks/031-invite-join-reset-race.md), [049](../../tasks/049-activity-revoke-access.md)
- ✅ **US-5.3** ในฐานะ Owner ฉันต้องการลบ Club — done · [026](../../tasks/026-club-delete.md), [032](../../tasks/032-storage-orphan-cleanup.md), [049](../../tasks/049-activity-revoke-access.md)
- ✅ **US-5.4** ในฐานะผู้ใช้ที่เคยออกจาก Club ฉันต้องการกลับเข้า Club เดิมได้ — done · [024](../../tasks/024-membership-leave.md)

## F6 · Check-in — ✅ done

- ✅ **US-6.1** ในฐานะสมาชิก ฉันต้องการกด Check-in เมื่อทำ Habit วันนี้เสร็จ — done · [012](../../tasks/012-checkin-today.md), [013](../../tasks/013-checkin-photo.md), [035](../../tasks/035-check-in-over-goal-badge.md), [038](../../tasks/038-check-in-card-layout.md), [066](../../tasks/066-checkin-today-in-calendar.md), [071](../../tasks/071-upload-limit-10mb.md)
- ✅ **US-6.2** ในฐานะสมาชิก ฉันต้องการ Check-in ย้อนหลังเมื่อลืมกด — done · [014](../../tasks/014-checkin-backdate.md), [038](../../tasks/038-check-in-card-layout.md), [063](../../tasks/063-check-in-backdate-in-calendar.md)
- ✅ **US-6.3** ในฐานะสมาชิก ฉันต้องการยกเลิก Check-in ที่กดผิด — done · [012](../../tasks/012-checkin-today.md), [014](../../tasks/014-checkin-backdate.md), [016](../../tasks/016-progress-history-calendar.md), [032](../../tasks/032-storage-orphan-cleanup.md), [038](../../tasks/038-check-in-card-layout.md)
- ✅ [052](../../tasks/052-checkin-recheck-membership-in-lock.md) Check-in ตรวจสมาชิกซ้ำใต้ล็อก Club (ไม่ให้ Check-in ลงหลังออกจาก Club) — done

## F7 · Progress Tracking — ✅ done

- ✅ **US-7.1** ในฐานะสมาชิก ฉันต้องการเห็นว่าวันนี้ใครทำแล้วบ้าง — done · [011](../../tasks/011-progress-period-engine.md), [015](../../tasks/015-club-today-and-home-progress.md), [057](../../tasks/057-club-page-desktop-layout.md), [065](../../tasks/065-club-chat-popup-layout-d.md), [072](../../tasks/072-club-row1-height-340.md)
- ✅ **US-7.2** ในฐานะสมาชิก ฉันต้องการเห็น Streak และประวัติของตัวเองและเพื่อน — done · [011](../../tasks/011-progress-period-engine.md), [016](../../tasks/016-progress-history-calendar.md), [027](../../tasks/027-fix-review-findings-011-013.md), [034](../../tasks/034-progress-calendar-day-checkin.md), [037](../../tasks/037-progress-calendar-day-popup.md), [063](../../tasks/063-check-in-backdate-in-calendar.md), [066](../../tasks/066-checkin-today-in-calendar.md)

## F8 · Reaction — ✅ done

- ✅ **US-8.1** ในฐานะสมาชิก ฉันต้องการส่ง Reaction ให้การ Check-in ของเพื่อนเพื่อให้กำลังใจ — done · [023](../../tasks/023-reaction-checkin.md)

## F9 · Live Activity (SSE) — ✅ done

- ✅ **US-9.1** ในฐานะสมาชิก ฉันต้องการเห็นกิจกรรมล่าสุดของ Club แบบ Real-time — done · [020](../../tasks/020-activity-sse-stream.md), [021](../../tasks/021-activity-feed.md), [022](../../tasks/022-activity-club-events.md)
- ✅ [049](../../tasks/049-activity-revoke-access.md) ตัดสิทธิ์ทันทีเมื่อออก/ถูกลบ/Club ถูกลบ (MembershipRevoked, ClubDeleted) และ E2E ของ E6 — done
- ✅ [053](../../tasks/053-club-stream-resync-cancel-inflight.md) หน้า Club ยกเลิกการโหลดที่ค้างก่อนโหลดใหม่เมื่อ Stream resync (ไม่พลาดการเปลี่ยนแปลงตอนเปิดหน้า) — done
- ✅ [054](../../tasks/054-realtime-followups.md) งานตามหลังรีวิว Real-time (club-stream refreshed ค้าง, test หน้า Club ไม่เสถียร, E2E ชนเพดานสร้าง Club) — done

## F10 · Group Chat (WebSocket) — ✅ done

- ✅ **US-10.1** ในฐานะสมาชิก ฉันต้องการส่งข้อความหาเพื่อนใน Club — done · [039](../../tasks/039-group-chat-ws-connection.md), [040](../../tasks/040-group-chat-messages.md), [041](../../tasks/041-group-chat-typing.md), [065](../../tasks/065-club-chat-popup-layout-d.md), [072](../../tasks/072-club-row1-height-340.md)

## F11 · Online Presence (WebSocket) — ✅ done

- ✅ **US-11.1** ในฐานะสมาชิก ฉันต้องการเห็นว่าใครออนไลน์อยู่ตอนนี้ เพื่อชวนคุยได้ทันที — done · [042](../../tasks/042-online-presence.md), [056](../../tasks/056-chat-room-presence-header.md), [065](../../tasks/065-club-chat-popup-layout-d.md), [072](../../tasks/072-club-row1-height-340.md)

## F12 · Admin Password Reset — ✅ done

- ✅ **US-12.1** ในฐานะผู้ดูแลระบบ ฉันต้องการรีเซ็ตรหัสผ่านให้ผู้ใช้ที่ลืม — done · [043](../../tasks/043-admin-password-reset.md)

## UI Polish (UI States, Responsive, Motion, Landing) — 🟡 in progress

- ✅ [028](../../tasks/028-client-landing-page.md) หน้า Landing สาธารณะที่ `/` — done
- ✅ [030](../../tasks/030-client-button-size-tailwind-merge.md) ขนาดปุ่ม md/lg ไม่มีผล เพราะ tailwind-merge ไม่รู้จัก spacing `touch` — done
- ✅ [044](../../tasks/044-ui-polish-ui-states.md) UI States ครบทุกหน้า (Skeleton, Empty, Toast, Error) ตาม PRD 6.2 — done
- ✅ [045](../../tasks/045-ui-polish-responsive.md) Responsive ที่ 360 / 390 / 768 / 1280 px ทุกหน้า ตาม PRD 7.2 — done
- ✅ [046](../../tasks/046-ui-polish-motion-must.md) Animation M1–M3 (Check-in สำเร็จ, Activity ใหม่, สถานะวันนี้) และโหมดลดการเคลื่อนไหว — done
- ✅ [047](../../tasks/047-ui-polish-motion-should.md) Animation M4–M7 (ถึงเป้า, Reaction, Chat/Presence, เมนู/Dialog/Toast) — done
- ✅ [051](../../tasks/051-ui-polish-tailwind-merge-theme-tokens.md) สอน tailwind-merge ให้รู้จัก token อื่นที่เราเพิ่มเอง (radius, shadow) — done
- ✅ [055](../../tasks/055-ui-dialog-focus-trap.md) Dialog/Bottom Sheet ติด Focus trap + inert พื้นหลัง และ Toast ไม่ถูกบัง — done
- ✅ [057](../../tasks/057-club-page-desktop-layout.md) หน้า Club บน Desktop จัดแบบ Layout B (การ์ดเป็นคู่ + Chat เป็นแถบขวา) และตัดชิปเป้าในการ์ดวันนี้ — done
- ✅ [059](../../tasks/059-home-single-club-width.md) หน้า Home: การ์ด Club ใบเดียวไม่ยืดเต็มความกว้าง — done
- ✅ [060](../../tasks/060-landing-animation.md) Animation หน้า Landing (ดอกไม้หมุน, การ์ดลอย, เลื่อนขึ้นตอนเลื่อนถึง, ปุ่มเต้น) — done
- ✅ [061](../../tasks/061-account-forms-full-width.md) หน้าโปรไฟล์และเปลี่ยนรหัสผ่าน: ฟอร์มยืดเต็มความกว้าง — done
- ✅ [064](../../tasks/064-auth-home-animation.md) Animation หน้า Login, สมัครสมาชิก และ Home (ดอกไม้หมุน, สติกเกอร์ลอย, เข้าฉาก, การ์ด Club เลื่อนขึ้นทีละใบ) — done
- ✅ [067](../../tasks/067-sidebar-sticky.md) เมนูซ้ายค้างอยู่ในหน้าจอตอนเลื่อนหน้า — done
- ✅ [068](../../tasks/068-logout-dialog-portal.md) กล่องยืนยันออกจากระบบถูกเมนูซ้ายและเนื้อหาหน้าทับ — done
- ✅ [069](../../tasks/069-app-shell-fixed.md) กรอบแอปตรึงติดหน้าต่าง เลื่อนเฉพาะเนื้อหา — done
- ✅ [070](../../tasks/070-club-emoji-bob.md) Emoji ของ Club ในการ์ด "วันนี้ของ Club" ขยับขึ้นลงเบา ๆ — done
- ✅ [072](../../tasks/072-club-row1-height-340.md) หน้า Club Desktop แถว 1 (วันนี้ | Streak | เป้า) เตี้ยลงเป็น 340px — done
- 🟡 [073](../../tasks/073-create-club-preview-real-card.md) ตัวอย่างการ์ดในหน้าสร้าง Club ใช้การ์ด Club จริงของหน้า Home — review

## Infrastructure — 🟡 in progress

- ✅ [001](../../tasks/001-infra-docker-compose.md) Docker Compose สำหรับ Postgres และ MinIO — done
- ✅ [002](../../tasks/002-infra-scaffold-api.md) Scaffold Go API ตาม backend-module — done
- ✅ [003](../../tasks/003-client-app-shell.md) App Shell ฝั่ง Web และ Design Token ของ Look D — done
- ✅ [017](../../tasks/017-infra-minio-storage.md) MinIO (build จาก source) สำหรับ Dev และ Integration test แทน gofakes3 — done
- ✅ [018](../../tasks/018-client-web-env-base-url.md) VITE_API_BASE_URL ค่าว่างต้องใช้ /api (env และโค้ด) — done
- ✅ [032](../../tasks/032-storage-orphan-cleanup.md) ลบรูปใน Storage ให้ไม่ตกค้าง (Outbox ของการลบ + Job เก็บกวาด Object ที่ไม่มีแถว files) — done
- ✅ [033](../../tasks/033-docs-repo-restructure.md) จัดโครงสร้างเอกสารใหม่ ตั้งชื่อให้อ่านรู้เรื่อง และเปลี่ยน issues เป็น tasks — done
- ✅ [036](../../tasks/036-tasks-progress-board.md) บอร์ดความคืบหน้า Feature → User Story → Task สร้างอัตโนมัติ — done
- ⬜ [048](../../tasks/048-infra-deploy.md) Deploy Production (Domain, HTTPS, Proxy รองรับ SSE และ WebSocket) — todo
- ✅ [050](../../tasks/050-infra-mvp-final-audit.md) ตรวจรวมก่อนปิด MVP (Test ครบ BR/Edge Case, AC ทุกข้อ, จุดตรวจท้ายสัปดาห์) — done
