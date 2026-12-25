<script lang="ts">
	import { replaceState } from '$app/navigation';
	import { onMount } from 'svelte';
	import { fetchWeek, putDay, type Status, type Week } from '#lib/api.ts';
	import { addDays, delta, fmt, isoWeek } from '#lib/dates.ts';
	import Pencil from '#lib/Pencil.svelte';
	import HabitEditor from '#lib/HabitEditor.svelte';
	import HabitGrid from '#lib/HabitGrid.svelte';
	import InsightCards from '#lib/InsightCards.svelte';
	import PullToRefresh from '#lib/PullToRefresh.svelte';
	import ScoreRing from '#lib/ScoreRing.svelte';
	import SwipeNav from '#lib/SwipeNav.svelte';

	// Everything comes from GET /api/week. Habits are managed here; n8n marks
	// days done from other apps, and days can be planned or corrected here.

	let week = $state<Week | null>(null);
	let current = $state<string | null>(null); // the Monday shown, null = this week
	let latestStart = $state<string | null>(null); // this week's Monday, from the server
	let banner = $state<'offline' | 'expired' | { status: number } | null>(null);
	let loading = $state(true);
	let editingHabits = $state(false);

	const adherence = $derived(week?.summary.adherence ?? null);
	/** Change on last week in percentage points, or null when there's nothing to compare. */
	const change = $derived(week ? delta(adherence, week.prev_adherence) : null);
	const isCurrent = $derived(!!week && (current === null || week.start === latestStart));
	const showAdd = $derived(isCurrent && week?.habits.length === 0);

	// Weeks already seen, by Monday, for this visit only: going back to one shows it at once while
	// load() fetches it again in the background.
	const seen = new Map<string, Week>();
	// Counts loads, so only the newest one is applied: tapping through weeks quickly has several
	// in flight, and an older answer arriving last mustn't overwrite the week you're on.
	let loads = 0;

	// This week as last loaded, shown at launch while load() asks the server for the latest.
	const SAVED = 'loom:week';
	function restore() {
		try {
			const saved = JSON.parse(localStorage.getItem(SAVED) ?? 'null') as Week | null;
			if (!saved || week) return;
			latestStart = saved.start;
			week = saved;
			loading = false;
		} catch {
			localStorage.removeItem(SAVED);
		}
	}

	async function load() {
		const n = ++loads;
		const res = await fetchWeek(current);
		if (n !== loads) return;
		loading = false;
		if (res.kind === 'ok') {
			if (current === null) {
				latestStart = res.week.start;
				localStorage.setItem(SAVED, JSON.stringify(res.week));
			}
			seen.set(res.week.start, res.week);
			week = res.week;
			banner = null;
		} else if (res.kind === 'error') {
			banner = { status: res.status };
		} else {
			banner = res.kind;
		}
	}

	async function edit(habit: string, date: string, status: Status | null): Promise<string | null> {
		const res = await putDay(habit, date, status);
		if (res.kind === 'ok') {
			await load();
			return null;
		}
		if (res.kind === 'expired') {
			banner = 'expired';
			return 'Sign in again to save.';
		}
		return res.kind === 'offline' ? "Couldn't reach Loom." : res.message;
	}

	function go(delta: number): Promise<void> {
		const base = current ?? latestStart;
		if (!base) return Promise.resolve();
		const next = addDays(base, delta * 7);
		current = latestStart && next >= latestStart ? null : next;
		const cached = seen.get(current ?? latestStart!);
		const fresh = load();
		if (!cached) return fresh;
		week = cached;
		return Promise.resolve();
	}

	type Tier = 'great' | 'good' | 'mixed' | 'bad' | 'failed';

	/** The week's grade: it picks both the headline and the ring's color, so the two always agree. */
	function tier(adherence: number): Tier {
		if (adherence >= 0.85) return 'great';
		if (adherence >= 0.6) return 'good';
		if (adherence >= 0.4) return 'mixed';
		if (adherence > 0) return 'bad';
		return 'failed';
	}

	const HEADLINES: Record<Tier, [now: string, past: string]> = {
		great: ['Great week so far', 'Great week'],
		good: ['Good week so far', 'Good week'],
		mixed: ['Slipping behind', 'Mixed week'],
		bad: ['Badly behind', 'Bad week'],
		failed: ['Nothing done so far', 'Total failure']
	};

	function headline(w: Week): string {
		const { done, missed, open, adherence } = w.summary;
		const now = isCurrent;
		if (done + missed + open === 0) return now ? 'No habits yet' : 'Quiet week';
		if (adherence === null) return 'Week ahead';
		return HEADLINES[tier(adherence)][now ? 0 : 1];
	}

	onMount(() => {
		// Back from the Access login: drop the marker that let the launch skip the cached shell.
		if (location.search === '?signin') replaceState('/', {});
		restore();
		load();
		const onVisible = () => document.visibilityState === 'visible' && load();
		document.addEventListener('visibilitychange', onVisible);
		return () => document.removeEventListener('visibilitychange', onVisible);
	});
