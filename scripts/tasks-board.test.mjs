import assert from "node:assert/strict";
import { test } from "node:test";
import {
  buildBoard,
  featureStatus,
  parseFrontmatter,
  parseList,
  parseStories,
  parseTask,
  renderBoard,
  storyStatus,
} from "./tasks-board.mjs";

const task = (id, status, extra = {}) => ({
  id,
  file: `${id}-x.md`,
  title: `งาน ${id}`,
  feature: "auth",
  kind: "story",
  status,
  covers: [],
  touches: [],
  ...extra,
});

test("parseList: อ่าน inline list ที่มี quote และ comma ในข้อความ", () => {
  assert.deepEqual(parseList('[US-1.1, "US-5.1 ขาด AC3, รอ F9"]'), [
    "US-1.1",
    "US-5.1 ขาด AC3, รอ F9",
  ]);
  assert.deepEqual(parseList("[]"), []);
  assert.deepEqual(parseList(undefined), []);
});

test("parseFrontmatter: อ่าน key ระดับบนสุด ข้าม list หลายบรรทัด", () => {
  const fm = parseFrontmatter(
    "---\nid: 012\ntitle: Check-in วันนี้\nstatus: done # note\nprd:\n  [\n    BR-G1,\n  ]\ncovers: [US-6.1]\n---\n\n# body\nstatus: todo\n",
  );
  assert.equal(fm.id, "012");
  assert.equal(fm.title, "Check-in วันนี้");
  assert.equal(fm.status, "done");
  assert.equal(fm.covers, "[US-6.1]");
});

test("parseFrontmatter: list ที่ Prettier ตัดลงบรรทัดถัดไปยังอ่านได้", () => {
  const fm = parseFrontmatter(
    '---\nid: 024\ntouches:\n  ["US-5.1 ขาด AC3 ส่วน Real-time (รอ F9/F10)"]\nstatus: done\n---\n',
  );
  assert.equal(fm.touches, '["US-5.1 ขาด AC3 ส่วน Real-time (รอ F9/F10)"]');
  assert.equal(fm.status, "done");
  const t = parseTask(
    "024-a.md",
    '---\nid: 024\ntitle: A\nfeature: membership\nkind: story\ntouches:\n  ["US-5.1 ขาด AC3 (รอ F9)"]\nstatus: done\n---\n',
  );
  assert.deepEqual(t.touches, [{ id: "US-5.1", note: "ขาด AC3 (รอ F9)" }]);
});

test("parseTask: แยก covers และ touches พร้อมหมายเหตุ", () => {
  const t = parseTask(
    "012-a.md",
    '---\nid: 012\ntitle: A\nfeature: check-in\nkind: story\nstatus: done\ncovers: [US-6.3]\ntouches: ["US-6.1 ขาดป้าย (AC3)"]\n---\n',
  );
  assert.deepEqual(t.covers, ["US-6.3"]);
  assert.deepEqual(t.touches, [{ id: "US-6.1", note: "ขาดป้าย (AC3)" }]);
});

test("parseStories: จัด Story เข้า Feature ตามหัวข้อใน PRD", () => {
  const prd = [
    "## 4. User Stories",
    "### F1 — Authentication",
    "**US-1.1:** ในฐานะผู้ใช้ใหม่ ฉันต้องการสมัคร",
    "- AC1 ...",
    "### F2 — Profile",
    "**US-2.1:** ในฐานะผู้ใช้ ฉันต้องการตั้งชื่อ",
    "## 5. User Journey",
    "**US-9.9:** ไม่ใช่ Story ของ Section 4",
  ].join("\n");
  const { features, stories } = parseStories(prd);
  assert.deepEqual(
    features.map((f) => [f.fid, f.name]),
    [
      ["F1", "Authentication"],
      ["F2", "Profile"],
    ],
  );
  assert.deepEqual(
    stories.map((s) => [s.id, s.fid]),
    [
      ["US-1.1", "F1"],
      ["US-2.1", "F2"],
    ],
  );
  assert.equal(stories[0].title, "ในฐานะผู้ใช้ใหม่ ฉันต้องการสมัคร");
});

test("storyStatus: done เมื่อมี Task ที่ done ระบุ covers", () => {
  const s = storyStatus("US-1.1", [
    task("004", "done", { covers: ["US-1.1"] }),
  ]);
  assert.equal(s.status, "done");
});

test("storyStatus: Task ที่ done แค่ touches ทำให้เป็น in progress พร้อมหมายเหตุ", () => {
  const s = storyStatus("US-5.1", [
    task("024", "done", { touches: [{ id: "US-5.1", note: "ขาด AC3" }] }),
  ]);
  assert.equal(s.status, "in progress");
  assert.deepEqual(s.notes, ["ขาด AC3"]);
});

test("storyStatus: Task ที่ review หรือ in-progress และ covers ทำให้เป็น in progress", () => {
  for (const status of ["review", "in-progress"]) {
    const s = storyStatus("US-1.1", [
      task("004", status, { covers: ["US-1.1"] }),
    ]);
    assert.equal(s.status, "in progress", status);
  }
});

