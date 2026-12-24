<script lang="ts">
	import { onMount } from 'svelte';
	import { fetchGoals, type Goals, type Horizon } from '#lib/api.ts';
	import GoalEditor, { type GoalTarget } from '#lib/GoalEditor.svelte';
	import GoalList from '#lib/GoalList.svelte';
	import GoalHistory from '#lib/GoalHistory.svelte';
	import GoalReview from '#lib/GoalReview.svelte';
	import { dueReview, isOverdue } from '#lib/goals.ts';
	import PullToRefresh from '#lib/PullToRefresh.svelte';

	let data = $state.raw<Goals | null>(null);
	let banner = $state<'offline' | 'expired' | { status: number } | null>(null);
	let target = $state.raw<GoalTarget | null>(null);
	let reviewing = $state(false);
	let loads = 0; // only the newest load is applied

	const SECTIONS: [Horizon, string][] = [
		['short_term', 'Short-term'],
		['perennial', 'Perennial']
	];
	const open = $derived(data?.goals.filter((g) => !g.closed_on) ?? []);
	const review = $derived(data && dueReview(data));
	const status = $derived.by(() => {
		if (!data) return '';
		const { today } = data;
		const overdue = open.filter((g) => isOverdue(g, today)).length;
		return `${open.length} open${overdue ? ` · ${overdue} overdue` : ''}`;
	});

	// The goals as last loaded, shown at launch while load() asks the server for the latest.
	const SAVED = 'loom:goals';
	function restore() {
		try {
			data = JSON.parse(localStorage.getItem(SAVED) ?? 'null');
		} catch {
			localStorage.removeItem(SAVED);
		}
	}

	async function load() {
		const n = ++loads;
		const res = await fetchGoals();
		if (n !== loads) return;
		if (res.kind === 'ok') {
			data = { goals: res.goals, today: res.today, year: res.year };
			localStorage.setItem(SAVED, JSON.stringify(data));
			banner = null;
		} else {
			banner = res.kind === 'error' ? { status: res.status } : res.kind;
		}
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
{#if data}
	<GoalEditor bind:target today={data.today} onchange={load} />
	<GoalReview bind:open={reviewing} {review} today={data.today} onchange={load} />
{/if}

<main>
	<div class="band band-top">
		<header class="top">
			<div class="top-mid">
				<div class="week-nav muted small"><span class="goals-status">{status}&nbsp;</span></div>
				<h1>Goals{data ? ` ${data.year}` : ''}</h1>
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
				Couldn't load your goals (HTTP {banner.status}).
			{/if}
		</div>
	{/if}

	{#if data}
		{@const today = data.today}
		{#if review}
			<button type="button" class="review-card" aria-haspopup="dialog" onclick={() => (reviewing = true)}>
				<span>
					<b>Review {review.year}</b>
					<span class="muted small"
						>{review.goals.length}
						{review.goals.length === 1 ? 'goal needs' : 'goals need'} a result</span
					>
				</span>
				<svg class="chev" viewBox="0 0 9 14" aria-hidden="true"><path d="M1.5 1.5 7 7l-5.5 5.5" /></svg>
			</button>
		{/if}
		{#each SECTIONS as [horizon, title] (horizon)}
			{@const goals = open.filter((g) => g.horizon === horizon)}
			<section aria-label="{title} goals">
				<div class="sec">
					<span>{title}</span>
					<button
						type="button"
						class="edit-habits"
						aria-label="Add {title.toLowerCase()} goal"
						aria-haspopup="dialog"
						onclick={() => (target = { goal: null, horizon })}
					>
						<svg class="plus" viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
					</button>
				</div>
				{#if goals.length}
					<GoalList {goals} {today} onedit={(goal) => (target = { goal })} />
				{:else}
					<div class="empty-list">No goals yet.</div>
				{/if}
			</section>
		{/each}

		<GoalHistory goals={data.goals} onedit={(goal) => (target = { goal })} />
	{/if}
</main>