</script>

<PullToRefresh onrefresh={load} />
<HabitEditor bind:open={editingHabits} startAdding={showAdd} today={week?.today} onchange={load} />

<main>
	<div class="band band-top">
		<header class="top">
			<div class="top-mid">
				<div class="week-nav muted small">
					<button class="nav" id="prev" aria-label="Previous week" disabled={!week} onclick={() => go(-1)}
						><svg class="chev" viewBox="0 0 9 14" aria-hidden="true"><path d="M7.5 1.5 2 7l5.5 5.5" /></svg
						></button
					>
					<span class="week-label">
						{#if week}
							Week {isoWeek(week.start)} · {fmt(week.start, { day: 'numeric', month: 'short' })}–{fmt(
								week.end,
								{ day: 'numeric', month: 'short' }
							)}
						{:else}&nbsp;{/if}
					</span>
					<button
						class="nav"
						id="next"
						aria-label="Next week"
						disabled={!week || isCurrent}
						onclick={() => go(1)}
						><svg class="chev" viewBox="0 0 9 14" aria-hidden="true"><path d="M1.5 1.5 7 7l-5.5 5.5" /></svg
						></button
					>
				</div>
				<h1>{week ? headline(week) : loading ? 'Loading…' : 'Loom'}</h1>
				<!-- Keeps its line when there's nothing to compare, so the week arrows stay put. -->
				<p class="versus">
					{#if change === null}
						&nbsp;
					{:else if change === 0}
						Level with last week
					{:else}
						<svg
							class:down={change < 0}
							viewBox="0 0 10 10"
							role="img"
							aria-label={change > 0 ? 'Up' : 'Down'}><path d="M5 1.2 9.2 8.4H.8z" /></svg
						>
						{Math.abs(change)}
						{Math.abs(change) === 1 ? 'point' : 'points'} on last week
					{/if}
				</p>
			</div>
			<!-- No score yet (nothing done or missed): no ring at all. -->
			{#if week && adherence !== null}
				<ScoreRing {adherence} grade={tier(adherence)} />
			{/if}
		</header>
	</div>

	{#if banner}
		<div class="banner" role="status">
			{#if banner === 'offline'}
				Couldn't reach Loom. Check your connection.
			{:else if banner === 'expired'}
				Your session expired. <a href="/?signin">Sign in again</a>
			{:else}
				Couldn't load this week (HTTP {banner.status}).
			{/if}
		</div>
	{/if}

	{#if week}
		<InsightCards insights={week.insights} />
		<SwipeNav canPrev={!!week} canNext={!!week && !isCurrent} onswipe={go}>
			<section class="week-habits">
				{#if showAdd}
					<button type="button" class="add-habit" onclick={() => (editingHabits = true)}>+ Add habit</button>
				{:else}
					<div class="habits-card">
						{#if week.habits.length}
							<HabitGrid habits={week.habits} today={week.today} {isCurrent} onedit={edit} />
						{:else}
							<div class="empty-list">No habits this week.</div>
						{/if}
						<button
							type="button"
							class="card-action"
							aria-haspopup="dialog"
							onclick={() => (editingHabits = true)}
						>
							<Pencil />Edit habits
						</button>
					</div>
				{/if}
			</section>
		</SwipeNav>
	{/if}
</main>
