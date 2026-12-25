<script lang="ts">
	import { onMount } from 'svelte';
	import { fetchHistory, type History } from '#lib/api.ts';
	import { isoYear } from '#lib/dates.ts';
	import HabitHistory from '#lib/HabitHistory.svelte';
	import PullToRefresh from '#lib/PullToRefresh.svelte';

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
				<h1>Profile</h1>
			</div>
			<a class="settings" href="/profile/settings" aria-label="Settings">
				<svg viewBox="0 0 24 24" aria-hidden="true">
					<circle cx="12" cy="12" r="3" />
					<path
						d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"
					/>
				</svg>
			</a>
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
</main>

<style>
	/* As tall as the other tabs' headers, which have a line above the title. */
	.top {
		min-height: 56px;
	}
	h1 {
		margin: 0;
	}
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
	.settings {
		flex: none;
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		margin-right: -10px; /* lines the drawing up with the page column */
		color: #fff;
	}
	.settings svg {
		width: 24px;
		height: 24px;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.8;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
</style>
