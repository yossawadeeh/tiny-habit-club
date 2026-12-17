#!/usr/bin/env node
// สร้าง docs/product/progress-board.md (บอร์ด Feature → User Story → Task) จาก PRD และ frontmatter ของ Task
//   node scripts/tasks-board.mjs          เขียนไฟล์
//   node scripts/tasks-board.mjs --check  ไม่เขียน ออกด้วย code 1 ถ้าไฟล์ไม่ตรงกับที่ควรเป็น
// ไม่มี dependency และไม่ใส่เวลาในผลลัพธ์ เพื่อให้ git diff มีแต่ของที่เปลี่ยนจริง

import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

/** ชื่อ Feature ใน field `feature:` ของ Task จับคู่กับ F1–F12 ใน PRD */
export const FEATURES = [
  { slug: "auth", fid: "F1" },
  { slug: "profile", fid: "F2" },
  { slug: "club", fid: "F3" },
  { slug: "invite-link", fid: "F4" },
  { slug: "membership", fid: "F5" },
  { slug: "check-in", fid: "F6" },
  { slug: "progress", fid: "F7" },
  { slug: "reaction", fid: "F8" },
  { slug: "live-activity", fid: "F9" },
  { slug: "group-chat", fid: "F10" },
  { slug: "online-presence", fid: "F11" },
  { slug: "admin-password-reset", fid: "F12" },
  {
    slug: "ui-polish",
    fid: null,
    name: "UI Polish (UI States, Responsive, Motion, Landing)",
  },
  { slug: "infrastructure", fid: null, name: "Infrastructure" },
];
export const KINDS = ["story", "fix", "chore", "perf"];
export const STATUSES = ["todo", "in-progress", "review", "done", "blocked"];

const ICON = { done: "✅", "in progress": "🟡", todo: "⬜" };

/** "[a, "b, c"]" → ["a", "b, c"] */
export function parseList(raw) {
  if (!raw) return [];
  const inner = raw.trim().replace(/^\[/, "").replace(/\]$/, "");
  const items = [];
  let cur = "";
  let quoted = false;
  for (const ch of inner) {
    if (ch === '"') quoted = !quoted;
    else if (ch === "," && !quoted) {
      items.push(cur);
      cur = "";
    } else cur += ch;
  }
  items.push(cur);
  return items.map((s) => s.trim()).filter(Boolean);
}

/**
 * อ่านเฉพาะ key ระดับบนสุด ถ้า value ว่าง (Prettier ตัด list ยาวลงบรรทัดถัดไป)
 * ให้ต่อบรรทัดที่เยื้องเข้าไปเป็น value เดียวกัน
 */
