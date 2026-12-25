import type { Amount, CheckIn, Focus, Sphere, Spheres } from './api.ts';
import { dayDiff } from './dates.ts';

/**
 * Each sphere's color and icon, by key. The icons are from Tabler Icons
 * (https://tabler.io/icons), MIT License, Copyright (c) 2020-2026 Paweł Kuna.
 */
const LOOKS: Record<string, { color: string; icon: string }> = {
	health: {
		color: '#5a9e2f',
		icon: 'M12 4a1 1 0 1 0 2 0a1 1 0 1 0-2 0M4 17l5 1l.75-1.5M15 21v-4l-4-3l1-6M7 12v-3l5-1l3 3l3 1'
	},
	mind: {
		color: '#14a08a',
		icon: 'M15.5 13a3.5 3.5 0 0 0-3.5 3.5v1a3.5 3.5 0 0 0 7 0v-1.8M8.5 13a3.5 3.5 0 0 1 3.5 3.5v1a3.5 3.5 0 0 1-7 0v-1.8M17.5 16a3.5 3.5 0 0 0 0-7h-.5M19 9.3v-2.8a3.5 3.5 0 0 0-7 0M6.5 16a3.5 3.5 0 0 1 0-7h.5M5 9.3v-2.8a3.5 3.5 0 0 1 7 0v10'
	},
	career: {
		color: '#1e88e5',
		icon: 'M3 9a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2h-14a2 2 0 0 1-2-2zM8 7v-2a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2M12 12v.01M3 13a20 20 0 0 0 18 0'
	},
	finances: {
		color: '#5b5bea',
		icon: 'M3 12a9 9 0 1 0 18 0a9 9 0 1 0-18 0M14.8 9a2 2 0 0 0-1.8-1h-2a2 2 0 1 0 0 4h2a2 2 0 1 1 0 4h-2a2 2 0 0 1-1.8-1M12 7v10'
	},
	creativity: {
		color: '#a24be0',
		icon: 'M12 21a9 9 0 0 1 0-18c4.97 0 9 3.582 9 8c0 1.06-.474 2.078-1.318 2.828c-.844.75-1.989 1.172-3.182 1.172h-2.5a2 2 0 0 0-1 3.75a1.3 1.3 0 0 1-1 2.25M7.5 10.5a1 1 0 1 0 2 0a1 1 0 1 0-2 0M11.5 7.5a1 1 0 1 0 2 0a1 1 0 1 0-2 0M15.5 10.5a1 1 0 1 0 2 0a1 1 0 1 0-2 0'
	},
	love: {
		color: '#e23d5b',
		icon: 'M19.5 12.572l-7.5 7.428l-7.5-7.428a5 5 0 1 1 7.5-6.566a5 5 0 1 1 7.5 6.572'
	},
	family: {
		color: '#ec6a33',
		icon: 'M5 7a4 4 0 1 0 8 0a4 4 0 1 0-8 0M3 21v-2a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v2M16 3.13a4 4 0 0 1 0 7.75M21 21v-2a4 4 0 0 0-3-3.85'
	},
	friends: {
		color: '#d99a0b',
		icon: 'M4 5h2M5 4v2M11.5 4l-.5 2M18 5h2M19 4v2M15 9l-1 1M18 13l2-.5M18 19h2M19 18v2M14 16.518l-6.518-6.518l-4.39 9.58a1 1 0 0 0 1.329 1.329l9.579-4.39z'
	}
};

/** A sphere this build doesn't know yet still gets a petal. */
export const look = (key: string) =>
	LOOKS[key] ?? { color: '#8a8a92', icon: 'M8 12a4 4 0 1 0 8 0a4 4 0 1 0-8 0' };

/**
 * What each sphere is like when it's going well, by key, to hold it against before scoring it. Only
 * for reading: nothing is answered or saved. They're about how things are, not what you do, which
 * the activities cover, and general enough to last.
 */
export const PROMPTS: Record<string, string[]> = {
	health: ['I feel fit and have energy', 'I sleep well', 'I eat well'],
	mind: ['I handle my emotions well', 'I feel calm and present', 'I have a sense of purpose'],
	career: ['I enjoy my work', "I'm learning and growing", 'What I do has a positive impact'],
	finances: ['I earn enough for the life I want', 'My savings are growing', 'I feel secure about the future'],
	creativity: ['I enjoy creating', "I'm getting better at it", "I'm proud of what I make"],
	love: ['I have a deep and meaningful relationship', 'I can be open and honest'],
	family: ["I'm close to my family", 'I can be open and honest with them'],
	friends: ['I have friends I can count on', 'I feel part of a community', 'I have fun']
};

export const FOCUS: [Focus, string][] = [
	['too_little', 'Too little'],
	['right', 'About right'],
	['too_much', 'Too much']
];

