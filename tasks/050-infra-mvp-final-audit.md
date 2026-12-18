---
id: 050
title: ตรวจรวมก่อนปิด MVP (Test ครบ BR/Edge Case, AC ทุกข้อ, จุดตรวจท้ายสัปดาห์)
feature: infrastructure
kind: chore
status: review
week: 6
estimate: 1d
risk: medium
depends_on:
  [
    020,
    021,
    022,
    023,
    029,
    030,
    031,
    032,
    035,
    049,
    039,
    040,
    041,
    042,
    043,
    044,
    045,
    046,
    047,
    052,
    053,
    054,
    055,
    056,
  ]
branch: chore/infra-mvp-final-audit
prd: [PRD-4, PRD-6.2, PRD-7, PRD-8, PRD-9]
---

## เป้าหมาย

ยืนยันว่า MVP เสร็จตาม [definition-of-done.md](../docs/how-we-work/definition-of-done.md) ด้วยหลักฐาน ไม่ใช่ความรู้สึก

## Scope

- [x] ตาราง Traceability ใน Notes: ทุก BR (Section 8) และ E1–E21 (Section 9) → ชื่อ Test ที่ครอบคลุม ช่องที่ไม่มี Test ให้เขียน Test เพิ่ม (ถ้าเป็นงานใหญ่ สร้าง Task ใหม่)
- [x] ทุก AC ใน Section 4 → Task ที่ทำ และสถานะบนบอร์ด ([progress-board.md](../docs/product/progress-board.md) ต้องเป็น done ทุก Story)
- [x] รันจุดตรวจท้ายสัปดาห์ 1–5 ซ้ำทั้งหมดบน `develop` (สมัคร→สร้าง Club→เพื่อนเข้าร่วม · รอบ/เป้า/Streak · ปิดเน็ตแล้วต่อใหม่ · Chat ส่งซ้ำหลังหลุด, หลายแท็บออนไลน์ · 4 ความกว้างจอ + ลดการเคลื่อนไหว) · ส่วนอัตโนมัติผ่านทั้งหมด ส่วนที่ต้องดูด้วยตาอยู่ใน Notes
- [x] ตรวจข้อบังคับใน CLAUDE.md: ไม่มี `time.Now()` ฝั่ง API, ไม่คำนวณ "วันนี้" จาก Client, ทุก Route มี `.Doc(...)`, ข้อความ UI ภาษาไทย, รูปแบบวันที่ตาม 7.3
- [x] รัน test, typecheck, lint, integration และ E2E ทั้งหมด แนบผลจริง
- [x] ปิด Open Questions ที่เหลือใน PRD Section 15 และอัปเดตลิสต์ "รอคุณยืนยัน" ที่ค้าง · Q4 ยังเปิด (รอ 048) และรวมลิสต์ไว้ใน Notes

## Acceptance Criteria

- [ ] ตาราง Traceability ไม่มีช่องว่าง · บอร์ดทุก Story เป็น done · จุดตรวจทุกสัปดาห์ผ่าน · ✅ Traceability ครบ ✅ บอร์ด 24/24 Story done ✅ จุดตรวจส่วนอัตโนมัติผ่าน · ⏳ รอคุณดูด้วยตา (Look D, โหมดลดการเคลื่อนไหว) ก่อนติ๊ก

## นอก Scope

- ฟีเจอร์ใหม่ หรือ Should/Could Have (Section 13) — สร้าง Task ใหม่แทน

## Notes

### สรุป (ศ. 18 ธ.ค. 2569)

- **ผลรวม:** Test อัตโนมัติครอบคลุมทุก BR และ E1–E21 · บอร์ดเป็น done ครบทั้ง 24 Story · ทุกชุดคำสั่งตรวจผ่าน (ดู "ผลรันจริง")
- **เจอและแก้ใน Task นี้ (3 เรื่อง):**
  1. 🔴 **Regression จาก 056:** แถว "🟢 … อยู่ในห้อง" ในหัว Chat ใช้ตัวอักษร 13px ทำให้ E2E `responsive.spec.ts` ที่ 360/390 px ล้ม 2 ข้อ (PRD 7.2 กำหนดให้ตัวหนังสือบนมือถือไม่เล็กกว่า 14px) แก้เป็น token `text-note` (13px ตั้งแต่ md ขึ้นไปตาม Mockup, 14px บนมือถือตาม PRD 7.2) · Test ที่ล้มก่อนแก้คือ E2E ตัวเดิม
  2. 🟡 **E2 ไม่มี Test ยืนยันว่ากลับมาที่หน้าต่างแล้วจะถาม "วันนี้" ใหม่:** มีแค่ค่าตั้ง `refetchOnWindowFocus: true` เพิ่ม Test `useServerToday › asks the server again when the window regains focus after midnight (E2)` (ลบค่าตั้งแล้ว Test ล้ม ใส่คืนแล้วผ่าน)
  3. ⚪ **E20 (ไม่ใช่ช่องว่าง):** `TestCheckInWithPhoto` (`checkin_photo_test.go`) ตรวจ `ttl=1m0s` อยู่แล้ว · การตรวจที่เพิ่มใน `TestPhotoURLOnlyForActiveMembers` เป็นการตรวจซ้ำเพิ่มเติมเท่านั้น
