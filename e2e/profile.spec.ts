import { test, expect } from '@playwright/test';
import { ensureHabits } from './habits';

test('shows the year of each habit', async ({ page, request }) => {
	await ensureHabits(request);
	const { today } = await (await request.get('/api/week')).json();
	expect((await request.put(`/api/days/${today}/workout`, { data: { status: 'done' } })).ok()).toBe(true);
	const { year } = await (await request.get('/api/history')).json();

	await page.goto('/');
	await page.getByRole('link', { name: 'Profile' }).click();
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Profile');

	await expect(page.getByTestId('history-year')).toHaveText(String(year));
	await expect(page.getByRole('img', { name: `Adherence by week in ${year}` })).toBeVisible();
	// Each habit is a line until it's tapped.
	const habits = page.getByRole('region', { name: 'History' }).getByRole('region', { name: 'Habits' });
	const days = habits.getByRole('img', { name: new RegExp(`^Workout in ${year}: done on [1-9]`) });
	await expect(days).toBeHidden();
	await habits.getByText('Workout', { exact: true }).click();
	await expect(days).toBeVisible();
	await habits.getByText('Workout', { exact: true }).click();
	await expect(days).toBeHidden();
	// The habits started this year, so there's nowhere to go.
	await expect(page.getByLabel('Previous year')).toBeDisabled();
	await expect(page.getByLabel('Next year')).toBeDisabled();
});

// The history is made up. In WebKit, requests from a page with a service worker would get past it.
test.describe('earlier years', () => {
	test.use({ serviceWorkers: 'block' });

	test('goes back to earlier years', async ({ page }) => {
		const history = (year: number) => ({
			year,
			start: year === 2026 ? '2025-12-29' : '2024-12-30',
			weeks: year === 2026 ? 53 : 52,
			since: '2025-03-03',
			adherence: 0.5,
			trend: [null, 1, 0],
			today: '2026-11-18',
			habits: [
				{ key: 'run', name: 'Run', archived: false, since: '2025-03-03', adherence: 0.5, days: [`${year}-03-04`] },
				{ key: 'chess', name: 'Chess', archived: true, since: '2025-03-03', adherence: null, days: [`${year}-03-05`] }
			]
		});
		await page.route('**/api/history*', (route) => {
			const year = new URL(route.request().url()).searchParams.get('year');
			return route.fulfill({ json: history(Number(year ?? 2026)) });
		});
		await page.goto('/profile');
		await expect(page.getByText('1 day · Archived')).toBeVisible();
		await page.getByText('Run', { exact: true }).click();
		await expect(page.getByRole('img', { name: /^Run in 2026/ })).toBeVisible();
		await page.getByRole('button', { name: 'Previous year' }).click();
		await expect(page.getByTestId('history-year')).toHaveText('2025');
		// A habit left open stays open from year to year.
		await expect(page.getByRole('img', { name: /^Run in 2025/ })).toBeVisible();
		await expect(page.getByLabel('Previous year')).toBeDisabled();
		await page.getByRole('button', { name: 'Next year' }).click();
		await expect(page.getByTestId('history-year')).toHaveText('2026');
		await expect(page.getByLabel('Next year')).toBeDisabled();
	});
});

test('opens settings from the profile and goes back', async ({ page }) => {
	await page.goto('/profile');
	await expect(page.getByTestId('app-version')).toHaveCount(0);
	await expect(page.getByRole('radiogroup', { name: 'Appearance' })).toHaveCount(0);
	await page.getByRole('link', { name: 'Settings' }).click();
	await expect(page).toHaveURL('/profile/settings');
	await expect(page.getByRole('heading', { level: 1 })).toHaveText('Settings');
	await expect(page.getByRole('navigation', { name: 'Sections' })).toHaveCount(0);
	// The running release and its build time, as in Gympass and Dayspec.
	await expect(page.getByTestId('app-version')).toContainText(/Version dev\s*Built .*\d{4}/);

	await page.getByRole('button', { name: 'Back to Profile' }).click();
	await expect(page).toHaveURL('/profile');
	await expect(page.getByRole('navigation', { name: 'Sections' })).toBeVisible();

	// Opened directly, there's no screen behind it.
	await page.goto('/profile/settings');
	await page.getByRole('button', { name: 'Back to Profile' }).click();
	await expect(page).toHaveURL('/profile');
});

test('keeps the chosen appearance on this device', async ({ page }) => {
	await page.emulateMedia({ colorScheme: 'light' });
	await page.goto('/profile/settings');
	const html = page.locator('html');
	await expect(html).toHaveAttribute('data-theme', 'light');
	await expect(page.getByRole('radio', { name: 'System' })).toBeChecked();

	await page.getByRole('radio', { name: 'Dark' }).click();
	await expect(html).toHaveAttribute('data-theme', 'dark');
	await expect(page.locator('body')).toHaveCSS('background-color', 'rgb(18, 18, 20)');
	await page.reload();
	await expect(html).toHaveAttribute('data-theme', 'dark');
	await expect(page.getByRole('radio', { name: 'Dark' })).toBeChecked();

	await page.getByRole('radio', { name: 'System' }).click();
	await expect(html).toHaveAttribute('data-theme', 'light');
	await page.emulateMedia({ colorScheme: 'dark' });
	await expect(html).toHaveAttribute('data-theme', 'dark');
});
