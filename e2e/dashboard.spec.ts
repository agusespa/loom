import { test, expect, type APIRequestContext, type Page } from '@playwright/test';
import { ensureHabits } from './habits';

/** Mark Workout done today the way n8n would, and add the goals; returns today's weekday name. */
async function seed(request: APIRequestContext): Promise<string> {
	await ensureHabits(request);
	const res = await request.get('/api/week');
	expect(res.ok()).toBe(true);
	const { today } = await res.json();
	const put = async (path: string, data: unknown) => {
		const r = await request.put(path, { data });
		expect(r.ok(), `${path}: ${r.status()}`).toBe(true);
	};
	await put(`/api/days/${today}/workout`, { status: 'done' });
	await put(`/api/days/${today}/dance`, { status: null });
	await put('/api/goals/short_term', {
		goals: [{ id: 's1', name: 'Bench 100 kg', priority: 'high', progress: 0.5, url: 'https://www.notion.so/s1' }]
	});
	await put('/api/goals/perennial', { goals: [] });
	return new Date(today + 'T00:00:00Z').toLocaleDateString('en-GB', { weekday: 'long', timeZone: 'UTC' });
}

const habitRow = (page: Page, name: string) =>
	page.getByRole('row').filter({ has: page.getByRole('rowheader', { name }) });
const menu = (page: Page, name: string) => page.getByRole('menu', { name: `Set ${name}` });

test('shows the week, its details and the goals', async ({ page, request }) => {
	const weekday = await seed(request);
	await page.goto('/');

	await expect(page.getByRole('heading', { level: 1 })).not.toHaveText('Loading…');
	// Workout done today; nothing is missed yet, with the rest of the week to go.
	await expect(page.locator('.pill .num')).toHaveText('100%');

	const workout = habitRow(page, 'Workout');
	await expect(workout.locator('.tally')).toHaveText(/^1\/\d$/);
	await workout.getByRole('cell', { name: new RegExp(`${weekday}: Done`) }).click();
	await expect(menu(page, 'Workout').getByRole('menuitemradio', { name: /Done/ })).toHaveAttribute(
		'aria-checked',
		'true'
	);
	await page.keyboard.press('Escape');
	await expect(page.getByRole('menu')).toBeHidden();

	// Plan dance for today from the cell's menu, then do it, then clear it.
	const dance = habitRow(page, 'Dance');
	await dance.getByRole('cell', { name: new RegExp(`${weekday}: nothing`) }).click();
	await menu(page, 'Dance').getByRole('menuitemradio', { name: /Planned/ }).click();
	await expect(dance.getByRole('cell', { name: new RegExp(`${weekday}: Planned`) })).toBeVisible();
	await dance.getByRole('cell', { name: new RegExp(`${weekday}: Planned`) }).click();
	await menu(page, 'Dance').getByRole('menuitemradio', { name: /Done/ }).click();
	await expect(dance.getByRole('cell', { name: new RegExp(`${weekday}: Done`) })).toBeVisible();
	await expect(dance.locator('.tally')).toHaveText(/^1\/\d$/);
	await dance.getByRole('cell', { name: new RegExp(`${weekday}: Done`) }).click();
	await menu(page, 'Dance').getByRole('menuitemradio', { name: /Nothing/ }).click();
	await expect(dance.getByRole('cell', { name: new RegExp(`${weekday}: nothing`) })).toBeVisible();

	// The insight cards open a table of every habit's streak and adherence.
	const cards = page.getByRole('button', { name: /streaks and adherence by habit/ });
	const table = page.locator('#habit-insights');
	await expect(cards).toHaveAttribute('aria-expanded', 'false');
	await cards.click();
	await expect(cards).toHaveAttribute('aria-expanded', 'true');
	await expect(table.getByRole('row').filter({ has: page.getByRole('rowheader', { name: 'Workout' }) })).toContainText(
		'100%'
	);
	await cards.click();
	await expect(table).toBeHidden();

	const goal = page.getByRole('link', { name: /Bench 100 kg/ });
	await expect(goal).toHaveAttribute('href', 'https://www.notion.so/s1');
	await expect(goal).toContainText('50%');
	await expect(page.getByText('No open goals.')).toBeVisible();

	// Last week the habits hadn't started, and there's no going past this week.
	await page.getByRole('button', { name: 'Previous week' }).click();
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Quiet week');
	await expect(page.getByText('No habits this week.')).toBeVisible();
	// With no score there's no score card.
	await expect(page.locator('.pill')).toHaveCount(0);
	await page.getByRole('button', { name: 'Next week' }).click();
	await expect(page.getByText(/^Week \d+ · /)).toBeVisible();
	// Disabled nav buttons are hidden.
	await expect(page.locator('#next')).toBeHidden();

	// The running release and its build time, as in Gympass and Dayspec.
	await expect(page.getByTestId('app-version')).toContainText(/Version dev\s*Built .*\d{4}/);

	// An error nothing handled shows as a toast instead of failing silently.
	await page.evaluate(() => setTimeout(() => Promise.reject(new Error('boom'))));
	await expect(page.getByRole('status').filter({ hasText: 'Something went wrong: boom' })).toBeVisible();
});