export function parseFrontmatter(text) {
  const m = text.match(/^---\n([\s\S]*?)\n---/);
  const out = {};
  if (!m) return out;
  const lines = m[1].split("\n");
  for (let i = 0; i < lines.length; i++) {
    const kv = lines[i].match(/^([a-z_]+):\s*(.*)$/);
    if (!kv) continue;
    let value = kv[2];
    if (value === "") {
      const parts = [];
      while (i + 1 < lines.length && /^\s+\S/.test(lines[i + 1]))
        parts.push(lines[++i].trim());
      value = parts.join(" ");
    }
    if (value === "") continue;
    out[kv[1]] = value.replace(/\s+#.*$/, "").trim();
  }
  return out;
}

export function parseTask(file, text) {
  const fm = parseFrontmatter(text);
  return {
    id: fm.id,
    file,
    title: (fm.title ?? "").replace(/^"(.*)"$/, "$1"),
    feature: fm.feature,
    kind: fm.kind,
    status: fm.status,
    covers: parseList(fm.covers),
    touches: parseList(fm.touches).map((item) => {
      const m = item.match(/^(US-\d+\.\d+)\s*(.*)$/);
      return m ? { id: m[1], note: m[2] } : { id: item, note: "" };
    }),
  };
}

/** Story ทั้งหมดใน PRD Section 4 พร้อม Feature ที่อยู่ */
export function parseStories(prd) {
  const start = prd.indexOf("## 4. User Stories");
  const end = prd.indexOf("## 5.", start);
  const section =
    start === -1 ? "" : prd.slice(start, end === -1 ? undefined : end);
  const features = [];
  const stories = [];
  let current = null;
  for (const line of section.split("\n")) {
    const f = line.match(/^### (F\d+) — (.+)$/);
    if (f) {
      current = { fid: f[1], name: f[2].trim() };
      features.push(current);
      continue;
    }
    const s = line.match(/^\*\*(US-\d+\.\d+):\*\*\s*(.+)$/);
    if (s && current)
      stories.push({ id: s[1], title: s[2].trim(), fid: current.fid });
  }
  return { features, stories };
}

/**
 * done        = มี Task ที่ done ระบุไว้ใน covers และไม่มี Task อื่นที่ระบุ covers แต่ยังไม่ done
 *               (มี requirement ใหม่ → สร้าง Task ที่ covers Story นั้น Story จะกลับเป็น in progress จนกว่าจะเสร็จ)
 * in progress = ยังไม่ done และมี Task ที่ done แตะไว้ (touches) หรือ Task ที่ review / in-progress เกี่ยวข้อง
 * todo        = นอกนั้น (Task ที่ยัง todo แสดงในรายการแต่ไม่ทำให้ Story เริ่ม)
 */
export function storyStatus(storyId, tasks) {
  const related = [];
  for (const t of tasks) {
    const covers = t.covers.includes(storyId);
    const touch = t.touches.find((x) => x.id === storyId);
    if (covers || touch)
      related.push({ task: t, covers, note: touch?.note ?? "" });
  }
  const tasksOut = related
    .map((r) => r.task)
    .sort((a, b) => a.id.localeCompare(b.id));
  const finished = related.some((r) => r.covers && r.task.status === "done");
  const reopened = related.some((r) => r.covers && r.task.status !== "done");
  if (finished && !reopened)
    return { status: "done", tasks: tasksOut, notes: [] };
  const started = related.some(
    (r) =>
      r.task.status === "done" ||
      r.task.status === "review" ||
      r.task.status === "in-progress",
  );
  const notes = related
    .filter((r) => r.task.status === "done" && r.note)
    .map((r) => r.note);
  return {
    status: started ? "in progress" : "todo",
    tasks: tasksOut,
    notes: started ? notes : [],
  };
}

export function featureStatus(statuses) {
  if (statuses.length === 0 || statuses.every((s) => s === "todo"))
    return "todo";
  if (statuses.every((s) => s === "done")) return "done";
  return "in progress";
}

const taskStatus = (t) =>
  t.status === "done"
    ? "done"
    : t.status === "todo" || t.status === "blocked"
      ? "todo"
      : "in progress";

export function buildBoard(prd, tasks) {
  const { features: prdFeatures, stories } = parseStories(prd);
  const errors = [];
  const slugs = new Set(FEATURES.map((f) => f.slug));
  const storyIds = new Set(stories.map((s) => s.id));
  for (const t of tasks) {
    if (!slugs.has(t.feature))
      errors.push(`Task ${t.id}: feature "${t.feature}" ไม่อยู่ใน FEATURES`);
    if (!KINDS.includes(t.kind))
      errors.push(`Task ${t.id}: kind "${t.kind}" ต้องเป็น ${KINDS.join(" | ")}`);
    if (!STATUSES.includes(t.status))
      errors.push(`Task ${t.id}: status "${t.status}" ไม่ถูกต้อง`);
    for (const id of [...t.covers, ...t.touches.map((x) => x.id)])
      if (!storyIds.has(id))
        errors.push(`Task ${t.id}: ไม่มี ${id} ใน PRD Section 4`);
  }
  if (errors.length) throw new Error(errors.join("\n"));

  const out = FEATURES.map((cfg) => {
    const prdFeature = prdFeatures.find((f) => f.fid === cfg.fid);
    const name = prdFeature?.name ?? cfg.name ?? cfg.slug;
    const own = stories.filter((s) => s.fid === cfg.fid);
    const featureTasks = tasks.filter((t) => t.feature === cfg.slug);
    const storyRows = own.map((s) => ({ ...s, ...storyStatus(s.id, tasks) }));
    const listed = new Set(storyRows.flatMap((r) => r.tasks.map((t) => t.id)));
    const others = featureTasks.filter((t) => !listed.has(t.id));
    const statuses = own.length
      ? storyRows.map((r) => r.status)
      : featureTasks.map(taskStatus);
    return { cfg, name, storyRows, others, status: featureStatus(statuses) };
  });
  return { features: out, tasks };
}

const count = (items, key, value) =>
  items.filter((i) => key(i) === value).length;

const taskLink = (t, base = "") =>
  `[${t.id}](${base}${t.file})${t.status === "done" ? "" : ` ${t.status}`}`;

export function renderBoard({ features, tasks }, { taskBase = "" } = {}) {
  const allStories = features.flatMap((f) => f.storyRows);
  const row = (label, items, key) =>
    `| ${label} | ${["done", "in progress", "todo"].map((s) => count(items, key, s)).join(" | ")} |`;
  const L = [
    "# บอร์ดความคืบหน้า",
    "",
    "> สร้างอัตโนมัติจาก PRD และ frontmatter ของ Task ด้วย `pnpm tasks:board` **ห้ามแก้ด้วยมือ** ให้แก้ `covers:` / `touches:` ใน Task แล้วสร้างใหม่",
    "",
    "| | done | in progress | todo |",
    "|---|---|---|---|",
    row("Feature", features, (f) => f.status),
    row("User Story", allStories, (s) => s.status),
    row("Task", tasks, taskStatus),
    "",
    "วิธีนับ: Story เป็น **done** เมื่อมี Task ที่ done ระบุไว้ใน `covers:` และไม่มี Task อื่นที่ระบุ `covers:` ค้างอยู่ (requirement ใหม่ → สร้าง Task ที่ `covers:` Story นั้น Story จะกลับเป็น in progress) · เป็น **in progress** เมื่อมี Task ที่ทำไปบางส่วน (`touches:`) หรือ Task ที่อยู่ในสถานะ review / in-progress · นอกนั้นเป็น **todo**",
    "",
  ];
  for (const f of features) {
    const head = f.cfg.fid ? `${f.cfg.fid} · ${f.name}` : f.name;
    L.push(`## ${head} — ${ICON[f.status]} ${f.status}`, "");
    for (const s of f.storyRows) {
      const tasksText = s.tasks.length
        ? s.tasks.map((t) => taskLink(t, taskBase)).join(", ")
        : "ยังไม่มี Task";
      const notes = s.notes.length ? ` · ⚠️ ${s.notes.join(" · ")}` : "";
      L.push(
        `- ${ICON[s.status]} **${s.id}** ${s.title} — ${s.status} · ${tasksText}${notes}`,
      );
    }
    for (const t of f.others) {
      L.push(
        `- ${ICON[taskStatus(t)]} [${t.id}](${taskBase}${t.file}) ${t.title} — ${t.status}`,
      );
    }
    if (!f.storyRows.length && !f.others.length) L.push("- ยังไม่มี Task");
    L.push("");
  }
  return L.join("\n");
}

/** บอร์ดอยู่ที่ docs/product/ จึงต้องชี้กลับไปที่ tasks/ */
export const BOARD_PATH = "docs/product/progress-board.md";
export const TASK_BASE = "../../tasks/";

export function loadAndBuild(root) {
  const prd = readFileSync(join(root, "docs/product/requirements.md"), "utf8");
  const dir = join(root, "tasks");
  const tasks = readdirSync(dir)
    .filter((f) => /^\d{3}-.*\.md$/.test(f))
    .sort()
    .map((f) => parseTask(f, readFileSync(join(dir, f), "utf8")));
  return renderBoard(buildBoard(prd, tasks), { taskBase: TASK_BASE });
}

const isMain =
  process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1];
if (isMain) {
  const root = join(dirname(fileURLToPath(import.meta.url)), "..");
  const target = join(root, BOARD_PATH);
  try {
    const md = loadAndBuild(root);
    if (process.argv.includes("--check")) {
      let current = "";
      try {
        current = readFileSync(target, "utf8");
      } catch {}
      if (current !== md) {
        console.error(
          `${BOARD_PATH} ไม่ตรงกับ Task และ PRD ปัจจุบัน ให้รัน: pnpm tasks:board`,
        );
        process.exit(1);
      }
      console.log(`${BOARD_PATH} ตรงกับปัจจุบัน`);
    } else {
      writeFileSync(target, md);
      console.log(`เขียน ${BOARD_PATH} แล้ว`);
    }
  } catch (e) {
    console.error(e.message);
    process.exit(1);
  }
}
