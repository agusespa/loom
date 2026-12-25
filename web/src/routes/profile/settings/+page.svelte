<script lang="ts">
	import { version } from '$app/env';
	import { afterNavigate, goto } from '$app/navigation';
	import { getTheme, setTheme, type Theme } from '#lib/theme.ts';

	// Opened directly or reloaded, there's no Profile screen behind this one to go back to.
	let fromApp = false;
	afterNavigate(({ from }) => (fromApp = from !== null));
	function back() {
		if (fromApp) history.back();
		else void goto('/profile', { replaceState: true });
	}

	let theme = $state(getTheme());
	const THEMES: [Theme, string][] = [
		['system', 'System'],
		['light', 'Light'],
		['dark', 'Dark']
	];
	function pickTheme(value: Theme) {
		theme = value;
		setTheme(value);
	}

	// SvelteKit's build version is the build's timestamp; it tells two builds of one release apart.
	const builtMs = Number(version);
	const builtAt = Number.isFinite(builtMs)
		? new Date(builtMs).toLocaleString(undefined, {
				day: 'numeric',
				month: 'short',
				year: 'numeric',
				hour: 'numeric',
				minute: '2-digit'
			})
		: null;
</script>

<main>
	<div class="band band-top slim">
		<header class="top">
			<button class="nav back" aria-label="Back to Profile" onclick={back}>
				<svg class="chev" viewBox="0 0 9 14" aria-hidden="true"><path d="M7.5 1.5 2 7l5.5 5.5" /></svg>
			</button>
			<h1>Settings</h1>
		</header>
	</div>

	<section aria-label="Appearance">
		<div class="sec"><span>Appearance</span></div>
		<div class="segmented" role="radiogroup" aria-label="Appearance">
			{#each THEMES as [value, label] (value)}
				<button type="button" role="radio" aria-checked={theme === value} onclick={() => pickTheme(value)}
					>{label}</button
				>
			{/each}
		</div>
		<p class="muted small note">
			System follows your device's light or dark mode. This choice stays on this device.
		</p>
	</section>

	<footer class="muted small">
		<p class="version" data-testid="app-version">
			Version {__APP_VERSION__}{#if builtAt}<br />Built {builtAt}{/if}
		</p>
	</footer>
</main>

<style>
	/* A finger-sized tap area around the arrow, which lines up with the page column. */
	.back {
		align-items: center;
		justify-content: center;
		width: 44px;
		height: 44px;
		padding: 0;
		margin: -5px -16px -5px -18px;
	}
	.back .chev {
		width: 11px;
		height: 17px;
	}
	.note {
		margin: 8px 0 0;
	}
	.segmented {
		display: flex;
		gap: 2px;
		padding: 2px;
		background: var(--surface);
		border: 0.5px solid var(--border);
		border-radius: var(--radius);
	}
	.segmented button {
		flex: 1;
		min-height: 40px;
		padding: 0;
		border: 0;
		border-radius: calc(var(--radius) - 2px);
		background: none;
		color: var(--text);
		font: inherit;
		font-weight: 500;
		cursor: pointer;
	}
	.segmented button[aria-checked='true'] {
		background: var(--accent);
		color: var(--accent-fg);
		font-weight: 600;
	}
</style>