export const AMOUNTS: [Amount, string][] = [
	['none', 'Not at all'],
	['little', 'A little'],
	['regular', 'Regularly']
];

/** What each score means, so that a 7 is the same thing every month. */
export const SCALE = [
	'Unsustainable',
	'Hopeless',
	'Very bad',
	'Close to intolerable',
	'Avoiding the problem',
	'Weak, but not painful',
	'Solid, coasting',
	'A source of pride',
	'The best that can last',
	'Perfect, for a moment'
];

/** How good a score is, for its color. The steps follow SCALE: up to 4 hurts, 5 and 6 are weak, 7 is solid. */
export const level = (score: number): 'low' | 'middle' | 'high' =>
	score <= 4 ? 'low' : score <= 6 ? 'middle' : 'high';

export const latest = (s: Sphere): CheckIn | undefined => s.check_ins.at(-1);

const month = (date: string) => date.slice(0, 7);

/** The entry for the month of today, from a list with one a month at most, oldest first. */
export function ofMonth<T extends { date: string }>(list: T[], today: string): T | undefined {
	const last = list.at(-1);
	return last && month(last.date) === month(today) ? last : undefined;
}

/** The last entry from an earlier month than today's, to compare with. */
export const ofEarlier = <T extends { date: string }>(list: T[], today: string): T | undefined =>
	list.findLast((e) => month(e.date) < month(today));

/** The day of the last check-in on any sphere. */
export function lastCheckIn(spheres: Sphere[]): string | null {
	return spheres.reduce<string | null>((max, s) => {
		const date = latest(s)?.date ?? null;
		return date && (!max || date > max) ? date : max;
	}, null);
}

/** A new month doesn't ask again until the last check-in is this many days old. */
const REST_DAYS = 14;

/** The spheres left to rate this month; empty when there's nothing to ask for. */
export function due({ spheres, today }: Spheres): Sphere[] {
	const left = spheres.filter((s) => !ofMonth(s.check_ins, today));
	const last = lastCheckIn(spheres);
	if (left.length === spheres.length && last && dayDiff(last, today) < REST_DAYS) return [];
	return left;
}

/** The one change the latest check-ins point to. */
export function advice(spheres: Sphere[]): { title: string; notes: string[] } | null {
	const rated = spheres.flatMap((s) => {
		const c = latest(s);
		return c ? [{ name: s.name, ...c }] : [];
	});
	if (!rated.length) return null;
	const byScore = rated.toSorted((a, b) => a.score - b.score);
	const low = byScore.find((s) => s.focus === 'too_little');
	const high = byScore.findLast((s) => s.focus === 'too_much');
	const eased = high ? [`${high.name} is getting more focus than it needs.`] : [];
	if (low) {
		return {
			title: `Make more room for ${low.name.toLowerCase()}`,
			notes: [...(low.improve ? [low.improve] : []), ...eased]
		};
	}
	if (high) return { title: `Ease off ${high.name.toLowerCase()} a little`, notes: eased };
	return { title: 'Your focus feels balanced', notes: ['No sphere is getting too little or too much.'] };
}

/** The wheel is drawn in a square of this size. */
export const WHEEL = 220;
const CENTER = WHEEL / 2;
/** Petals have round corners from a thick outline, half of which is this wide. */
export const CORNER = 8;
const GAP = 2.5; // from a petal's edge to the line between it and the next

/** Where a petal reaches for a score; 10 is the wheel's edge. */
const reach = (score: number) => 36 + 6.6 * score;

/** The i-th of n petals, clockwise from the top: its outline at a score, and where its icon goes. */
export function petal(i: number, n: number, score: number): { d: string; icon: { x: number; y: number } } {
	const half = Math.PI / n;
	const mid = 2 * i * half - Math.PI / 2;
	const inner = (CORNER + GAP) / Math.sin(half); // how far from the center its tip starts
	const outer = reach(score) - CORNER;
	const at = (r: number, angle: number, from = { x: CENTER, y: CENTER }) => ({
		x: from.x + r * Math.cos(angle),
		y: from.y + r * Math.sin(angle)
	});
	const tip = at(inner, mid);
	// The sides run parallel to the lines between petals until they meet the outer circle.
	const side = -inner * Math.cos(half) + Math.sqrt(outer ** 2 - (inner * Math.sin(half)) ** 2);
	const p = ({ x, y }: { x: number; y: number }) => `${x.toFixed(2)} ${y.toFixed(2)}`;
	const r = outer.toFixed(2);
	return {
		d: `M${p(tip)}L${p(at(side, mid - half, tip))}A${r} ${r} 0 0 1 ${p(at(side, mid + half, tip))}Z`,
		icon: at(inner + 8, mid)
	};
}
