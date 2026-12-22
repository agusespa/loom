/** The shapes GET /api/week answers with; see internal/store/week.go. */

/** A plan is an intention: it counts neither way. Missed is worked out from the targets. */
export type Status = 'planned' | 'done';
/** How a day shows: a plan whose day passed without it being done is lapsed, and reads as not done. */
export type Mark = Status | 'lapsed';

export interface Day {
	date: string;
	status: Status | null;
	/** Who set the status: you in the app, an automation, or Loom planning a usual day. */
	source: 'app' | 'n8n' | 'loom' | null;
}

export type Weekday = 'mon' | 'tue' | 'wed' | 'thu' | 'fri' | 'sat' | 'sun';
export const WEEKDAYS: Weekday[] = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'];

/** A habit as GET /api/habits lists it. */
export interface Habit {
	/** Made from the name when it was added; automations use it. Never changes. */
	key: string;
	name: string;
	position: number;
	/** Days a week it should be done, 1-7 (7 is every day): the one in force today. */
	target: number;
	/** Planned automatically each week. */
	usual_days: Weekday[];
	/** The first day it counts from. */
	since: string;
	archived: boolean;
	/** Days ever done, so a delete can say what it loses. */
	done_days: number;
}

/** What the app sends to add or change a habit. */
export type HabitInput = Pick<Habit, 'name' | 'target' | 'usual_days' | 'archived'>;

/** One habit's week. Its target is the one chosen for that week. */
export interface HabitWeek extends Habit {
	days: Day[];
}

/** The week toward the habits' targets; open is what they still need. */
export interface Summary {
	done: number;
	missed: number;
	open: number;
	adherence: number | null;
}

export type Priority = 'high' | 'mid' | 'low';

export interface Goal {
	id: string;
	name: string;
	type: string | null;
	priority: Priority | null;
	progress: number | null;
	due: string | null;
	url: string;
}

export interface Streak {
	habit: string;
	name: string;
	count: number;
	unit: StreakUnit;
}

/** Days in a row for daily habits; weeks in a row that met the target for the rest. */
export type StreakUnit = 'days' | 'weeks';

export interface HabitInsight {
	key: string;
	name: string;
	target: number;
	streak: number;
	unit: StreakUnit;
	adherence: number | null;
	prev_adherence: number | null;
}

/** Adherence here is counted week by week toward the habits' targets. */
export interface Insights {
	as_of: string;
	streak: Streak | null;
	/** Adherence of the last 8 weeks, oldest first (the last is this week); null = nothing to count. */
	trend: (number | null)[];
	/** Over the last 8 weeks up to as_of, and the 8 weeks before. */
	adherence: number | null;
	prev_adherence: number | null;
	habits: HabitInsight[];
}

export interface Week {
	start: string;
	end: string;
	today: string;
	habits: HabitWeek[];
	summary: Summary;
	prev_adherence: number | null;
	goals: { short_term: Goal[]; perennial: Goal[] };
	insights: Insights;
	updated_at: number | null;
}

/** Why a request didn't go through: no connection, or the Cloudflare Access session expired. */
type Failure = { kind: 'offline' } | { kind: 'expired' };

/**
 * fetch for the API. redirect is manual: an expired Access session answers with a redirect to
 * the login page, which fetch can't follow cross-origin.
 */
async function request(url: string, init?: RequestInit): Promise<Response | Failure> {
	let res: Response;
	try {
		res = await fetch(url, { ...init, redirect: 'manual', credentials: 'same-origin' });
	} catch {
		return { kind: 'offline' };
	}
	// A 403 from Loom itself is a refused cross-origin write, not an expired session.
	const accessRefused = res.status === 403 && !init?.method;
	if (res.type === 'opaqueredirect' || res.status === 401 || accessRefused) return { kind: 'expired' };
	return res;
}

export type WeekResult = { kind: 'ok'; week: Week } | Failure | { kind: 'error'; status: number };

/** Load a week (its Monday, or null for the current one). */
export async function fetchWeek(start: string | null): Promise<WeekResult> {
	const res = await request('/api/week' + (start ? `?start=${start}` : ''));
	if (!(res instanceof Response)) return res;
	if (!res.ok) return { kind: 'error', status: res.status };
	return { kind: 'ok', week: await res.json() };
}

export type SaveResult = { kind: 'ok' } | Failure | { kind: 'error'; message: string };

/** Send a write; the answer's body, if any, is dropped. */
async function send(method: string, url: string, body?: unknown): Promise<SaveResult> {
	const res = await request(url, {
		method,
		headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
		body: body === undefined ? undefined : JSON.stringify(body)
	});
	if (!(res instanceof Response)) return res;
	if (!res.ok) {
		const body = await res.json().catch(() => null);
		return { kind: 'error', message: body?.error ?? `Couldn't save: Loom answered ${res.status}.` };
	}
	return { kind: 'ok' };
}

/** Set one habit's status for one day; null clears it. */
export function putDay(habit: string, date: string, status: Status | null): Promise<SaveResult> {
	return send('PUT', `/api/days/${date}/${habit}`, { status });
}

export type HabitsResult = { kind: 'ok'; habits: Habit[] } | Failure | { kind: 'error'; status: number };

/** Every habit, archived ones included, in dashboard order. */
export async function fetchHabits(): Promise<HabitsResult> {
	const res = await request('/api/habits');
	if (!(res instanceof Response)) return res;
	if (!res.ok) return { kind: 'error', status: res.status };
	return { kind: 'ok', habits: (await res.json()).habits };
}

export function createHabit(habit: HabitInput): Promise<SaveResult> {
	return send('POST', '/api/habits', habit);
}

/** A new target applies from this week on; past weeks keep theirs. */
export function updateHabit(key: string, habit: HabitInput): Promise<SaveResult> {
	return send('PUT', `/api/habits/${key}`, habit);
}

/** Removes the habit and every day logged for it. */
export function deleteHabit(key: string): Promise<SaveResult> {
	return send('DELETE', `/api/habits/${key}`);
}

/** keys names every habit, archived ones too, in the new order. */
export function reorderHabits(keys: string[]): Promise<SaveResult> {
	return send('PUT', '/api/habit-order', { keys });
}