test("storyStatus: Task ที่ยัง todo ไม่ทำให้ Story เริ่ม แต่ยังแสดงในรายการ", () => {
  const s = storyStatus("US-3.3", [
    task("029", "todo", { touches: [{ id: "US-3.3", note: "" }] }),
  ]);
  assert.equal(s.status, "todo");
  assert.deepEqual(
    s.tasks.map((t) => t.id),
    ["029"],
  );
});

test("storyStatus: Story ที่ครบแล้วไม่โชว์หมายเหตุของ touches", () => {
  const s = storyStatus("US-6.1", [
    task("013", "done", { touches: [{ id: "US-6.1", note: "ขาดป้าย" }] }),
    task("035", "done", { covers: ["US-6.1"] }),
  ]);
  assert.equal(s.status, "done");
  assert.deepEqual(s.notes, []);
});

test("storyStatus: Task ใหม่ที่ยังไม่ done ระบุ covers ทำให้ Story ที่เคย done กลับเป็น in progress", () => {
  const done = task("016", "done", { covers: ["US-7.2"] });
  const reopened = storyStatus("US-7.2", [
    done,
    task("040", "todo", { covers: ["US-7.2"] }),
  ]);
  assert.equal(reopened.status, "in progress");
  const finished = storyStatus("US-7.2", [
    done,
    task("040", "done", { covers: ["US-7.2"] }),
  ]);
  assert.equal(finished.status, "done");
});

test("featureStatus: สรุปจากสถานะของรายการข้างใน", () => {
  assert.equal(featureStatus(["done", "done"]), "done");
  assert.equal(featureStatus(["todo", "todo"]), "todo");
  assert.equal(featureStatus(["done", "todo"]), "in progress");
  assert.equal(featureStatus(["in progress"]), "in progress");
  assert.equal(featureStatus([]), "todo");
});

const prd = [
  "## 4. User Stories",
  "### F1 — Authentication",
  "**US-1.1:** ในฐานะผู้ใช้ใหม่ ฉันต้องการสมัคร",
  "**US-1.2:** ในฐานะผู้ใช้ ฉันต้องการ Login",
  "### F9 — Live Activity (SSE)",
  "**US-9.1:** ในฐานะสมาชิก ฉันต้องการเห็นกิจกรรม",
  "## 5. User Journey",
].join("\n");

test("buildBoard: รายงาน error เมื่อ covers ชี้ไป Story ที่ไม่มีใน PRD", () => {
  const tasks = [task("004", "done", { covers: ["US-1.9"] })];
  assert.throws(() => buildBoard(prd, tasks), /US-1\.9/);
});

test("buildBoard: รายงาน error เมื่อ feature ของ Task ไม่รู้จัก", () => {
  const tasks = [task("004", "done", { feature: "nope" })];
  assert.throws(() => buildBoard(prd, tasks), /nope/);
});

test("renderBoard: แสดง Feature, Story, สถานะ และลิงก์ Task", () => {
  const tasks = [
    task("004", "done", {
      covers: ["US-1.1"],
      touches: [{ id: "US-1.2", note: "ขาด logout" }],
    }),
    task("029", "todo", { feature: "infrastructure" }),
  ];
  const md = renderBoard(buildBoard(prd, tasks));
  assert.match(md, /## F1 · Authentication — 🟡 in progress/);
  assert.match(
    md,
    /- ✅ \*\*US-1\.1\*\* ในฐานะผู้ใช้ใหม่ ฉันต้องการสมัคร — done · \[004\]\(004-x\.md\)/,
  );
  assert.match(md, /- 🟡 \*\*US-1\.2\*\* .* — in progress .*ขาด logout/);
  assert.match(md, /## F9 · Live Activity \(SSE\) — ⬜ todo/);
  assert.match(md, /- ⬜ \*\*US-9\.1\*\* .* — todo · ยังไม่มี Task/);
  assert.match(md, /## Infrastructure — ⬜ todo/);
  assert.match(md, /- ⬜ \[029\]\(029-x\.md\) งาน 029 — todo/);
});

test("renderBoard: ผลลัพธ์เหมือนเดิมทุกครั้ง (ไม่มีเวลาปนอยู่)", () => {
  const tasks = [task("004", "done", { covers: ["US-1.1"] })];
  assert.equal(
    renderBoard(buildBoard(prd, tasks)),
    renderBoard(buildBoard(prd, tasks)),
  );
});

test("renderBoard: ใส่ prefix ให้ลิงก์ Task เมื่อบอร์ดอยู่คนละโฟลเดอร์", () => {
  const tasks = [
    task("004", "done", { covers: ["US-1.1"] }),
    task("029", "todo", { feature: "infrastructure" }),
  ];
  const md = renderBoard(buildBoard(prd, tasks), { taskBase: "../../tasks/" });
  assert.match(md, /\[004\]\(\.\.\/\.\.\/tasks\/004-x\.md\)/);
  assert.match(md, /\[029\]\(\.\.\/\.\.\/tasks\/029-x\.md\)/);
});