- **บัญชีของบอร์ด:** US-3.2 และ US-5.1 ทำครบแล้วแต่ไม่มี Task ใด `covers:` บอร์ดจึงค้าง in progress · ตรวจว่าส่วนที่ขาดทำแล้วจริง แล้วเพิ่ม `covers:` ให้ Task ที่ทำชิ้นสุดท้าย: **022** → US-3.2 (Activity ตอนแก้ Club: `club_activity_test.go` `ActivityClubUpdated`, `TestSettingANewGoalAddsAPendingItemUS32AC2`) และ **039** → US-5.1 (ปิด WebSocket เมื่อออก: `TestLeavingOrBeingRemovedClosesEverySocketOfTheMemberRTW9`, `TestLeavingOrRemovalSendsAccessRevokedThenClosesRTW9`; AC4 ป้าย "ออกจาก Club แล้ว" ใน Feed/Chat มี Test ใน `activity-feed.test.tsx`, `chat-panel.test.tsx`; AC6 `TestLeavingAddsAnItemInTheSameChangeUS51AC6`) · ติ๊กช่อง "ADR 0005 merged" ใน 039 ที่ค้างไว้ (ADR อยู่ใน develop แล้ว)
- **ไม่ต้องสร้าง Task ใหม่:** ไม่มีช่องว่างที่เป็นงานใหญ่

### ตาราง Traceability: Business Rule (Section 8) → Test

Go = `apps/api` (ชื่อฟังก์ชัน), Web = `apps/web` (ชื่อ `it`/`test`) · ตรวจโดยเปิดดูว่า Test ยืนยันพฤติกรรมนั้นจริง ไม่ใช่แค่ชื่อตรง

