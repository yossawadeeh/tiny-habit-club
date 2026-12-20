import { execFileSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";

/** Reads the nearest .env up the tree (like the API does); real env vars win. */
function dbSettings(): Record<string, string> {
  const file = findUp(".env");
  const fromFile: Record<string, string | undefined> = {};
  if (file) {
    for (const line of readFileSync(file, "utf8").split("\n")) {
      const m = /^\s*(DB_[A-Z_]+)\s*=\s*(.*?)\s*$/.exec(line);
      const key = m?.[1];
      const value = m?.[2];
      if (key && value !== undefined) fromFile[key] = value.replace(/^["']|["']$/g, "");
    }
  }
  const env: Record<string, string | undefined> = process.env;
  const pick = (key: string, fallback: string) => env[key] ?? fromFile[key] ?? fallback;
  return {
    PGHOST: pick("DB_HOST", "localhost"),
    PGPORT: pick("DB_PORT", "5433"),
    PGUSER: pick("DB_USER", "thc"),
    PGPASSWORD: pick("DB_PASSWORD", ""),
    PGDATABASE: pick("DB_NAME", "tiny_habit_club"),
    PGSSLMODE: pick("DB_SSLMODE", "disable"),
  };
}

function findUp(name: string): string | null {
  let dir = process.cwd();
  for (;;) {
    const candidate = join(dir, name);
    if (existsSync(candidate)) return candidate;
    const parent = dirname(dir);
    if (parent === dir) return null;
    dir = parent;
  }
}

/**
 * Test-only: the E2E accounts are fixed, so their daily limits (BR-L, e.g.
 * 10 clubs a day) would run out on repeated runs. Clears only their
 * rate_limit_events rows in the DB the API uses; production limits are untouched.
 */
export function clearE2ERateLimits(): void {
  execFileSync(
    "psql",
    [
      "-v",
      "ON_ERROR_STOP=1",
      "-qc",
      "DELETE FROM rate_limit_events WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'e2e-%@tiny-habit.test')",
    ],
    { env: { ...process.env, ...dbSettings() }, stdio: "pipe" },
  );
}

/**
 * Test-only: makes a club 3 days older (its start date, its first goal and
 * every member's join), so yesterday is inside the club and can be backdated
 * (US-6.2 AC2, BR-C2). A club created by the E2E starts today, where there is
 * no yesterday to backdate. `publicId` is the club's id as the API shows it.
 */
export function ageClubByDays(publicId: string, days = 3): void {
  if (!/^[0-9A-Za-z]+$/.test(publicId) || !Number.isInteger(days)) {
    throw new Error("unexpected club id");
  }
  const where = `club_id = (SELECT id FROM clubs WHERE public_id = '${publicId}')`;
  execFileSync(
    "psql",
    [
      "-v",
      "ON_ERROR_STOP=1",
      "-qc",
      `UPDATE clubs SET start_date = start_date - ${String(days)} WHERE public_id = '${publicId}';
       UPDATE club_goals SET effective_from = effective_from - ${String(days)} WHERE ${where};
       UPDATE club_members SET joined_at = joined_at - interval '${String(days)} days' WHERE ${where};`,
    ],
    { env: { ...process.env, ...dbSettings() }, stdio: "pipe" },
  );
}
