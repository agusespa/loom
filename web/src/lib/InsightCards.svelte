<script lang="ts">
	import type { Insights, StreakUnit } from './api.ts';
	import { delta, pct } from './dates.ts';
	import { dismissible, openSheet } from './sheet.ts';
	import SheetClose from './SheetClose.svelte';

	let { insights }: { insights: Insights } = $props();

	// Tapping the streak opens a sheet with every habit's. The 8 weeks are a summary, nothing to open.
	let dialog = $state<HTMLDialogElement>();

	const streak = $derived(insights.streak);
	const change = $derived(delta(insights.adherence, insights.prev_adherence));

	// Sparkline: one point per week, gaps where a week had nothing to count.
	const W = 72;
	const H = 18;
	const points = $derived(
		insights.trend.map((a, i) =>
			a === null ? null : { x: (i / (insights.trend.length - 1)) * W, y: 2 + (1 - a) * (H - 4) }
		)
	);
	type Point = { x: number; y: number };
	const segments = $derived.by(() => {
		const out: Point[][] = [[]];
		for (const p of points) {
			if (p) out.at(-1)!.push(p);
			else if (out.at(-1)!.length) out.push([]);
		}
		return out.filter((s) => s.length);
	});
	const last = $derived(points.at(-1));

	function unit(n: number, u: StreakUnit): string {
		return n === 1 ? u.slice(0, -1) : u;
	}
</script>

{#snippet trend(d: number | null, prev: number | null)}
	{#if d !== null}
		<span
			class="trend"
			class:up={d > 0}
			class:down={d < 0}
			title="vs {pct(prev)} the 8 weeks before"
			aria-label="{d > 0 ? 'up' : d < 0 ? 'down' : 'level'} {Math.abs(d)} points on the 8 weeks before"
			><span aria-hidden="true">{d > 0 ? '▲' : d < 0 ? '▼' : '='}</span>{d === 0 ? '' : Math.abs(d)}</span
		>
	{/if}
{/snippet}

<div class="cards">
	<button type="button" class="card" aria-haspopup="dialog" onclick={() => dialog && openSheet(dialog)}>
		<span class="muted small">Longest streak</span>
		<svg class="chev" viewBox="0 0 9 14" aria-hidden="true"><path d="M1.5 1.5 7 7l-5.5 5.5" /></svg>
		{#if streak}
			<span class="v">{streak.count}<span class="unit">{unit(streak.count, streak.unit)}</span></span>
			<span class="sub">{streak.name}</span>
		{:else}
			<span class="v">0</span>
			<span class="sub">None running</span>
		{/if}
	</button>

	{#if insights.adherence !== null}
		<div class="card">
			<span class="muted small">8 weeks</span>
			<span class="v">{pct(insights.adherence)}{@render trend(change, insights.prev_adherence)}</span>
			<svg
				class="spark"
				viewBox="0 0 {W} {H}"
				width={W}
				height={H}
				role="img"
				aria-label="Adherence over the last 8 weeks"
			>
				<line x1="0" x2={W} y1={H / 2} y2={H / 2} class="mid" />
				{#each segments as seg, i (i)}
					{#if seg.length > 1}
						<polyline points={seg.map((p) => `${p.x},${p.y}`).join(' ')} />
					{:else}
						<circle cx={seg[0].x} cy={seg[0].y} r="1.5" />
					{/if}
				{/each}
				{#if last}<circle class="now" cx={last.x} cy={last.y} r="2.5" />{/if}
			</svg>
		</div>
	{/if}
</div>

<dialog class="sheet detail" bind:this={dialog} aria-labelledby="insights-title" {@attach dismissible}>
	<header class="sheet-head">
		<h2 id="insights-title" tabindex="-1">Streaks</h2>
		<SheetClose onclick={() => dialog?.close()} />
	</header>
	{#if insights.habits.length}
		<table class="habit-insights">
			<thead>
				<tr>
					<th scope="col">Habit</th>
					<th scope="col">Streak</th>
					<th scope="col">8 weeks</th>
				</tr>
			</thead>
			<tbody>
				{#each insights.habits as h (h.key)}
					<tr>
						<th scope="row">{h.name}</th>
						<td>{h.streak ? `${h.streak} ${unit(h.streak, h.unit)}` : '0'}</td>
						<td>{pct(h.adherence)}{@render trend(delta(h.adherence, h.prev_adherence), h.prev_adherence)}</td>
					</tr>
				{/each}
			</tbody>
		</table>
	{:else}
		<p class="muted">No habits this week.</p>
	{/if}
</dialog>
