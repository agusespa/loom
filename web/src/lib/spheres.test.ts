import { describe, expect, it } from 'vitest';
import type { CheckIn, Focus, Sphere } from './api.ts';
import { advice, due, lastCheckIn, level, ofEarlier, ofMonth, petal, WHEEL } from './spheres.ts';

const checkIn = (date: string, score = 5, focus: Focus = 'right', improve = ''): CheckIn => ({
	date,
	score,
	focus,
	improve
});
const sphere = (name: string, ...check_ins: CheckIn[]): Sphere => ({
	key: name.toLowerCase(),
	name,
	about: '',
	visions: [],
	check_ins,
	activities: []
});

it('finds the check-in of the month and the one before', () => {
	const list = [checkIn('2026-11-30', 4), checkIn('2026-12-02', 6)];
	expect(ofMonth(list, '2026-12-31')?.score).toBe(6);
	expect(ofMonth(list, '2027-01-01')).toBeUndefined();
	expect(ofMonth([], '2026-12-31')).toBeUndefined();
	expect(ofEarlier(list, '2026-12-31')?.score).toBe(4);
	expect(ofEarlier(list, '2027-01-01')?.score).toBe(6);
	expect(ofEarlier(list, '2026-11-30')).toBeUndefined();
});

it('grades a score by what it means', () => {
	expect([1, 4, 5, 6, 7, 10].map(level)).toEqual(['low', 'low', 'middle', 'middle', 'high', 'high']);
});

describe('due', () => {
	const health = sphere('Health', checkIn('2026-12-25'));
	const mind = sphere('Mind', checkIn('2026-11-20'));

	it('is every sphere before the first check-in', () => {
		const spheres = [sphere('Health'), sphere('Mind')];
		expect(due({ spheres, today: '2026-12-25' })).toEqual(spheres);
	});

	it('is what is left of a check-in under way', () => {
		expect(due({ spheres: [health, mind], today: '2026-12-26' })).toEqual([mind]);
	});

	it('leaves two weeks after a check-in late in the month before', () => {
		const spheres = [health, mind];
		expect(lastCheckIn(spheres)).toBe('2026-12-25');
		expect(due({ spheres, today: '2027-01-07' })).toEqual([]);
		expect(due({ spheres, today: '2027-01-08' })).toEqual(spheres);
	});
});

describe('advice', () => {
	const at = (name: string, score: number, focus: Focus, improve = '') =>
		sphere(name, checkIn('2026-12-01', score, focus, improve));

	it('needs a check-in', () => {
		expect(advice([sphere('Health')])).toBeNull();
	});

	it('picks the lowest sphere with too little focus and the highest with too much', () => {
		expect(
			advice([
				at('Mind', 2, 'right'),
				at('Family', 4, 'too_little', 'Call'),
				at('Love', 3, 'too_little', 'Go out'),
				at('Health', 7, 'too_much'),
				at('Career', 8, 'too_much')
			])
		).toEqual({
			title: 'Make more room for love',
			notes: ['Go out', 'Career is getting more focus than it needs.']
		});
	});

	it('says what to ease off when nothing needs more', () => {
		expect(advice([at('Career', 8, 'too_much'), at('Mind', 5, 'right')])?.title).toBe(
			'Ease off career a little'
		);
	});

	it('is balanced when every sphere gets the right focus', () => {
		expect(advice([at('Mind', 5, 'right'), sphere('Love')])?.title).toBe('Your focus feels balanced');
	});
});

it('draws petals for every score inside the wheel', () => {
	for (let i = 0; i < 8; i++) {
		for (let score = 1; score <= 10; score++) {
			const numbers = petal(i, 8, score)
				.d.match(/-?[\d.]+|NaN/g)!
				.map(Number);
			expect(numbers.every((n) => n >= 0 && n <= WHEEL)).toBe(true);
		}
	}
	// The first one points up, its icon straight above the center.
	expect(petal(0, 8, 10).icon.x).toBeCloseTo(WHEEL / 2);
	expect(petal(0, 8, 10).icon.y).toBeLessThan(WHEEL / 2);
});
