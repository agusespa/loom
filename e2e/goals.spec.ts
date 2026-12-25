import { test, expect, type Page } from '@playwright/test';

const section = (page: Page, name: string) => page.getByRole('region', { name, exact: true });

// The specs share one server, so start each one without goals.
test.beforeEach(async ({ request }) => {
	const { goals } = await (await request.get('/api/goals')).json();
	for (const g of goals) expect((await request.delete(`/api/goals/${g.id}`)).ok()).toBe(true);
});

test('adds a goal, tracks its progress, closes and deletes it', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('link', { name: 'Goals' }).click();
	await expect(page).toHaveURL(/\/goals$/);
	await expect(page.getByRole('link', { name: 'Goals' })).toHaveAttribute('aria-current', 'page');
	const short = section(page, 'Short-term goals');
	await expect(short.getByText('No goals yet.')).toBeVisible();

	await page.getByRole('button', { name: 'Add short-term goal' }).click();
	const add = page.getByRole('dialog', { name: 'Add goal' });
	await expect(add.getByRole('button', { name: 'Add', exact: true })).toBeDisabled();
	await expect(add.getByLabel('Name')).toBeFocused();
	await add.getByLabel('Name').fill('Bench 100 kg');
	await add.getByLabel('Due').fill('2020-03-31');
	await add.getByRole('button', { name: 'High' }).click();
	await add.getByRole('button', { name: 'Add', exact: true }).click();
	await expect(add).toBeHidden();
	const goal = short.getByRole('button', { name: /Bench 100 kg/ });
	await expect(goal).toContainText('31 Mar 2020');
	await expect(goal).not.toContainText('%'); // progress was never set
	await expect(page.getByText('1 open · 1 overdue')).toBeVisible();

	await goal.click();
	const edit = page.getByRole('dialog', { name: 'Edit goal' });
	await expect(edit.getByRole('heading', { name: 'Edit goal' })).toBeFocused(); // not a button
	await expect(edit.getByText('Not tracked')).toBeVisible();
	await edit.getByLabel('Progress').fill('60');
	await edit.getByRole('button', { name: 'Save' }).click();
	await expect(goal).toContainText('60%');

	// Closing it moves it to this year's history in the profile, with its result.
	await goal.click();
	await edit.getByRole('button', { name: 'Achieved' }).click();
	await edit.getByRole('button', { name: 'Save' }).click();
	await expect(short.getByText('No goals yet.')).toBeVisible();
	await page.getByRole('link', { name: 'Profile' }).click();
	const history = section(page, 'Goals');
	await expect(history).toContainText('1 achieved');
	const closed = history.getByRole('button', { name: /Bench 100 kg/ });
	await expect(closed).toContainText('Achieved');

	// Reopened, it's back in Goals with its progress.
	await closed.click();
	await edit.getByRole('button', { name: 'Open', exact: true }).click();
	await edit.getByRole('button', { name: 'Save' }).click();
	await expect(edit).toBeHidden();
	await expect(history).toContainText('No goal results');
	await page.getByRole('link', { name: 'Goals' }).click();
	await expect(goal).toContainText('60%');

	await goal.click();
	await edit.getByRole('button', { name: 'Delete', exact: true }).click();
	await edit.getByRole('button', { name: 'Delete goal' }).click();
	await expect(edit).toBeHidden();
	await expect(short.getByText('No goals yet.')).toBeVisible();
});

test('shows how each year went in the profile', async ({ page, request }) => {
	const { today } = await (await request.get('/api/goals')).json();
	const year = Number(today.slice(0, 4));
	const missed = (y: number) => ({ year: y, outcome: 'missed' });
	for (const goal of [
		{ name: 'Learn to juggle', results: [missed(year - 2), missed(year - 1)] },
		{
			name: 'Build a robot',
			results: [{ year: year - 1, outcome: 'achieved' }],
			closed: true
		}
	]) {
		const res = await request.post('/api/goals', {
			data: { horizon: 'short_term', ...goal }
		});
		expect(res.ok()).toBe(true);
	}
	await page.goto('/goals');
	// The one that carried on is still in the list, and past years are left to the profile.
	await expect(section(page, 'Short-term goals').getByText('Learn to juggle')).toBeVisible();
	await expect(page.getByText('Build a robot')).toHaveCount(0);

	await page.getByRole('link', { name: 'Profile' }).click();
	const history = section(page, 'Goals');
	const back = page.getByRole('button', { name: 'Previous year' });
	await expect(history).toContainText(`No goal results for ${year}.`);
	await back.click();
	await expect(history).toContainText('1 achieved, 1 missed');
	await expect(history.getByRole('button', { name: /robot/ })).toContainText('Achieved');
	await expect(history.getByRole('button', { name: /juggle/ })).toContainText('2nd year in a row');
	// The years go back to the first with a result, even without habits.
	await back.click();
	await expect(history).toContainText('1 missed');
	await expect(history.getByText('Build a robot')).toHaveCount(0);
	await expect(back).toBeDisabled();
});

