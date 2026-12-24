<script lang="ts">
	import { version } from '$app/env';
	import { onMount } from 'svelte';
	import { fetchHistory, type History } from '#lib/api.ts';
	import { fmt, isoYear } from '#lib/dates.ts';
	import HabitHistory from '#lib/HabitHistory.svelte';
	import PullToRefresh from '#lib/PullToRefresh.svelte';
	import { getTheme, setTheme, type Theme } from '#lib/theme.ts';

	let history = $state.raw<History | null>(null);
	let year = $state<number | null>(null); // the year asked for, null = this year
	let thisYear = $state<number | null>(null); // from the server
	let banner = $state<'offline' | 'expired' | { status: number } | null>(null);
	let loads = 0; // only the newest load is applied

	const firstYear = $derived(history?.since ? isoYear(history.since) : null);

	// This year as last loaded, shown at launch while load() asks the server for the latest.
	const SAVED = 'loom:history';
	function restore() {
		try {
			history = JSON.parse(localStorage.getItem(SAVED) ?? 'null');
			thisYear = history?.year ?? null;
		} catch {
			localStorage.removeItem(SAVED);
		}
	}

	async function load() {
		const n = ++loads;
		const asked = year;
		const res = await fetchHistory(asked);
		if (n !== loads) return;
		if (res.kind === 'ok') {
			history = res.history;
			if (asked === null) {
				thisYear = history.year;
				localStorage.setItem(SAVED, JSON.stringify(history));
			}
			banner = null;
		} else {
			// Stay on the year shown, so the arrows go on from there.
			if (history) year = history.year === thisYear ? null : history.year;
			banner = res.kind === 'error' ? { status: res.status } : res.kind;
		}
	}

	function go(by: number) {
		if (!history) return;
		const next = history.year + by;
		year = next === thisYear ? null : next;
		load();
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

	onMount(() => {
		restore();
		load();
		const onVisible = () => document.visibilityState === 'visible' && load();
		document.addEventListener('visibilitychange', onVisible);
		return () => document.removeEventListener('visibilitychange', onVisible);
	});
</script>

<PullToRefresh onrefresh={load} />

<main>
	<div class="band band-top">
		<header class="top">
			<div class="top-mid">
				<div class="week-nav muted small">
					<span class="band-status">
						{#if history?.since}Since {fmt(history.since, {
								day: 'numeric',
								month: 'long',
								year: 'numeric'
							})}{:else}&nbsp;{/if}
					</span>
				</div>
				<h1>Profile</h1>
			</div>
		</header>
	</div>

	{#if banner}
		<div class="banner" role="status">
			{#if banner === 'offline'}
				Couldn't reach Loom. Check your connection.
			{:else if banner === 'expired'}
				Your session expired. <a href="/?signin">Sign in again</a>
			{:else}
				Couldn't load your history (HTTP {banner.status}).
			{/if}
		</div>
	{/if}

	{#if history}
		<section aria-label="History">
			<div class="sec">
				<span>History</span>
				<div class="year-nav">
					<button
						class="nav"
						aria-label="Previous year"
						disabled={firstYear === null || history.year <= firstYear}
						onclick={() => go(-1)}
						><svg class="chev" viewBox="0 0 9 14" aria-hidden="true"><path d="M7.5 1.5 2 7l5.5 5.5" /></svg
						></button
					>
					<span data-testid="history-year">{history.year}</span>
					<button
						class="nav"
						aria-label="Next year"
						disabled={thisYear === null || history.year >= thisYear}
						onclick={() => go(1)}
						><svg class="chev" viewBox="0 0 9 14" aria-hidden="true"><path d="M1.5 1.5 7 7l-5.5 5.5" /></svg
						></button
					>
				</div>
			</div>
			{#if history.habits.length}
				<HabitHistory {history} />
			{:else}
				<div class="empty-list">No habits this year.</div>
			{/if}
		</section>
	{/if}

	<section aria-label="Appearance">
		<div class="sec"><span>Appearance</span></div>
		<div class="segmented" role="radiogroup" aria-label="Appearance">
			{#each THEMES as [value, label] (value)}
				<button type="button" role="radio" aria-checked={theme === value} onclick={() => pickTheme(value)}
					>{label}</button
				>
			{/each}
		</div>
	</section>

	<!-- Always shown, so you can tell which build is installed even when loading fails. -->
	<footer class="muted small">
		<p class="version" data-testid="app-version">
			Version {__APP_VERSION__}{#if builtAt}<br />Built {builtAt}{/if}
		</p>
	</footer>
</main>

<style>
	.year-nav {
		display: flex;
		align-items: center;
		font-size: 14px;
		font-variant-numeric: tabular-nums;
	}
	.year-nav .nav {
		padding: 12px;
	}
	/* Dimmed rather than hidden, so the year keeps its place against the edge of the card. */
	.year-nav .nav:disabled {
		visibility: visible;
		opacity: 0.35;
		cursor: default;
	}
	.year-nav .nav:last-child {
		margin-right: -12px;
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
