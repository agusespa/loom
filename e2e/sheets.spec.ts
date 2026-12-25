import { test, expect, type Page } from '@playwright/test';
import { ensureHabits } from './habits';

/** Opens the streaks sheet and returns it. */
async function open(page: Page) {
	await page.goto('/');
	await page.getByRole('button', { name: /^Longest streak/ }).click();
	const sheet = page.getByRole('dialog', { name: 'Streaks' });
	await expect(sheet).toBeVisible();
	return sheet;
}

/** Drags a finger down an open sheet's `from` by `distance` px, too slowly for a flick, and lets go. */
async function drag(page: Page, distance: number, from = 'h2') {
	await page.evaluate(async ({ distance, from }) => {
		const el = document.querySelector('dialog[open] ' + from)!;
		// Plain events with a `touches` list: desktop WebKit has no Touch constructor.
		const fire = (type: string, y: number) => {
			const e = new Event(type, { bubbles: true, cancelable: true });
			const touch = { identifier: 1, clientX: 180, clientY: y };
			Object.defineProperty(e, 'touches', { value: type === 'touchend' ? [] : [touch] });
			el.dispatchEvent(e);
		};
		fire('touchstart', 500);
		for (let y = 505; y <= 500 + distance; y += 5) {
			await new Promise((r) => setTimeout(r, 20));
			fire('touchmove', y);
		}
		fire('touchend', 500 + distance);
	}, { distance, from });
}

test('tapping outside the sheet closes it, tapping inside does not', async ({ page }) => {
	const sheet = await open(page);
	await sheet.getByRole('heading').click();
	const box = (await sheet.boundingBox())!;
	await page.mouse.click(box.x + 5, box.y + box.height - 5); // the sheet's own padding
	await expect(sheet).toBeVisible();
	await page.mouse.click(180, 40);
	await expect(sheet).toBeHidden();
});

test('swiping the sheet down closes it, a short drag springs back', async ({ page }) => {
	const sheet = await open(page);
	await drag(page, 50);
	await expect(sheet).toHaveCSS('transform', 'none');
	await expect(sheet).toBeVisible();
	await drag(page, 140);
	await expect(sheet).toBeHidden();

	// It opens in place again afterwards.
	await page.getByRole('button', { name: /^Longest streak/ }).click();
	await expect(sheet).toBeVisible();
	await expect(sheet).toHaveCSS('transform', 'none');
});

test('the habits sheet closes the same ways, but not when dragging a habit', async ({ page, request }) => {
	await ensureHabits(request);
	await page.goto('/');
	const edit = page.getByRole('button', { name: 'Edit habits' });
	const sheet = page.getByRole('dialog', { name: 'Habits' });
	await edit.click();
	await expect(sheet.locator('.grip').first()).toBeVisible();
	await drag(page, 140, '.grip');
	await expect(sheet).toHaveCSS('transform', 'none');
	await expect(sheet).toBeVisible();
	await drag(page, 140);
	await expect(sheet).toBeHidden();

	await edit.click();
	await expect(sheet).toBeVisible();
	await page.mouse.click(180, 40);
	await expect(sheet).toBeHidden();
});

test('a sphere closes the same ways, but not while a vision is being written', async ({ page }) => {
	await page.goto('/spheres');
	const finances = page.getByRole('button', { name: /^Finances/ });
	const sheet = page.getByRole('dialog', { name: 'Finances' });
	await finances.click();
	await sheet.getByRole('button', { name: 'Add a vision' }).click();
	const field = sheet.getByLabel('New vision');
	await field.fill('I sleep well');
	await page.mouse.click(180, 40);
	await drag(page, 140);
	await expect(field).toHaveValue('I sleep well');

	await sheet.getByRole('button', { name: 'Cancel' }).click();
	await page.mouse.click(180, 40);
	await expect(sheet).toBeHidden();
	await finances.click();
	await drag(page, 140);
	await expect(sheet).toBeHidden();
});
