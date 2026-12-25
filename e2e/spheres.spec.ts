import { test, expect } from '@playwright/test';

// In WebKit, requests from a page under the service worker don't reach page.route.
test.use({ serviceWorkers: 'block' });

const NAMES = ['Health', 'Mind', 'Career', 'Finances', 'Creativity', 'Love', 'Family', 'Friends and fun'];

test('checks in on every sphere, then changes one', async ({ page }) => {
	// The specs share one server and check-ins can't be deleted, so keep them here.
	type CheckIn = { date: string; score: number; focus: string; improve: string };
	const spheres = NAMES.map((name) => ({
		key: name.toLowerCase().split(' ')[0],
		name,
		about: `About ${name}`,
		check_ins: [{ date: '2026-11-10', score: 6, focus: 'right', improve: `Better ${name}` }] as CheckIn[]
	}));
	const today = '2026-12-05';
	await page.route('**/api/spheres', (route) => route.fulfill({ json: { spheres, today } }));
	await page.route('**/api/spheres/*', async (route) => {
		const s = spheres.find((s) => route.request().url().endsWith(`/${s.key}`))!;
		const checkIn = { date: today, ...route.request().postDataJSON() };
		s.check_ins = [...s.check_ins.filter((c) => c.date !== today), checkIn];
		await route.fulfill({ json: checkIn });
	});

	await page.goto('/');
	await page.getByRole('link', { name: 'Spheres' }).click();
	await expect(page).toHaveURL(/\/spheres$/);
	await expect(page.getByText('Last check-in 10 November')).toBeVisible();
	const card = page.getByRole('button', { name: /December check-in/ });
	await expect(card).toContainText('Rate your 8 spheres');
	await card.click();

	const sheet = page.getByRole('dialog', { name: 'December check-in' });
	const next = sheet.getByRole('button', { name: 'Next', exact: true });
	await expect(sheet.getByText('1 of 8')).toBeVisible();
	await expect(sheet.getByText('November: 6')).toBeVisible();
	await sheet.getByRole('button', { name: '7, Solid, coasting' }).click();
	await expect(next).toBeDisabled(); // needs both answers
	await sheet.getByRole('button', { name: 'About right' }).click();
	await next.click();

	// Closing part-way keeps what was saved, and the card asks for the rest.
	await expect(sheet.getByText('2 of 8')).toBeVisible();
	await sheet.getByRole('button', { name: 'Close', exact: true }).click();
	await expect(card).toContainText('7 spheres left');
	await card.click();
	for (const name of NAMES.slice(1)) {
		await expect(sheet.getByText(name, { exact: true })).toBeVisible();
		await sheet.getByRole('button', { name: name === 'Love' ? /^3,/ : /^8,/ }).click();
		await sheet
			.getByRole('button', { name: name === 'Love' ? 'Too little' : name === 'Career' ? 'Too much' : 'About right' })
			.click();
		if (name === 'Love') await sheet.getByLabel('What would improve it most?').fill('Plan a trip');
		await sheet.getByRole('button', { name: name === NAMES.at(-1) ? 'Save' : 'Next', exact: true }).click();
	}
	await expect(sheet).toBeHidden();
	await expect(card).toBeHidden();

	await expect(page.getByRole('heading', { name: 'Make more room for love' })).toBeVisible();
	const tip = page.getByRole('region', { name: 'Where to focus' });
	await expect(tip).toContainText('Plan a trip');
	await expect(tip).toContainText('Career is getting more focus than it needs.');
	await expect(page.getByRole('img', { name: /Health 7 out of 10, .*Love 3 out of 10/ })).toBeVisible();
	const health = page.getByRole('button', { name: /^Health/ });
	await expect(health).toContainText('Better Health'); // left as it was last month

	// One sphere can be changed on its own, from the list or its petal.
	await page.locator('[data-sphere=love]').click();
	await sheet.getByRole('button', { name: /^9,/ }).click();
	await sheet.getByRole('button', { name: 'About right' }).click();
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByRole('heading', { name: 'Ease off career a little' })).toBeVisible();
	expect(spheres.every((s) => s.check_ins.length === 2)).toBe(true);
});

test('keeps a check-in on the server', async ({ page, request }) => {
	const res = await request.put('/api/spheres/mind', {
		data: { score: 4, focus: 'too_little', improve: 'Meditate' }
	});
	expect(res.ok()).toBe(true);
	await page.goto('/spheres');
	const mind = page.getByRole('button', { name: /^Mind/ });
	await expect(mind).toContainText('Too little focus');
	await expect(mind).toContainText('Meditate');
	await expect(page.getByRole('button', { name: /check-in/ })).toContainText('7 spheres left');
});
