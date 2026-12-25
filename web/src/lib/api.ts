/** The shapes the API answers with. The week's are in internal/store/week.go. */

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

/** A short-term goal may have a due date; a perennial one is ongoing. */
export type Horizon = 'short_term' | 'perennial';
export type Outcome = 'achieved' | 'partly' | 'missed';

/** How a goal went in one year. */
export interface YearResult {
	year: number;
	outcome: Outcome;
}

/** The progress a goal had from a day on. */
export interface ProgressEntry {
	date: string;
	progress: number;
}

/** A goal as GET /api/goals lists it; see internal/store/goals.go. */
export interface Goal {
	id: number;
	horizon: Horizon;
	name: string;
	priority: Priority | null;
	/** Short-term goals only. */
	due: string | null;
	/** The year it's being worked on for: the first one without a result. */
	year: number;
	/** null while it's open. */
	closed_on: string | null;
	/** Oldest first. A closed goal has at least one. */
	results: YearResult[];
	/** 0-1, the latest in history; null when it isn't tracked. */
	progress: number | null;
	/** Oldest first. */
	history: ProgressEntry[];
}

/** What the app sends to add or change a goal. A null progress leaves it as it is. */
export type GoalInput = Pick<Goal, 'horizon' | 'name' | 'priority' | 'due' | 'progress' | 'results'> & {
	closed: boolean;
};

export interface Goals {
	goals: Goal[];
	today: string;
	/** The year being planned: from 15 December on, the next one. Open goals for an earlier one are up for review. */
	year: number;
}

/** How much focus a sphere got, by your own judgement. */
export type Focus = 'too_little' | 'right' | 'too_much';

/** How a sphere was going in one month. */
export interface CheckIn {
	/** The day it was last set. */
	date: string;
	/** 1-10 */
	score: number;
	focus: Focus;
	/** What would improve it most; may be empty. */
	improve: string;
}

/** How much of an activity was done. */
export type Amount = 'none' | 'little' | 'regular';

/** Something you do for a sphere. */
export interface Activity {
	id: number;
	name: string;
	/** The key of the habit that tracks it; null when each check-in asks how much was done. */
	habit: string | null;
	/** How many of the last 30 days its habit was done; null without one. */
	days: number | null;
	/** Oldest first, one a month at most. */
	answers: { date: string; amount: Amount }[];
}

export type ActivityInput = Pick<Activity, 'name' | 'habit'>;

/** One statement of the life you want in a sphere. */
export interface Vision {
	id: number;
	text: string;
}

/** A part of life, rated once a month. The list is fixed; see internal/store/spheres.go. */
export interface Sphere {
	key: string;
	name: string;
	/** What it covers. */
	about: string;
	/** The life you want there, one statement each, in the order they were added. */
	visions: Vision[];
	/** Oldest first, one a month at most. */
	check_ins: CheckIn[];
	/** In the order they were added. */
	activities: Activity[];
}

export interface Spheres {
	spheres: Sphere[];
	today: string;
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
	insights: Insights;
	updated_at: number | null;
}

/** One habit's year; see internal/store/history.go. */
export interface HabitHistory {
	key: string;
	name: string;
	archived: boolean;
	since: string;
	/** null for an archived habit. */
	adherence: number | null;
	/** Days done, oldest first. */
	days: string[];
}

/** A year of whole weeks: a week belongs to the year its Thursday is in. */
export interface History {
	year: number;
	/** The Monday of its first week. */
	start: string;
	/** 52 or 53. */
	weeks: number;
	/** The first day any habit counts from, in any year. */
	since: string | null;
	adherence: number | null;
	/** Adherence week by week, up to the current one; null = nothing to count. */
	trend: (number | null)[];
	habits: HabitHistory[];
	today: string;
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

export type HistoryResult = { kind: 'ok'; history: History } | Failure | { kind: 'error'; status: number };

/** Load a year of habit days (null for the current one). */
export async function fetchHistory(year: number | null): Promise<HistoryResult> {
	const res = await request('/api/history' + (year ? `?year=${year}` : ''));
	if (!(res instanceof Response)) return res;
	if (!res.ok) return { kind: 'error', status: res.status };
	return { kind: 'ok', history: await res.json() };
}

export type SaveResult = { kind: 'ok' } | Failure | { kind: 'error'; message: string };

/** What to tell the user when a load or a save didn't go through. */
export function failureText(
	res: Failure | { kind: 'error'; message: string } | { kind: 'error'; status: number }
): string {
	if (res.kind === 'expired') return 'Sign in again to save.';
	if (res.kind === 'offline') return "Couldn't reach Loom.";
	return 'message' in res ? res.message : `Loom answered ${res.status}.`;
}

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

export type GoalsResult = ({ kind: 'ok' } & Goals) | Failure | { kind: 'error'; status: number };

/** Every goal, closed ones included, by priority and due date. */
export async function fetchGoals(): Promise<GoalsResult> {
	const res = await request('/api/goals');
	if (!(res instanceof Response)) return res;
	if (!res.ok) return { kind: 'error', status: res.status };
	const { goals, today, year } = await res.json();
	return { kind: 'ok', goals, today, year };
}

export function createGoal(goal: GoalInput): Promise<SaveResult> {
	return send('POST', '/api/goals', goal);
}

export function updateGoal(id: number, goal: GoalInput): Promise<SaveResult> {
	return send('PUT', `/api/goals/${id}`, goal);
}

/** Removes the goal with its results and progress history. */
export function deleteGoal(id: number): Promise<SaveResult> {
	return send('DELETE', `/api/goals/${id}`);
}

export type SpheresResult = ({ kind: 'ok' } & Spheres) | Failure | { kind: 'error'; status: number };

export async function fetchSpheres(): Promise<SpheresResult> {
	const res = await request('/api/spheres');
	if (!(res instanceof Response)) return res;
	if (!res.ok) return { kind: 'error', status: res.status };
	const { spheres, today } = await res.json();
	return { kind: 'ok', spheres, today };
}

/** A check-in to save. Activities left out keep the answer they have. */
export type CheckInInput = Omit<CheckIn, 'date'> & { activities: { id: number; amount: Amount }[] };

/** Rate a sphere for this month, replacing the month's earlier check-in. */
export function putCheckIn(key: string, checkIn: CheckInInput): Promise<SaveResult> {
	return send('PUT', `/api/spheres/${key}`, checkIn);
}

/** Adds a vision. With the id of a deleted one, it goes back where it was. */
export function createVision(sphere: string, text: string, id?: number): Promise<SaveResult> {
	return send('POST', `/api/spheres/${sphere}/visions`, { id, text });
}

export function updateVision(id: number, text: string): Promise<SaveResult> {
	return send('PUT', `/api/visions/${id}`, { text });
}

export function deleteVision(id: number): Promise<SaveResult> {
	return send('DELETE', `/api/visions/${id}`);
}

export function createActivity(sphere: string, activity: ActivityInput): Promise<SaveResult> {
	return send('POST', `/api/spheres/${sphere}/activities`, activity);
}

export function updateActivity(id: number, activity: ActivityInput): Promise<SaveResult> {
	return send('PUT', `/api/activities/${id}`, activity);
}

/** Removes the activity with its answers; its habit stays. */
export function deleteActivity(id: number): Promise<SaveResult> {
	return send('DELETE', `/api/activities/${id}`);
}
