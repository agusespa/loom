import { test, expect, type APIRequestContext, type Page } from '@playwright/test';
import { ensureHabits } from './habits';

/** Mark Workout done today the way n8n would, and add the goals; returns the tracker date. */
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
	return today;
}

const habitRow = (page: Page, name: string) =>
	page.getByRole('row').filter({ has: page.getByRole('rowheader', { name }) });
const menu = (page: Page, name: string) => page.getByRole('menu', { name: `Set ${name}` });

test('shows the week, its details and the goals', async ({ page, request }) => {
	const today = new Date((await seed(request)) + 'T00:00:00Z');
	const weekday = today.toLocaleDateString('en-GB', { weekday: 'long', timeZone: 'UTC' });
	const left = 7 - (today.getUTCDay() || 7);
	await page.goto('/');

	await expect(page.getByRole('heading', { level: 1 })).not.toHaveText('Loading…');
	// Workout is done today. Dance can still be done today.
	const workoutMisses = Math.max(0, 2 - left);
	const danceMisses = Math.max(0, 3 - left);
	await expect(page.locator('.pill .num')).toHaveText(Math.round(100 / (1 + workoutMisses + danceMisses)) + '%');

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
		Math.round(100 / (1 + workoutMisses)) + '%'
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

	// Add Guitar, 2 a week. The target is never preselected or reduced.
	await sheet.getByRole('button', { name: '+ Add habit' }).click();
	const add = page.getByRole('dialog', { name: 'Add habit' });
	await add.getByLabel('Name').fill('Guitar');
	const target = add.getByLabel('Days per week');
	await expect(target).toHaveValue('');
	await expect(add.getByRole('button', { name: 'Add', exact: true })).toBeDisabled();
	await target.fill('8');
	await expect(add.getByRole('button', { name: 'Add', exact: true })).toBeDisabled();
	await target.fill('2');
	await add.getByRole('button', { name: 'Add', exact: true }).click();
	await expect(sheet.getByRole('button', { name: /Guitar.*2× a week/ })).toBeVisible();
	await expect(habitRow(page, 'Guitar').locator('.tally')).toHaveText('0/2');

	// Move it above Dance, then give it usual days.
	const handle = sheet.getByRole('button', { name: 'Reorder Guitar' });
	await handle.dragTo(sheet.getByRole('button', { name: 'Reorder Dance' }));
	await expect(sheet.getByRole('combobox')).toHaveCount(0);
	const detail = page.getByRole('dialog', { name: 'Edit habit' });
	await expect(page.getByRole('rowheader').nth(1)).toContainText('Guitar');
	await sheet.getByRole('button', { name: 'Edit Guitar' }).click();
	await expect(detail.getByText('Automations know it as')).toContainText('guitar');
	await expect(detail.getByLabel('Days per week')).toHaveValue('2');
	await detail.getByLabel('Days per week').fill('5');
	await detail.getByRole('button', { name: 'Tu', exact: true }).click();
	await detail.getByRole('button', { name: 'Sa', exact: true }).click();
	await detail.getByRole('button', { name: 'Save' }).click();
	await expect(sheet.getByRole('button', { name: /Guitar.*Tue Sat/ })).toBeVisible();

	await expect(habitRow(page, 'Guitar').locator('.tally')).toHaveText('0/5');

	// Archive it: off the dashboard, listed under Archived.
	await sheet.getByRole('button', { name: 'Edit Guitar' }).click();
	await detail.getByRole('button', { name: 'Archive' }).click();
	await expect(sheet.getByRole('heading', { name: 'Archived' })).toBeVisible();
	await expect(habitRow(page, 'Guitar')).toHaveCount(0);

	// Delete it, after a confirmation.
	await sheet.getByRole('button', { name: 'Edit Guitar' }).click();
	await detail.getByRole('button', { name: 'Delete', exact: true }).click();
	await expect(detail.getByRole('alertdialog')).toContainText("This can't be undone");
	await detail.getByRole('button', { name: 'Delete Guitar' }).click();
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
		const add = page.getByRole('dialog', { name: 'Add habit' });
		await expect(add.getByLabel('Name')).toHaveValue('');
		await add.getByRole('button', { name: 'Cancel' }).click();
		await sheet.getByRole('button', { name: 'Edit Workout' }).click();
		await page.getByRole('dialog', { name: 'Edit habit' }).getByRole('button', { name: 'Restore' }).click();
		await expect(habitRow(page, 'Workout')).toBeVisible();
		await sheet.getByRole('button', { name: 'Done' }).click();
		await expect(page.getByRole('button', { name: 'Edit habits' })).toBeVisible();
	} finally {
		await setArchived(false);
	}
});

test('edits one habit at a time and reorders without dragging', async ({ page, request }) => {
	await ensureHabits(request);
	await page.goto('/');
	await page.getByRole('button', { name: 'Edit habits' }).click();
	const list = page.getByRole('dialog', { name: 'Habits', exact: true });
	const pencil = list.getByRole('button', { name: 'Edit Workout' });
	await pencil.click();
	const detail = page.getByRole('dialog', { name: 'Edit habit' });
	await expect(detail.getByLabel('Name')).toHaveValue('Workout');
	await expect(detail.getByText('Dance')).toHaveCount(0);
	await detail.getByLabel('Name').fill('Discard this');
	await page.keyboard.press('Escape');
	await expect(detail).toBeHidden();
	await expect(pencil).toBeVisible();
	const handle = list.getByRole('button', { name: 'Reorder Workout' });
	await handle.press('ArrowDown');
	await expect(page.getByRole('rowheader').nth(1)).toContainText('Workout');
	await handle.click();
	await list.getByLabel('Position of Workout').selectOption({ label: '1' });
	await expect(page.getByRole('rowheader').first()).toContainText('Workout');
});

test('shows a plan whose day passed as not done', async ({ page, request }) => {
	await ensureHabits(request);
	const { today } = await (await request.get('/api/week')).json();
	const monday = new Date(today + 'T00:00:00Z');
	monday.setUTCDate(monday.getUTCDate() - ((monday.getUTCDay() + 6) % 7) - 7);
	const lastWeek = (n: number) => new Date(monday.getTime() + n * 86_400_000).toISOString().slice(0, 10);
	const added = await request.post('/api/habits', { data: { name: 'Piano', target: 2, usual_days: [] } });
	expect(added.ok()).toBe(true);
	try {
		for (const [n, status] of ['done', 'planned'].entries()) {
			const res = await request.put(`/api/days/${lastWeek(n)}/piano`, { data: { status } });
			expect(res.ok()).toBe(true);
		}
		await page.goto('/');
		await page.getByRole('button', { name: 'Previous week' }).click();
		const piano = habitRow(page, 'Piano');
		await piano.getByRole('cell', { name: 'Tuesday: Not done' }).click();
		await expect(menu(page, 'Piano').getByRole('menuitemradio', { name: 'Not done' })).toHaveAttribute(
			'aria-checked',
			'true'
		);
		// It can still be corrected.
		await menu(page, 'Piano').getByRole('menuitemradio', { name: 'Done', exact: true }).click();
		await expect(piano.getByRole('cell', { name: 'Tuesday: Done' })).toBeVisible();
	} finally {
		expect((await request.delete('/api/habits/piano')).ok()).toBe(true);
	}
});
