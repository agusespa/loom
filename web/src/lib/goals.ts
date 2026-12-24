import type { Goal, Goals, Outcome, YearResult } from './api.ts';
import { addDays } from './dates.ts';

export const OUTCOME_LABEL: Record<Outcome, string> = {
	achieved: 'Achieved',
	partly: 'Partly',
	missed: 'Missed'
};
export const OUTCOMES = Object.keys(OUTCOME_LABEL) as Outcome[];

/** The open goals up for review: those of the earliest year that has any left, once it's ending. */
export function dueReview({ goals, year }: Goals): { year: number; goals: Goal[] } | null {
	const due = goals.filter((g) => !g.closed_on && g.year < year);
	if (!due.length) return null;
	const first = Math.min(...due.map((g) => g.year));
	return { year: first, goals: due.filter((g) => g.year === first) };
}

/** The results with one year's set, or without that year when outcome is null. */
export function withResult(results: YearResult[], year: number, outcome: Outcome | null): YearResult[] {
	const rest = results.filter((r) => r.year !== year);
	return outcome ? [...rest, { year, outcome }].sort((a, b) => a.year - b.year) : rest;
}

/** The year a goal's closing result is for: for a closed goal, the last it has. */
export function closingYear(g: Goal, today: string): number {
	return g.closed_on ? g.results.at(-1)!.year : Math.min(g.year, Number(today.slice(0, 4)));
}

export interface YearGoal {
	goal: Goal;
	outcome: Outcome;
	/** How many years in a row it has had a result, up to this one. */
	streak: number;
}

export interface GoalYear {
	year: number;
	/** Achieved first, missed last. */
	goals: YearGoal[];
}

/** How the goals went, year by year, newest first. */
export function goalHistory(goals: Goal[]): GoalYear[] {
	const years = new Map<number, YearGoal[]>();
	for (const goal of goals) {
		let streak = 0;
		goal.results.forEach(({ year, outcome }, i) => {
			streak = goal.results[i - 1]?.year === year - 1 ? streak + 1 : 1;
			years.set(year, [...(years.get(year) ?? []), { goal, outcome, streak }]);
		});
	}
	return [...years]
		.sort(([a], [b]) => b - a)
		.map(([year, list]) => ({
			year,
			goals: list.sort((a, b) => OUTCOMES.indexOf(a.outcome) - OUTCOMES.indexOf(b.outcome))
		}));
}

/** How goals went, e.g. "2 achieved, 4 missed". */
export function tally(results: { outcome: Outcome }[]): string {
	return OUTCOMES.map((o) => [results.filter((r) => r.outcome === o).length, o] as const)
		.filter(([n]) => n)
		.map(([n, o]) => `${n} ${o}`)
		.join(', ');
}

export function isOverdue(g: Goal, today: string): boolean {
	return !g.closed_on && !!g.due && g.due < today;
}

/** Percentage points gained over the last 30 days, or since the first value if that's later. */
export function recentChange(g: Goal, today: string): number {
	if (g.progress === null) return 0;
	const from = addDays(today, -30);
	const before = g.history.findLast((e) => e.date <= from) ?? g.history[0];
	return Math.round(g.progress * 100) - Math.round(before.progress * 100);
}