test('adds, changes, archives and deletes a habit', async ({ page, request }) => {
	await ensureHabits(request);
	await page.goto('/');
	await expect(page.getByRole('heading', { level: 1 })).not.toHaveText('Loading…');

	await page.getByRole('button', { name: 'Edit habits', exact: true }).click();
	const sheet = page.getByRole('dialog', { name: 'Habits' });
	await expect(sheet).toBeVisible();
	await expect(page.locator('html')).toHaveCSS('overflow-y', 'hidden');
	await expect(sheet).toHaveCSS('width', `${page.viewportSize()!.width}px`);

	// Add Guitar, 2 a week. A habit added midweek gets a target for the days left.
	await sheet.getByRole('button', { name: '+ Add habit' }).click();
	await sheet.getByLabel('Name').fill('Guitar');
	await sheet.getByRole('button', { name: 'Fewer' }).click();
	await expect(sheet.locator('.stepper output')).toHaveText('2');
	await sheet.getByRole('button', { name: 'Add', exact: true }).click();
	await expect(sheet.getByRole('button', { name: /Guitar.*2× a week/ })).toBeVisible();
	await expect(habitRow(page, 'Guitar')).toBeVisible();

	// Move it above Dance, then give it usual days.
	await sheet.getByRole('button', { name: 'Move Guitar up' }).click();
	await expect(page.getByRole('rowheader').nth(1)).toContainText('Guitar');
	await sheet.getByRole('button', { name: /Guitar/ }).first().click();
	await expect(sheet.getByText('Automations know it as')).toContainText('guitar');
	await sheet.getByRole('button', { name: 'Tu', exact: true }).click();
	await sheet.getByRole('button', { name: 'Sa', exact: true }).click();
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(sheet.getByRole('button', { name: /Guitar.*Tue Sat/ })).toBeVisible();

	// Archive it: off the dashboard, listed under Archived.
	await sheet.getByRole('button', { name: /Guitar/ }).first().click();
	await sheet.getByRole('button', { name: 'Archive' }).click();
	await expect(sheet.getByRole('heading', { name: 'Archived' })).toBeVisible();
	await expect(habitRow(page, 'Guitar')).toHaveCount(0);

	// Delete it, after a confirmation.
	await sheet.getByRole('button', { name: /Guitar/ }).first().click();
	await sheet.getByRole('button', { name: 'Delete', exact: true }).click();
	await expect(sheet.getByRole('alertdialog')).toContainText("This can't be undone");
	await sheet.getByRole('button', { name: 'Delete Guitar' }).click();
	await expect(sheet.getByRole('button', { name: /Guitar/ })).toHaveCount(0);

	await sheet.getByRole('button', { name: 'Done' }).click();
	await expect(sheet).toBeHidden();
	await expect(page.locator('html')).not.toHaveCSS('overflow-y', 'hidden');
});

test('opens the add form directly when all habits are archived', async ({ page, request }) => {
	await ensureHabits(request);
	const { habits } = await (await request.get('/api/habits')).json();
	const setArchived = async (archived: boolean) => {
		for (const { key, name, target, usual_days } of habits) {
			const res = await request.put(`/api/habits/${key}`, { data: { name, target, usual_days, archived } });
			expect(res.ok()).toBe(true);
		}
	};
	try {
		await setArchived(true);
		await page.goto('/');
		await page.getByRole('button', { name: '+ Add habit' }).click();
		const sheet = page.getByRole('dialog', { name: 'Habits' });
		await expect(sheet.getByLabel('Name')).toHaveValue('');
		await sheet.getByRole('button', { name: /Workout/ }).click();
		await sheet.getByRole('button', { name: 'Restore' }).click();
		await expect(habitRow(page, 'Workout')).toBeVisible();
		await sheet.getByRole('button', { name: 'Done' }).click();
		await expect(page.getByRole('button', { name: 'Edit habits' })).toBeVisible();
	} finally {
		await setArchived(false);
	}
});