| Rule                                                | Test ที่ครอบคลุม                                                                                                                                                                                                                                                                  |
| --------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| BR-T1 วันตาม Timezone Server                         | `TestClubStartsOnTodayInServerTimezone`, `TestCalendarTodayIsTheBangkokDate`, `TestBackdateJoinDayIsTheBangkokDay`, `TestListMembersOwnerFirstWithJoinDayInBangkok`, `TestProgressReadsDBDatesAsCalendarDaysInAnyTimezone`, `TestPeriodDatesStayAtMidnightInTheirLocation`     |
| BR-T2 เวลา Server ไม่ใช่ Client                       | `TestTodayUsesInjectedClock`, `TestTodayReturnsServerDateAndMyCheckIn` · Web: `opens the sheet with the server's date and saves without a message`, `asks the server for today every time the sheet opens`, `getServerToday › reads today from the API envelope`               |
| BR-G1 3 ประเภทเป้า / ช่วง X                           | `TestDailyGoalIsAlwaysOncePerDay`, `TestClubCreateListAndGoalSelection`, `TestChangeGoalValidatesAndIsOwnerOnly`, `TestProgressCounting`                                                                                                                                       |
| BR-G2 รอบเริ่ม/จบตามเวลา Server (อา.–ส., 1–สิ้นเดือน)    | `TestPeriodStart`, `TestNextPeriodStart`, `TestChangeGoalUsesBangkokDateNearMidnight`                                                                                                                                                                                          |
| BR-G3 รอปิดรอบ / ตัดสินเมื่อหมดช่วงย้อนหลัง                 | `TestProgressClosingPeriodBRG3`, `TestProgressUnreachedClosingPeriodBreaksUntilBackdated`                                                                                                                                                                                      |
| BR-G4 ⚠️ เสี่ยง / ❌ ไม่ถึงเป้า                          | `TestProgressBadgeBRG4`, `TestProgressDailyGoalNotCheckedInIsAtRisk`, `TestClubTodayAtRiskAndFailedBadgesFollowTheEngine` · Web: `marks a club at risk with the days left, even after today's check-in`, `doesn't call a daily club at risk just because today isn't done yet` |
| BR-G5 รอบไม่เต็ม ตามสัดส่วน ปัดขึ้น ≥1 ≤วันที่เหลือ            | `TestProgressProratedTargetBRG5` (Thursday→2, 25 พ.ย.→2, never more than days left, at least one)                                                                                                                                                                              |
| BR-G6 เปลี่ยนเป้ามีผลรอบถัดไป ช่วงคั่นเป็นรอบไม่เต็ม           | `TestProgressMonthlyToWeeklyFirstWeekIsPartialBRG6`, `TestProgressGoalTypeChangeE16_2`, `TestChangeGoalStartsWithTheNextPeriodOfTheCurrentGoal`, `TestPendingGoalBecomesCurrentWhenItsDayComes`                                                                                |
| BR-S1 Streak นับรอบที่ถึงเป้า + รอบปัจจุบัน/รอปิดรอบที่ถึงแล้ว   | `TestProgressClosingPeriodBRG3`, `TestProgressStreakBRS2`, `TestProgressDailyStreak`, `TestProgressLongestStreakReachedOn`                                                                                                                                                     |
| BR-S2 รอบปัจจุบันที่ยังไม่ถึงไม่ทำให้ขาด                      | `TestProgressStreakBRS2`                                                                                                                                                                                                                                                       |
| BR-S3 / [C #41] รอบจบไม่ถึงเป้า → 0 ทันที ย้อนหลังแล้วต่อกลับ | `TestProgressMissedPeriodResetsStreakBRS3`, `TestProgressUnreachedClosingPeriodBreaksUntilBackdated` (ตัวอย่าง 1–8 ธ.ค. ทั้งหมด)                                                                                                                                                   |
| BR-S4 นับตั้งแต่เข้าร่วมครั้งล่าสุด                           | `TestProgressRejoinStartsOverBRS4`, `TestHistoryRejoinKeepsHistoryButRestartsStreakE13`, `TestRejoiningKeepsHistoryAndStartsOverE13`                                                                                                                                           |
| BR-S5 คำนวณจากประวัติ ย้อนหลัง/ยกเลิกถูกทันที               | `TestProgressUnreachedClosingPeriodBreaksUntilBackdated` ("yesterday backdated"), `TestCheckInBackdateEndToEnd`, `TestCancelTodayThenCheckInAgain`                                                                                                                             |
| BR-S6 เปลี่ยนประเภท Streak เริ่ม 0 / เปลี่ยนจำนวน นับต่อ    | `TestProgressTargetChangeSameTypeBRS6`, `TestProgressGoalTypeChangeE16_2`, `TestHistoryGoalTypeChangedMidMonth`                                                                                                                                                                |
| BR-C1 1 ครั้ง/คน/Club/วัน กดซ้ำได้ของเดิม รวมรูป           | `TestCheckInConcurrentDuplicatesMakeOneRowE1`, `TestCheckInAgainKeepsTheFirstPhoto`, `TestBackdateTwiceReturnsTheSameCheckIn`                                                                                                                                                  |
| BR-C2 ทุกวันตั้งแต่วันเข้าร่วม ทำเกินเป้าได้                   | `TestBackdateNotBeforeJoining`, `TestOverGoalAreTheCheckInsPastTheTarget`, `TestOverGoalDoesNotChangeTheStreak` · Web: `hides when yesterday is before the club started or I joined`                                                                                           |
| BR-C3 ย้อนหลังได้แค่เมื่อวานจนสิ้นวันนี้                       | `TestBackdateYesterday`, `TestBackdateTwoDaysAgoIsRejected`, `TestTodayTellsWhetherYesterdayCanBeBackdated`                                                                                                                                                                    |
| BR-C4 ยกเลิกได้วันนี้/เมื่อวาน ต้องยืนยัน                     | `TestCancelTodayThenCheckInAgain`, `TestCancelYesterdaysCheckInUntilTheEndOfToday` · Web: `asks before cancelling and says what will be deleted`, `offers ยกเลิก in the popup for my yesterday with a photo`                                                                    |
| BR-M1 1 Club = 1 Habit                              | ตามโครงสร้างข้อมูล (Club คือ Habit ไม่มีตาราง Habit แยก) `TestCreateClubMakesTheCreatorOwnerAndFirstMember`                                                                                                                                                                          |
| BR-M2 ไม่เกิน 30 คน                                   | `TestCannotJoinAFullClub`, `TestConcurrentJoinsNeverExceedTheMemberLimit`                                                                                                                                                                                                      |
| BR-M3 ไม่เกิน 20 Club ต่อคน                            | `TestCannotBeInMoreThanTwentyClubs`, `TestCannotJoinWhenAlreadyInTwentyClubs`                                                                                                                                                                                                  |
| BR-M4 Owner 1 คน ออกไม่ได้                            | `TestOwnerCannotLeaveBRM4`, `TestOwnerCannotRemoveThemself`, `TestCreateClubMakesTheCreatorOwnerAndFirstMember`                                                                                                                                                                |
| BR-M5 แก้เป้ามีผลรอบถัดไป                               | `TestChangeGoalStartsWithTheNextPeriodOfTheCurrentGoal`, `TestReplacePendingGoalKeepsHistoryAndOnlyOnePending`, `TestProgressIgnoresPendingGoal`                                                                                                                               |
| BR-M6 ออก/ถูกลบ เสียสิทธิ์ทันที ข้อมูลยังอยู่                   | `TestLeavingKeepsTheCheckInsBRM6`, `TestAfterLeavingEveryCheckInActionIsNotFoundUS51AC3E20`, `TestLeavingWhileTheCheckInWaitsForTheLockWritesNothingBRM6` (+ Edit/Cancel/Reaction), `TestOnlyActiveMembersCanReactAndTheirReactionsStayWhenTheyLeaveBRM6`                      |
| BR-R 1 Reaction/คน/Check-in, ตัวเองได้, ของเก่าได้      | `TestOneReactionPerMemberPerCheckInBRR`, `TestConcurrentReactionsLeaveOneRowBRR`, `TestTheSameEmojiAgainChangesNothingBRR`, `TestReactingToACheckInOfSomeoneWhoLeftUS81AC5BRM6`                                                                                                |
| BR-L Login ผิด 5/15 นาที                              | `TestLoginLocksAfterFiveFailuresForFifteenMinutes`, `TestLoginFailuresOutsideWindowDoNotLock`, `TestSuccessfulLoginResetsFailureCount`                                                                                                                                         |
| BR-L สร้าง Club 10/วัน                                | `TestClubLimitHoldsUnderConcurrentCreates`, `TestRateLimitConsumeOnSuccessWithClubCreates`, `TestRateLimitConsumeHoldsUnderParallelRequests`                                                                                                                                   |
| BR-L รูป Profile 10/ชม.                              | `TestSetAvatarAllowsTenUploadsPerHour`                                                                                                                                                                                                                                         |
| BR-L รูป Check-in 30/วันไทย (นับทุกครั้ง)                 | `TestUploadAllowsThirtyPerBangkokDay`                                                                                                                                                                                                                                          |
| BR-L Chat ไม่จำกัด [C #28]                            | ไม่มี limiter ใน `club_socket` (มีเฉพาะ Typing: `TestTypingIsLimitedToOnePer3SecondsPerPersonRTW12`) · E2E `chat.spec.ts` ส่งต่อเนื่องได้                                                                                                                                              |

### ตาราง Traceability: Edge Case (Section 9) → Test

| #     | Test ที่ครอบคลุม                                                                                                                                                                                                                                                                    |
| ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| E1    | `TestCheckInConcurrentDuplicatesMakeOneRowE1` · Web: `can't send twice while saving (double click)`, `closes the sheet when another tab already checked in today`                                                                                                                |
| E2    | `TestTodayReturnsServerDateAndMyCheckIn` · Web: `asks the server for today every time the sheet opens`, **ใหม่** `asks the server again when the window regains focus after midnight (E2)`, `checks my calendar again every minute so yesterday's ยกเลิก goes away after midnight` |
| E3    | `TestCheckInJustBeforeAndAfterMidnightAreDifferentDaysE3`, `TestBackdateJustAfterMidnightE3`                                                                                                                                                                                     |
| E4    | `TestConcurrentJoinsNeverExceedTheMemberLimit`, `TestCannotJoinAFullClub` (CLUB_FULL) · Web: `says the club is full and does not join`                                                                                                                                           |
| E5    | `TestLeavingOrBeingRemovedClosesEverySocketOfTheMemberRTW9`, `TestLeavingOrRemovalSendsAccessRevokedThenClosesRTW9`, `TestALeaverCannotSendE5`, `TestOutsidersAndLeaversCannotSendRTW2` · Web: `losing access fails what is still on its way (E5)` · E2E `club-socket.spec.ts`   |
| E6    | `TestDeletingTheClubEndsEveryStreamUS53AC3E6` · E2E `club-deleted.spec.ts`                                                                                                                                                                                                       |
| E7    | `club_socket_test.go` (E7) · Web: `keeps unsent messages across a trip to Login and shows them as failed (E7)`, `club-socket.test.ts`                                                                                                                                            |
| E8    | `TestReconnectingGetsTheTwentyMissedInOrderE8`, `TestResumeSendsTheMissedThenLiveOnesOnceE8` · E2E `chat.spec.ts`                                                                                                                                                                |
| E9    | `TestTheSameClientMsgIDTwiceStoresOneMessageE9`, `TestSendIsAckedOnceAndRetriesGetTheSameAckE9` · Web: `an error fails the message; ลองใหม่ sends it again with the same id (AC6, E9)`                                                                                            |
| E10   | `TestCancellingACheckInDeletesItsReactionsAndTheirItemsE10`, `TestCancellingTheCheckInWhileTheReactionWaitsWritesNothingE10` · E2E `reactions.spec.ts` (E10)                                                                                                                     |
| E11   | `TestHistoryPagesBackToTheFirstMessageAC8E11E13AC11`                                                                                                                                                                                                                             |
| E12   | `TestOnlyActiveMembersCanOpenTheStreamE12`, `TestStreamRefusesOutsidersBeforeAnythingIsWrittenE12`, `TestOnlyActiveMembersCanOpenTheSocketE12RTW1`, `TestSocketRefusesOutsidersBeforeTheUpgradeE12RTW1`, `TestActivityFeedOnlyForMembersE12`                                     |
| E13   | `TestRejoiningKeepsHistoryAndStartsOverE13`, `TestNewMemberSeesActivityFromBeforeTheyJoinedE13`, `TestHistoryPagesBackToTheFirstMessageAC8E11E13AC11`, `TestMemberHistoryAfterRejoinKeepsOldDaysE13` · E2E `activity-club-events.spec.ts`                                        |
| E14   | `TestJoinWaitingOnAResetFailsWithTheOldToken`, `TestJoinFailsWhenTheLinkIsResetDuringTheJoin`                                                                                                                                                                                    |
| E15   | `TestCheckInPhotoRejectsAFakeJPEG`, `TestUploadRejectsBadFiles`                                                                                                                                                                                                                  |
| E16   | `TestProgressProratedTargetBRG5` ("E16 club created Wednesday" → 2), `TestHistoryDaysBeforeTheClubAreNotMemberE16`                                                                                                                                                               |
| E16.1 | `TestProgressClosingPeriodBRG3`, `TestProgressUnreachedClosingPeriodBreaksUntilBackdated`                                                                                                                                                                                        |
| E16.2 | `TestProgressGoalTypeChangeE16_2`, `TestHistoryGoalTypeChangedMidMonth`                                                                                                                                                                                                          |
| E16.3 | `TestProgressProratedTargetBRG5` ("E16.3 February" → 4)                                                                                                                                                                                                                          |
| E17   | `TestTwoTabsOfTheSameUserBothGetEventsE17`, `TestEveryStreamOfTheClubGetsTheEventE17` · E2E `presence.spec.ts` (two tabs are one member)                                                                                                                                         |
| E18   | `TestCheckInPhotoMustBeMyOwnUnusedFile`, `TestUploadCleansUpWhenSavingToDatabaseFails`, `TestCheckInAgainKeepsTheFirstPhoto` (ลองใหม่ไม่สร้างซ้ำ) · Web: `says nothing was saved and retries the same photo`, `can check in without the photo instead`                               |
| E19   | `checkin_test.go` (E19: วันที่เริ่มกด, ติดป้ายย้อนหลัง) · Web: `says it was saved as backdated when it lands after midnight ([C #43])`                                                                                                                                                    |
| E20   | `TestAfterLeavingEveryCheckInActionIsNotFoundUS51AC3E20`, `TestPhotoURLOnlyForActiveMembers` (ตรวจอายุ 60 วินาทีซ้ำ; ตัวหลักคือ `TestCheckInWithPhoto`), `TestBucketIsPrivate`                                                                                                          |
| E21   | `TestDeleteClubQueuesThePhotosInTheSameStepE21`, `TestOwnerDeletesTheClubWithAllItsDataUS53E21`, `TestFailedPhotoDeleteStaysQueuedAndIsRetried`, `TestDeleteClubEndToEndUS53E21`, `TestWritesThatLoseTheRaceWithDeleteAreClubNotFound`                                           |

### AC ใน Section 4 → Task และสถานะบนบอร์ด

บอร์ด (`pnpm tasks:board`): **User Story 24 done / 0 in progress / 0 todo** · Feature 13 done / 1 in progress (Infrastructure: เหลือ 048 Deploy ที่ยังไม่อนุมัติ และ 050 นี้)

| Story              | Task                                     | บอร์ด |
| ------------------ | ---------------------------------------- | ---- |
| US-1.1 / 1.2 / 1.3 | 004, 005, 006, 019, 020                  | done |
| US-2.1             | 007                                      | done |
| US-3.1 / 3.2 / 3.3 | 008, 009, **022** (เพิ่ม covers), 015, 029 | done |
| US-4.1 / 4.2 / 4.3 | 010, 031                                 | done |
| US-5.1             | 021, 024, **039** (เพิ่ม covers), 049      | done |
| US-5.2 / 5.3 / 5.4 | 025, 026, 032, 049, 024                  | done |
| US-6.1 / 6.2 / 6.3 | 012, 013, 014, 016, 032, 035, 038        | done |
| US-7.1 / 7.2       | 011, 015, 016, 027, 034, 037             | done |
| US-8.1             | 023                                      | done |
| US-9.1             | 020, 021, 022                            | done |
| US-10.1            | 039, 040, 041                            | done |
| US-11.1            | 042, 056                                 | done |
| US-12.1            | 043                                      | done |

ช่อง AC ที่ยังไม่ติ๊กใน Task ที่ done (ตรวจทุกไฟล์): 001 (Storage → ทำแล้วใน 017 และ `TestBucketIsPrivate`), 013 AC1.7 และ 024 AC5 (ย้ายไป 015/016/021 และทำแล้ว: `TestClubLongestStreakIgnoresMembersWhoLeftAC5`, `opens the full photo from the thumbnail (US-6.1 AC1.7)`), 007 (ตั้งค่า AWS จริง → เป็นส่วนของ 048) และ 003/019/028/030 "หน้าตาตาม Look D — รอผู้ใช้ดูในเบราว์เซอร์" (ตรวจด้วยตาเท่านั้น ดูหัวข้อด้านล่าง)

### จุดตรวจท้ายสัปดาห์ 1–5

| #   | จุดตรวจ                                                     | ผลอัตโนมัติ                                                                                                                                                                                               | ต้องดูเอง                                                                                  |
| --- | ---------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------- |
| 1   | สมัคร → สร้าง Club → เพื่อนเข้าร่วมผ่านลิงก์                        | ✅ ทุก E2E สมัคร/สร้าง/เข้าร่วมผ่าน HTTP จริง (`e2e/helpers.ts` `joinClub`) + Unit ของหน้าเข้าร่วม (`invite.test.tsx`, `join-states.test.tsx`)                                                                   | กดผ่าน UI ทั้ง Flow ในเบราว์เซอร์ (ไม่มี E2E ที่คลิกหน้าสมัคร/เข้าร่วม ตามกติกาให้ E2E เฉพาะ Real-time)  |
| 2   | รอบ / เป้าตามสัดส่วน / เปลี่ยนเป้า / ย้อนหลังข้ามรอบ (E16–E16.2)    | ✅ `shared/utils` ผ่านทั้งหมด (ดูตาราง BR-G/BR-S)                                                                                                                                                          | –                                                                                        |
| 3   | ปิดเน็ตแล้วต่อใหม่ ได้เหตุการณ์ครบไม่ซ้ำ                             | ✅ E2E `after a dropped connection the feed catches up with no repeats or gaps` + `TestResumeUpToOneHundredMissedIsReplayedMoreIsResetUS91AC5`                                                         | ปิด Wi-Fi จริงบนมือถือ (E2E จำลองด้วยการตัด Connection)                                        |
| 4   | Chat ส่งซ้ำหลังหลุดไม่ซ้ำ · หลายแท็บยังออนไลน์                      | ✅ E2E `chat.spec.ts`, `presence.spec.ts` + `TestSendIsAckedOnceAndRetriesGetTheSameAckE9`                                                                                                             | –                                                                                        |
| 5   | 360 / 390 / 768 / 1280 px · ลดการเคลื่อนไหวแล้ว Animation หยุด | ✅ E2E `responsive.spec.ts` ทั้ง 4 ความกว้าง (หลังแก้ 13px) · ลดการเคลื่อนไหวมี Unit (`leaves out the motion when the OS asks for less (PRD 7.1)`, `only changes the values when the OS asks for less motion`) | เปิดโหมดลดการเคลื่อนไหวของ OS ในเบราว์เซอร์จริง (Unit จำลอง `matchMedia`) และดูหน้าตาเทียบ Look D |

### ตรวจข้อบังคับใน CLAUDE.md (grep)

| ข้อ                                      | ผล                                                                                                                                                                                                                                                                              |
| --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ไม่มี `time.Now()` ฝั่ง API                 | ✅ เหลือแค่ `shared/utils/clock.go` (ตัว `SystemClock`) และ `internal/engine/logger.go` (ของ banana วัดเวลา Request ไม่ใช่ "วันนี้" และห้ามแก้) และ `internal/engine/jwt.go:43` (ของ banana ใช้กับวันหมดอายุ Token เท่านั้น)                                                                      |
| ไม่คำนวณ "วันนี้" จาก Client                | ✅ `new Date()`/`Date.now()` ใน `apps/web/src` ใช้กับเวลาสัมพัทธ์ ("5 นาทีที่แล้ว", Last seen), ตัวจำกัด Typing และเวลาชั่วคราวของข้อความที่กำลังส่งเท่านั้น · "วันนี้" มาจาก `/api/today` (`useServerToday`) และ `/check-ins/today` · คำนวณวันใน `progress/utils/calendar.ts` ทำแบบ UTC บนวันที่จาก Server |
| ทุก Route มี `.Doc(...)`                  | ✅ ทุก `GET/POST/PUT/PATCH/DELETE` ใน `apps/api/routers` มี `.Doc` (นอกจากนี้ `TestRoutesRecordFullPath`)                                                                                                                                                                           |
| ตรวจสิทธิ์ฝั่ง Server ทุก Request / Real-time | ✅ ทุก Group ใต้ `/api/clubs`, `/api/files`, `/api/profile` ใส่ `requireAuth` · Stream/Socket ตรวจสมาชิกก่อน byte แรก/ก่อน Upgrade และทุก Heartbeat (E12, RT-W10) · Route สาธารณะมีแค่ register/login/refresh/logout, ดูตัวอย่าง Invite (optionalAuth), `/api/today`, `/health`             |
| UI ภาษาไทย                              | ✅ ไม่พบข้อความอังกฤษล้วนที่ผู้ใช้เห็น นอกจากคำที่ Mockup ใช้เอง ("Email", "Password", "Invite Link", "Check-in", "Chat", "Activity")                                                                                                                                                        |
| รูปแบบวันที่ 7.3                            | ✅ วันที่/เวลาทั้งหมดผ่าน `lib/thai-date.ts` (`Asia/Bangkok`) ไม่มี `toLocale*String` ของวันที่ที่อื่น (มีแค่ตัวเลข `1,000` ใน chat-composer)                                                                                                                                                     |
| Bucket Private + Presigned URL อายุสั้น    | ✅ `TestBucketIsPrivate` · รูป Check-in 60 วินาที (มี Test แล้ว) · รูป Profile 15 นาที                                                                                                                                                                                                 |
| Check-in พร้อมรูป ทั้งหมดหรือไม่เลย           | ✅ ADR 0004 อัปโหลดก่อนแล้วผูกตอนบันทึก (E18 ด้านบน)                                                                                                                                                                                                                                   |

### PRD Section 15

- Q1–Q3 ปิดแล้ว · A1–A10 ยืนยันแล้ว · **Q4 (Deploy ที่ไหน มี Domain หรือไม่) ยังเปิด** ไม่มีการตัดสินใจใน decision-history จึงไม่แก้ PRD รอ 048 (Deploy ยังไม่อนุมัติ)

### รอคุณยืนยัน (รวมจากทุก Task ที่ยังไม่มีใน decision-history)

ที่ปิดไปแล้วและไม่นับซ้ำ: 030 → [C #55], 035 → [C #53], 043 → [C #54] · 020 ข้อ 3 และ 021 ข้อ 8 ถูกแทนด้วยงาน 049 / 022 แล้ว · ส่วน [C #44]–[C #49] มีใน decision-history แล้วแต่ยัง ⏳ รอผู้ใช้ยืนยัน จึงอยู่ในลิสต์ด้านล่าง (ข้อ 1)

ทุกข้อด้านล่างทำตามตัวเลือกที่แนะนำไปแล้ว ถ้าโอเคจะย้ายเข้า decision-history และ PRD

1. **[C #44]–[C #49] ที่ยัง ⏳ ใน decision-history:** [C #44] Dialog/Toast ออกจาก Club (024) · [C #45] Landing (028): ใช้คำว่า "ฟรี" ตาม Mockup ซึ่งไม่มีใน PRD และคนที่ Login แล้วถูกพาไป `/home` · [C #46] การ์ดวันนี้ของ Club (015) · [C #47] ส่วนสมาชิกและ Dialog ลบสมาชิก (025) · [C #48] ปฏิทินประวัติ/Streak (016) · [C #49] ส่วนลบ Club (026)
2. **(020) Stream:** แถบ "📡 กำลังเชื่อมต่อใหม่… ข้อมูลอาจไม่ล่าสุด" ขึ้นตอนเปิดหน้าครั้งแรกด้วยถ้าต่อเกิน 2 วินาที · "✅ เชื่อมต่อแล้ว" แสดงเฉพาะหลังแถบหลุดเคยขึ้น · หลุดเกิน 10 นาทีโหลดใหม่ทั้งหน้าแบบเงียบ
3. **(021) Activity:** ตำแหน่งบน Desktop, แท็บมือถือ, หน้าตารายการ ("{ชื่อ} Check-in 📸 · 5 นาทีที่แล้ว"), ป้าย "↩️ ย้อนหลัง อ. 24 พ.ย. 2569", เกิน 24 ชม. แสดงแค่วันที่, โหลดเก่ากว่า (เลื่อน + ปุ่ม), ข้อความ Empty/Error (ข้อ 1–7 ใน 021)
4. **(022) Activity ของ Club:** ไอคอน 👋 🚪 🚫, รายการเป้าใหม่ไม่ระบุชื่อ Owner, รูปแบบ "อย่างน้อย 3 ครั้ง/สัปดาห์", Empty state เฉพาะ Feed ว่างจริง, ป้าย "ออกจาก Club แล้ว" ยกเว้นรายการออก/ถูกลบของเขาเอง, ตั้งเป้าซ้ำค่าเดิมที่รออยู่ไม่สร้างรายการ
5. **(023) Reaction:** ลำดับชิปคงที่ 🔥 👏 💪 ❤️ 🎉, เลือก Emoji เดิม = ยกเลิก, ข้อความ Item, Hover/แตะค้าง 450 ms, แสดง Reaction เฉพาะใน Feed และรูปเต็มจอจาก Feed, Toast "ทำรายการไม่สำเร็จ · ลองใหม่" (ข้อ 1–9 ใน 023)
6. **(039) WebSocket:** แถบเชื่อมต่อใหม่ของหน้าผูกกับ SSE อย่างเดียว · ถูกตัดตอน Heartbeat (ไม่รู้สาเหตุ) แสดง "ไม่พบ Club นี้"
7. **(040) Chat:** เวลาวันนี้ "07:03 น." วันก่อน "อ. 24 พ.ย. 2569 07:03 น." · "· ส่งแล้ว" · ส่งตอนไม่เชื่อมต่อขึ้น "⚠️ ส่งไม่สำเร็จ · ลองใหม่" ทันที · ปุ่ม "ดูข้อความก่อนหน้า" · Empty state · ข้อความยาวเกิน 1,000 / 16 KB · รูปโปรไฟล์ข้างข้อความคนอื่น (ข้อ 1–8 ใน 040)
8. **(041) Typing:** "✍️ มีคนกำลังพิมพ์…" เมื่อไม่รู้ชื่อ, "✍️ 2 คนกำลังพิมพ์…", ไม่มีแอนิเมชันจุด
9. **(042) Presence:** ข้อความ Last seen "ออนไลน์ล่าสุด …", ตำแหน่ง, นับตัวเอง, ไม่เคยเห็นไม่แสดงอะไร, ออฟไลน์หลังปิดแท็บสุดท้าย 10 วินาที
10. **(044) UI States:** Toast "เข้าร่วม Club แล้ว", หน้า 404, หน้า Invite โหลดไม่สำเร็จมีปุ่มลองใหม่, ข้อความ Home ว่างตาม Mockup, Activity/Chat ว่างตาม PRD 6.2
11. **(045) Responsive:** ⚠️ **ข้อยกเว้น 44×44 ของปฏิทินที่ 1280px (33×44px)** · ปุ่ม Check-in ตรึงเฉพาะยังไม่ Check-in และไม่แสดงในแท็บ Chat · เมนูบัญชีมือถือเป็น Bottom Sheet · ชิป Reaction 44px · ตัวหนังสือมือถือ ≥ 14px ทั้งหมด · ไอคอน 🔗 ⚙️ แยกแถวบนมือถือ
12. **(046) Motion Must:** Bump รายคนเฉพาะแถวของฉัน, แถบใช้ width transition, Activity เยื้อง 8px, 🎉 ทั้งหน้า Club และ Home
13. **(047) Motion Should:** Dialog/Sheet ปิดทันทีไม่มี Animation, จุดออนไลน์กะพริบ 2 ครั้ง 1.5 เท่า, ป้าย 🎉 ถึงเป้าเด้งทั้งชิป
14. **(049) ตัดสิทธิ์:** Dialog อยู่จนกด "ตกลง" (ไม่มีตัวจับเวลา), ข้อความเดียวกันทั้งออกเองในแท็บอื่นและถูกลบ, ออฟไลน์ตอนถูกตัดสิทธิ์แล้วกลับมาเห็น "ไม่พบ Club นี้"
15. **(056) คนในห้อง Chat:** แสดงชื่อ นับตัวเอง, เกิน 3 คน "… และอีก N คน", 0 คนซ่อนบรรทัด

**ดูด้วยตาในเบราว์เซอร์ที่ยังค้าง:** หน้าตาตาม Look D ของ 003, 019, 028, 030 (ปุ่มสูงขึ้นทั้งแอป), 046/047 (Animation และโหมดลดการเคลื่อนไหว)

### ผลรันจริง (ศ. 18 ธ.ค. 2569, worktree `thc-wt-050`, DB `thc_lane_050`, หลังแก้ทั้งหมด)

| คำสั่ง                                            | ผล                                                                                                                                |
| ----------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| `pnpm test:api`                                 | ✅ exit 0 · 10 package ok, 0 FAIL                                                                                                 |
| `pnpm test:api:integration`                     | ✅ exit 0 · 11 package ok (รวม handler/repository/storage กับ Postgres + MinIO จริง), 0 FAIL · 462 Test ระดับบนผ่าน                   |
| `pnpm lint:api`                                 | ✅ exit 0 (go vet + gofmt)                                                                                                        |
| `cd apps/api && go vet -tags integration ./...` | ✅ exit 0                                                                                                                         |
| `pnpm test:web`                                 | ✅ 65 ไฟล์, 524 Test ผ่าน                                                                                                           |
| `pnpm typecheck:web`                            | ✅ exit 0                                                                                                                         |
| `pnpm lint:web`                                 | ✅ exit 0                                                                                                                         |
| `pnpm test:e2e:web`                             | ❌ รอบแรก 24 ผ่าน / 2 ล้ม (`responsive.spec.ts` club page ที่ 360 และ 390 px: "บอส E2E อยู่ในห้อง" 13px) → ✅ หลังแก้ **26 ผ่าน** (1.0 นาที) |
| `pnpm tasks:board:check`                        | ✅ exit 0                                                                                                                         |

### หลังรีวิวอิสระ (ศ. 18 ธ.ค. 2569)

- แก้ตามรีวิว: [C #44]–[C #49] ยัง ⏳ ย้ายเข้าลิสต์รอยืนยัน (รวม [C #45] Landing) · หัว Chat ใช้ `text-note` (13px Desktop / 14px มือถือ) และตัดคำถามข้อ 14px ทุกความกว้างออก · E20 เป็นการตรวจซ้ำ ไม่ใช่ช่องว่าง · อ้าง Test ปิด Socket RTW9 · เพิ่ม `jwt.go` ในแถว `time.Now()`
- รันซ้ำ: `pnpm test:web` 524 ผ่าน · `lint:web` / `typecheck:web` / `tasks:board:check` exit 0 · `go test ./internal/usecase` ok · E2E `responsive.spec.ts` 16 ผ่าน (รวม 360/390 px)