// The review depends on the date, so this one runs on a made-up server. In WebKit, requests from a
// page with a service worker would get past it.
test.describe('year-end review', () => {
	test.use({ serviceWorkers: 'block' });

	test('reviews the year goal by goal', async ({ page }) => {
		const goal = (id: number, horizon: string, name: string) => ({
			id,
			horizon,
			name,
			priority: null,
			due: horizon === 'short_term' ? '2027-06-30' : null,
			year: 2027,
			closed_on: null as string | null,
			results: [] as { year: number; outcome: string }[],
			progress: null,
			history: []
		});
		const goals = [
			goal(1, 'short_term', 'Bench 100 kg'),
			goal(2, 'short_term', 'Learn to juggle'),
			goal(3, 'perennial', 'Fluent Portuguese')
		];
		const sent: Record<string, unknown>[] = [];
		await page.route('**/api/goals', (route) =>
			route.fulfill({ json: { goals, today: '2027-12-20', year: 2028 } })
		);
		await page.route('**/api/goals/*', async (route) => {
			const body = route.request().postDataJSON();
			sent.push(body);
			const g = goals.find((g) => route.request().url().endsWith(`/${g.id}`))!;
			g.results = body.results;
			g.due = body.due;
			g.closed_on = body.closed ? '2027-12-20' : null;
			g.year = 2028;
			await route.fulfill({ json: g });
		});

		await page.goto('/goals');
		await expect(page.getByRole('heading', { name: 'Goals 2028' })).toBeVisible();
		const card = page.getByRole('button', { name: /Review 2027/ });
		await expect(card).toContainText('3 goals need a result');
		await card.click();
		const sheet = page.getByRole('dialog', { name: 'Review 2027' });
		const next = sheet.getByRole('button', { name: 'Next', exact: true });

		await expect(sheet.getByRole('heading', { name: 'Review 2027' })).toBeFocused();

		// A short-term goal needs both answers, and a new due date to carry on.
		await expect(sheet.getByText('Bench 100 kg')).toBeVisible();
		await expect(next).toBeDisabled();
		await sheet.getByRole('button', { name: 'Partly' }).click();
		await expect(next).toBeDisabled();
		await sheet.getByRole('button', { name: 'Continue in 2028' }).click();
		await sheet.getByLabel('New due date').fill('2028-05-31');
		await next.click();

		await expect(sheet.getByText('Learn to juggle')).toBeVisible();
		await sheet.getByRole('button', { name: 'Skip for now' }).click();

		// A perennial one carries on unless told otherwise.
		await expect(sheet.getByText('Fluent Portuguese')).toBeVisible();
		await sheet.getByRole('button', { name: 'Missed' }).click();
		await next.click();
		await expect(sheet.getByText('1 goal still needs a result')).toBeVisible();
		await sheet.getByRole('button', { name: 'Done' }).click();
		await expect(card).toContainText('1 goal needs a result');

		await card.click();
		await sheet.getByRole('button', { name: 'Achieved' }).click();
		await sheet.getByRole('button', { name: 'Let it go' }).click();
		await next.click();
		await expect(sheet.getByText('2027 is reviewed')).toBeVisible();
		await sheet.getByRole('button', { name: 'Done' }).click();
		await expect(card).toBeHidden();

		expect(
			sent.map(({ name, due, results, closed }) => ({
				name,
				due,
				results,
				closed
			}))
		).toEqual([
			{
				name: 'Bench 100 kg',
				due: '2028-05-31',
				results: [{ year: 2027, outcome: 'partly' }],
				closed: false
			},
			{
				name: 'Fluent Portuguese',
				due: null,
				results: [{ year: 2027, outcome: 'missed' }],
				closed: false
			},
			{
				name: 'Learn to juggle',
				due: '2027-06-30',
				results: [{ year: 2027, outcome: 'achieved' }],
				closed: true
			}
		]);
	});
});

test('opens on the last goals without the network', async ({ page, context, request }) => {
	const res = await request.post('/api/goals', {
		data: { horizon: 'perennial', name: 'Fluent Portuguese', progress: 0.4 }
	});
	expect(res.ok()).toBe(true);
	await page.goto('/goals');
	await page.evaluate(async () => {
		await navigator.serviceWorker.ready;
		if (!navigator.serviceWorker.controller)
			await new Promise((r) =>
				navigator.serviceWorker.addEventListener('controllerchange', r, {
					once: true
				})
			);
	});
	await expect(page.getByText('Fluent Portuguese')).toBeVisible();

	await context.setOffline(true);
	await page.reload();
	await expect(page.getByText('Fluent Portuguese')).toBeVisible();
	await expect(page.getByText("Couldn't reach Loom.")).toBeVisible();
	await context.setOffline(false);
});
