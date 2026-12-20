import { expect, type APIRequestContext } from "@playwright/test";

/**
 * Adds Workout (3 a week) and Dance (4 a week) unless they're there: a new database has no habits,
 * and the specs share one server.
 */
export async function ensureHabits(request: APIRequestContext) {
  const res = await request.get("/api/habits");
  expect(res.ok()).toBe(true);
  const { habits } = (await res.json()) as { habits: { key: string }[] };
  for (const [name, target] of [
    ["Workout", 3],
    ["Dance", 4],
  ] as const) {
    if (habits.some((h) => h.key === name.toLowerCase())) continue;
    const r = await request.post("/api/habits", {
      data: { name, target, usual_days: [] },
    });
    expect(r.ok(), `add ${name}: ${r.status()}`).toBe(true);
  }
}
