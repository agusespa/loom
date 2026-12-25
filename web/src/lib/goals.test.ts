import { describe, expect, it } from 'vitest';
import type { Goal } from './api.ts';
import { closingYear, dueReview, goalYear, isOverdue, recentChange, tally, withResult } from './goals.ts';

let id = 0;
const goal = (g: Partial<Goal>): Goal => ({
	id: ++id,
	horizon: 'perennial',
	name: `Goal ${id}`,
	priority: null,
	due: null,
	year: 2027,
	closed_on: null,
	results: [],
	progress: null,
	history: [],
	...g
});

describe('dueReview', () => {
	const goals = [
		goal({ year: 2028 }),
		goal({ year: 2027 }),
		goal({ year: 2027 }),
		goal({ year: 2027, closed_on: '2027-05-02' }),
		goal({ year: 2028 })
	];
	const at = (year: number) => dueReview({ goals, today: '', year });

	it('is the open goals of a year once the next is being planned', () => {
		expect(at(2027)).toBeNull();
		expect(at(2028)).toEqual({ year: 2027, goals: [goals[1], goals[2]] });
	});

	it('takes the earliest year first', () => {
		expect(at(2029)?.year).toBe(2027);
	});
});

it('sets, replaces and removes a year among the results', () => {
	const results = [
		{ year: 2025, outcome: 'missed' as const },
		{ year: 2027, outcome: 'partly' as const }
	];
	expect(withResult(results, 2026, 'achieved').map((r) => r.year)).toEqual([2025, 2026, 2027]);
	expect(withResult(results, 2027, 'achieved')[1].outcome).toBe('achieved');
	expect(withResult(results, 2027, null)).toEqual([results[0]]);
});

it("closes a goal with a result for this year, or an earlier one that's still due", () => {
	expect(closingYear(goal({ year: 2027 }), '2026-12-24')).toBe(2026);
	expect(closingYear(goal({ year: 2027 }), '2027-05-01')).toBe(2027);
	expect(closingYear(goal({ year: 2027 }), '2028-01-05')).toBe(2027);
	const closed = goal({ closed_on: '2025-12-31', results: [{ year: 2025, outcome: 'missed' }] });
	expect(closingYear(closed, '2027-05-01')).toBe(2025);
});

describe('goalYear', () => {
	const guitar = goal({
		results: [2023, 2025, 2026].map((year) => ({ year, outcome: 'missed' as const }))
	});
	const robot = goal({ closed_on: '2025-12-31', results: [{ year: 2025, outcome: 'achieved' }] });
	const goals = [guitar, robot, goal({})];

	it('lists the goals with a result that year, achieved ones first', () => {
		const list = goalYear(goals, 2025);
		expect(list.map((g) => g.goal)).toEqual([robot, guitar]);
		expect(tally(list)).toBe('1 achieved, 1 missed');
		expect(goalYear(goals, 2024)).toEqual([]);
	});

	it('counts the years in a row up to that one', () => {
		expect([2026, 2025, 2023].map((y) => goalYear(goals, y).at(-1)!.streak)).toEqual([2, 1, 1]);
	});
});

it('is overdue from the day after it was due, until it is closed', () => {
	const g = goal({ horizon: 'short_term', due: '2026-12-12' });
	expect(isOverdue(g, '2026-12-12')).toBe(false);
	expect(isOverdue(g, '2026-12-13')).toBe(true);
	expect(isOverdue({ ...g, closed_on: '2026-12-13' }, '2026-12-13')).toBe(false);
});

describe('recentChange', () => {
	const history = [
		{ date: '2026-09-01', progress: 0.1 },
		{ date: '2026-10-01', progress: 0.29 },
		{ date: '2026-12-10', progress: 0.4 }
	];

	it('compares with the value 30 days ago', () => {
		expect(recentChange(goal({ progress: 0.4, history }), '2026-12-24')).toBe(11);
	});

	it('is nothing without older values or without progress', () => {
		expect(recentChange(goal({ progress: 0.4, history: history.slice(2) }), '2026-12-24')).toBe(0);
		expect(recentChange(goal({}), '2026-12-24')).toBe(0);
	});
});
